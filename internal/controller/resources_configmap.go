package controller

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"

	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"sigs.k8s.io/controller-runtime/pkg/controller/controllerutil"
	"sigs.k8s.io/controller-runtime/pkg/log"

	demov1alpha1 "example.com/hello-crd/api/v1alpha1"
)

// reconcileConfigMap creates or updates the child ConfigMap containing index.html
// and returns the ConfigMap name and a short SHA-256 hash of its HTML content.
func (r *HelloAppReconciler) reconcileConfigMap(
	ctx context.Context,
	helloApp *demov1alpha1.HelloApp,
	desiredGreeting string,
	replicas int32,
) (string, string, error) {
	logger := log.FromContext(ctx)

	htmlBody := fmt.Sprintf(
		"<!DOCTYPE html>\n<html><body><h1>%s</h1><p>Served by HelloApp <b>%s</b> (replicas: %d)</p></body></html>\n",
		desiredGreeting, helloApp.Name, replicas,
	)

	cmName := fmt.Sprintf("%s-greeting", helloApp.Name)
	cm := &corev1.ConfigMap{
		ObjectMeta: metav1.ObjectMeta{
			Name:      cmName,
			Namespace: helloApp.Namespace,
		},
	}

	op, err := controllerutil.CreateOrUpdate(ctx, r.Client, cm, func() error {
		if cm.Data == nil {
			cm.Data = make(map[string]string)
		}
		cm.Data["greeting"] = desiredGreeting
		cm.Data["count"] = fmt.Sprintf("%d", replicas)
		cm.Data["index.html"] = htmlBody
		return controllerutil.SetControllerReference(helloApp, cm, r.Scheme)
	})
	if err != nil {
		return "", "", err
	}
	if op != controllerutil.OperationResultNone {
		logger.Info("Reconciled child ConfigMap", "configMap", cmName, "operation", op)
	}

	// Compute a short hash of index.html so changing Spec.Message triggers a Pod rolling update.
	hashSum := sha256.Sum256([]byte(htmlBody))
	configHash := hex.EncodeToString(hashSum[:8])

	return cmName, configHash, nil
}
