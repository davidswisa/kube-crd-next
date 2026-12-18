package controller

import (
	"context"
	"fmt"

	appsv1 "k8s.io/api/apps/v1"
	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"sigs.k8s.io/controller-runtime/pkg/controller/controllerutil"
	"sigs.k8s.io/controller-runtime/pkg/log"

	demov1alpha1 "example.com/hello-crd/api/v1alpha1"
)

// reconcileDeployment creates or updates the child Nginx Deployment scaled to replicas
// and mounts the rendered ConfigMap as /usr/share/nginx/html.
func (r *HelloAppReconciler) reconcileDeployment(
	ctx context.Context,
	helloApp *demov1alpha1.HelloApp,
	cmName string,
	configHash string,
	labels map[string]string,
	replicas int32,
) (*appsv1.Deployment, error) {
	logger := log.FromContext(ctx)

	deployName := fmt.Sprintf("%s-web", helloApp.Name)
	deploy := &appsv1.Deployment{
		ObjectMeta: metav1.ObjectMeta{
			Name:      deployName,
			Namespace: helloApp.Namespace,
		},
	}

	op, err := controllerutil.CreateOrUpdate(ctx, r.Client, deploy, func() error {
		deploy.Spec.Replicas = &replicas
		if deploy.Spec.Selector == nil {
			deploy.Spec.Selector = &metav1.LabelSelector{MatchLabels: labels}
		}
		deploy.Spec.Template.ObjectMeta.Labels = labels
		if deploy.Spec.Template.ObjectMeta.Annotations == nil {
			deploy.Spec.Template.ObjectMeta.Annotations = make(map[string]string)
		}
		deploy.Spec.Template.ObjectMeta.Annotations["demo.example.com/config-hash"] = configHash

		deploy.Spec.Template.Spec.Containers = []corev1.Container{
			{
				Name:            "nginx",
				Image:           nginxImage,
				ImagePullPolicy: corev1.PullIfNotPresent,
				Ports: []corev1.ContainerPort{
					{Name: "http", ContainerPort: 80, Protocol: corev1.ProtocolTCP},
				},
				VolumeMounts: []corev1.VolumeMount{
					{Name: "html-volume", MountPath: "/usr/share/nginx/html", ReadOnly: true},
				},
			},
		}
		deploy.Spec.Template.Spec.Volumes = []corev1.Volume{
			{
				Name: "html-volume",
				VolumeSource: corev1.VolumeSource{
					ConfigMap: &corev1.ConfigMapVolumeSource{
						LocalObjectReference: corev1.LocalObjectReference{Name: cmName},
					},
				},
			},
		}
		return controllerutil.SetControllerReference(helloApp, deploy, r.Scheme)
	})
	if err != nil {
		return nil, err
	}
	if op != controllerutil.OperationResultNone {
		logger.Info("Reconciled child Deployment", "deployment", deployName, "operation", op)
	}

	return deploy, nil
}
