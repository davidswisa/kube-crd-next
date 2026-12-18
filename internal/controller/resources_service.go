package controller

import (
	"context"
	"fmt"

	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/util/intstr"
	"sigs.k8s.io/controller-runtime/pkg/controller/controllerutil"
	"sigs.k8s.io/controller-runtime/pkg/log"

	demov1alpha1 "example.com/hello-crd/api/v1alpha1"
)

// reconcileService creates or updates the child ClusterIP Service exposing port 80 for the Nginx Pods.
func (r *HelloAppReconciler) reconcileService(
	ctx context.Context,
	helloApp *demov1alpha1.HelloApp,
	labels map[string]string,
) (string, error) {
	logger := log.FromContext(ctx)

	svcName := fmt.Sprintf("%s-svc", helloApp.Name)
	svc := &corev1.Service{
		ObjectMeta: metav1.ObjectMeta{
			Name:      svcName,
			Namespace: helloApp.Namespace,
		},
	}

	op, err := controllerutil.CreateOrUpdate(ctx, r.Client, svc, func() error {
		svc.Spec.Selector = labels
		svc.Spec.Ports = []corev1.ServicePort{
			{
				Name:       "http",
				Port:       80,
				TargetPort: intstr.FromInt32(80),
				Protocol:   corev1.ProtocolTCP,
			},
		}
		return controllerutil.SetControllerReference(helloApp, svc, r.Scheme)
	})
	if err != nil {
		return "", err
	}
	if op != controllerutil.OperationResultNone {
		logger.Info("Reconciled child Service", "service", svcName, "operation", op)
	}

	return svcName, nil
}
