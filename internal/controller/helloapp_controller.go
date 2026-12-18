package controller

import (
	"context"
	"fmt"
	"strings"

	appsv1 "k8s.io/api/apps/v1"
	corev1 "k8s.io/api/core/v1"
	"k8s.io/apimachinery/pkg/runtime"
	ctrl "sigs.k8s.io/controller-runtime"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/controller/controllerutil"
	"sigs.k8s.io/controller-runtime/pkg/log"

	demov1alpha1 "example.com/hello-crd/api/v1alpha1"
)

const (
	helloAppFinalizer = "demo.example.com/cleanup-finalizer"
	nginxImage        = "nginx:1.30.9-alpine"
)

// HelloAppReconciler reconciles a HelloApp object.
type HelloAppReconciler struct {
	client.Client
	Scheme *runtime.Scheme
}

// +kubebuilder:rbac:groups=demo.example.com,resources=helloapps,verbs=get;list;watch;create;update;patch;delete
// +kubebuilder:rbac:groups=demo.example.com,resources=helloapps/status,verbs=get;update;patch
// +kubebuilder:rbac:groups=demo.example.com,resources=helloapps/finalizers,verbs=update
// +kubebuilder:rbac:groups="",resources=configmaps;services,verbs=get;list;watch;create;update;patch;delete
// +kubebuilder:rbac:groups=apps,resources=deployments,verbs=get;list;watch;create;update;patch;delete

// Reconcile is part of the main kubernetes reconciliation loop which aims to
// move the current state of the cluster closer to the desired state.
func (r *HelloAppReconciler) Reconcile(ctx context.Context, req ctrl.Request) (ctrl.Result, error) {
	logger := log.FromContext(ctx)

	// 1. Fetch the HelloApp instance from the Kubernetes API / local cache.
	var helloApp demov1alpha1.HelloApp
	if err := r.Get(ctx, req.NamespacedName, &helloApp); err != nil {
		return ctrl.Result{}, client.IgnoreNotFound(err)
	}

	// 2. Finalizer lifecycle check: handle registration and pre-delete cleanup.
	if stop, err := r.reconcileFinalizer(ctx, &helloApp); stop || err != nil {
		return ctrl.Result{}, err
	}

	// 3. Compute the desired outcome from Spec.
	replicas := helloApp.Spec.Count
	if replicas <= 0 {
		replicas = 1
	}
	parts := make([]string, int(replicas))
	for i := 0; i < int(replicas); i++ {
		parts[i] = helloApp.Spec.Message
	}
	desiredGreeting := strings.Join(parts, " | ")
	labels := map[string]string{
		"app.kubernetes.io/name":     "helloapp",
		"app.kubernetes.io/instance": helloApp.Name,
	}

	logger.Info("Reconciling HelloApp",
		"name", helloApp.Name,
		"message", helloApp.Spec.Message,
		"replicas", replicas,
	)

	// 4. Reconcile Child ConfigMap (see resources_configmap.go).
	cmName, configHash, err := r.reconcileConfigMap(ctx, &helloApp, desiredGreeting, replicas)
	if err != nil {
		logger.Error(err, "Failed to reconcile child ConfigMap")
		return ctrl.Result{}, err
	}

	// 5. Reconcile Child Deployment (see resources_deployment.go).
	deploy, err := r.reconcileDeployment(ctx, &helloApp, cmName, configHash, labels, replicas)
	if err != nil {
		logger.Error(err, "Failed to reconcile child Deployment")
		return ctrl.Result{}, err
	}

	// 6. Reconcile Child Service (see resources_service.go).
	svcName, err := r.reconcileService(ctx, &helloApp, labels)
	if err != nil {
		logger.Error(err, "Failed to reconcile child Service")
		return ctrl.Result{}, err
	}

	// 7. Observe real Deployment readiness and update HelloApp Status!
	availableReplicas := deploy.Status.AvailableReplicas
	isReady := availableReplicas == replicas && replicas > 0
	serviceURL := fmt.Sprintf("http://%s.%s.svc.cluster.local", svcName, helloApp.Namespace)

	if helloApp.Status.RenderedGreeting == desiredGreeting &&
		helloApp.Status.ConfigMapName == cmName &&
		helloApp.Status.AvailableReplicas == availableReplicas &&
		helloApp.Status.ServiceURL == serviceURL &&
		helloApp.Status.Ready == isReady {
		return ctrl.Result{}, nil
	}

	helloApp.Status.RenderedGreeting = desiredGreeting
	helloApp.Status.ConfigMapName = cmName
	helloApp.Status.AvailableReplicas = availableReplicas
	helloApp.Status.ServiceURL = serviceURL
	helloApp.Status.Ready = isReady
	if err := r.Status().Update(ctx, &helloApp); err != nil {
		logger.Error(err, "Failed to update HelloApp status")
		return ctrl.Result{}, err
	}

	logger.Info("Updated HelloApp status",
		"availableReplicas", availableReplicas,
		"desiredReplicas", replicas,
		"ready", isReady,
		"serviceURL", serviceURL,
	)
	return ctrl.Result{}, nil
}

// reconcileFinalizer ensures our finalizer is present on active objects and runs cleanup on deletion.
// Returns stop=true when Reconcile should exit early.
func (r *HelloAppReconciler) reconcileFinalizer(ctx context.Context, helloApp *demov1alpha1.HelloApp) (bool, error) {
	logger := log.FromContext(ctx)

	if helloApp.ObjectMeta.DeletionTimestamp.IsZero() {
		if !controllerutil.ContainsFinalizer(helloApp, helloAppFinalizer) {
			logger.Info("Adding Finalizer to HelloApp", "finalizer", helloAppFinalizer)
			controllerutil.AddFinalizer(helloApp, helloAppFinalizer)
			if err := r.Update(ctx, helloApp); err != nil {
				return true, err
			}
			return true, nil
		}
		return false, nil
	}

	if controllerutil.ContainsFinalizer(helloApp, helloAppFinalizer) {
		logger.Info("Running pre-delete cleanup for HelloApp...", "name", helloApp.Name)
		if err := r.cleanupExternalResources(helloApp); err != nil {
			return true, err
		}

		logger.Info("Cleanup finished; removing Finalizer so Kubernetes can delete HelloApp", "name", helloApp.Name)
		controllerutil.RemoveFinalizer(helloApp, helloAppFinalizer)
		if err := r.Update(ctx, helloApp); err != nil {
			return true, err
		}
	}
	return true, nil
}

// cleanupExternalResources simulates cleaning up external resources (e.g., AWS S3 bucket, DNS record, DB user)
// that Kubernetes Garbage Collection (OwnerReferences) does not know about.
func (r *HelloAppReconciler) cleanupExternalResources(helloApp *demov1alpha1.HelloApp) error {
	_ = helloApp
	return nil
}

// SetupWithManager sets up the controller with the Manager so it watches HelloApp
// AND all child resources (ConfigMap, Deployment, Service) owned by HelloApp!
func (r *HelloAppReconciler) SetupWithManager(mgr ctrl.Manager) error {
	return ctrl.NewControllerManagedBy(mgr).
		For(&demov1alpha1.HelloApp{}).
		Owns(&corev1.ConfigMap{}).
		Owns(&appsv1.Deployment{}).
		Owns(&corev1.Service{}).
		Complete(r)
}
