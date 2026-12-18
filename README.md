# HelloApp Kubernetes CRD & Controller in Go

A minimal, from-scratch Kubernetes Custom Resource Definition (CRD) and Controller built in Go using `apimachinery`, `controller-runtime`, and `controller-gen`.

---

## Architecture Overview

This project defines a custom Kubernetes resource **`HelloApp`** (`helloapps.demo.example.com`).
When a user applies a `HelloApp` resource specifying `spec.message` and `spec.count`, the Go Operator:
1. Registers a **Finalizer** (`demo.example.com/cleanup-finalizer`) for pre-delete external cleanup.
2. Creates and self-heals a child **`ConfigMap`** (`<name>-greeting`), **`Deployment`** (`<name>-web` with `spec.count` Nginx Pods), and **`Service`** (`<name>-svc`)—all bound via **`OwnerReferences`**.
3. Automatically rolls Pods when `spec.message` changes (via a `config-hash` Pod template annotation) and reports live `availableReplicas`, `serviceURL`, and `ready` back into `HelloApp.status`.

```mermaid
flowchart LR
    A[Go Structs & RBAC Markers] -->|make manifests| B[CRD & RBAC YAML]
    B -->|make deploy| C[(Kubernetes API)]
    D[Sample CR\nconfig/samples] -->|kubectl apply| C
    C <-->|Watch & Reconcile| E[Controller Pod\ndemo-ns]
    E -->|Creates & Owns| F[ConfigMap: index.html]
    E -->|Creates & Owns| G[Deployment: Nginx Pods]
    E -->|Creates & Owns| H[Service: ClusterIP :80]
```

---

## Project Structure

```text
.
├── api/v1alpha1/
│   ├── helloapp_types.go          # CRD Go types (Spec, Status, validation & printer markers)
│   ├── groupversion_info.go       # Registers HelloApp & HelloAppList into K8s Scheme
│   └── zz_generated.deepcopy.go   # Auto-generated DeepCopyObject methods (via controller-gen)
├── cmd/
│   └── main.go                    # Controller Manager entrypoint
├── config/
│   ├── crd/bases/
│   │   └── demo.example.com_helloapps.yaml  # Auto-generated OpenAPI v3 CRD manifest
│   ├── rbac/
│   │   └── role.yaml              # Auto-generated ClusterRole (via +kubebuilder:rbac markers)
│   ├── manager/
│   │   └── manager.yaml           # Namespace, ServiceAccount, ClusterRoleBinding & Deployment
│   └── samples/
│       └── helloapp_sample.yaml   # Sample HelloApp Custom Resource (CR)
├── internal/controller/
│   ├── helloapp_controller.go     # Main Reconcile orchestrator & Finalizer lifecycle
│   ├── resources_configmap.go     # Child ConfigMap builder & config-hash calculation
│   ├── resources_deployment.go    # Child Nginx Deployment builder
│   └── resources_service.go       # Child ClusterIP Service builder
├── Dockerfile                     # Minimal FROM scratch image for the static Go binary
├── Makefile                       # Targets for codegen, local dev, Docker build, and K8s deploy
└── go.mod
```

---

## Prerequisites

- **Go** (1.22+)
- **`kubectl`** connected to a running Kubernetes cluster (`kubectl cluster-info`)
- **`controller-gen`** CLI:
  ```bash
  go install sigs.k8s.io/controller-tools/cmd/controller-gen@latest
  ```

---

## How It Works (Step-by-Step)

1. **API Types (`api/v1alpha1/helloapp_types.go`)**:
   - `HelloAppSpec` defines desired inputs (`message` and `count` with `1..10` OpenAPI validation).
   - `HelloAppStatus` defines observed state (`renderedGreeting` and `ready`).
   - `+kubebuilder:*` comment markers configure status subresources, schema validation, and custom `kubectl get` columns.
2. **Scheme & DeepCopy (`api/v1alpha1/groupversion_info.go` & `zz_generated.deepcopy.go`)**:
   - Maps Go structs to GroupVersionKind `demo.example.com/v1alpha1, Kind=HelloApp`.
   - `make generate` generates `DeepCopyObject()` methods required by `runtime.Object`.
3. **CRD Manifest (`config/crd/bases/demo.example.com_helloapps.yaml`)**:
   - `make manifests` inspects Go structs/markers and generates the Kubernetes `CustomResourceDefinition` YAML.
4. **Reconciler (`internal/controller/helloapp_controller.go`)**:
   - Watches `HelloApp` events, computes the greeting string, checks idempotency, and updates `/status` via `r.Status().Update()`.

---

## Quickstart: Run & Verify

### 1. Generate DeepCopy Code & CRD/RBAC Manifests
Whenever you modify `api/v1alpha1/helloapp_types.go` or RBAC markers, regenerate code and YAML:
```bash
make manifests
```

### 2. Install the CRD into Kubernetes
Register the `HelloApp` resource type in your cluster:
```bash
kubectl apply -f config/crd/bases
```
Verify the CRD exists:
```bash
kubectl get crd helloapps.demo.example.com
```

### 3. Apply a Sample Custom Resource (Before Starting Controller)
```bash
kubectl create namespace demo-ns --dry-run=client -o yaml | kubectl apply -f -
kubectl apply -f config/samples/helloapp_sample.yaml
kubectl get helloapps -n demo-ns
```
Expected output (`READY` is blank because the controller isn't running yet):
```text
NAME             MESSAGE              COUNT   CONFIGMAP   READY
my-first-hello   Hello from Go CRD!   3
```

### 4. Start the Go Controller
In a terminal, run the controller locally against your cluster:
```bash
make run
```
*(Leave this running, or open a second terminal for the verification steps below.)*

### 5. Verify Reconciliation, Live HTTP Pods & Status Updates
Check the custom resource table (custom printer columns):
```bash
kubectl get helloapps -n demo-ns
```
Expected output:
```text
NAME             MESSAGE              DESIRED   AVAILABLE   URL                                                   READY
my-first-hello   Hello from Go CRD!   3         3           http://my-first-hello-svc.demo-ns.svc.cluster.local   true
```

Test the live HTTP web server created by your `HelloApp` CRD!
```bash
kubectl -n demo-ns exec deploy/my-first-hello-web -- wget -qO- http://my-first-hello-svc.demo-ns.svc.cluster.local
```
Expected HTML response:
```html
<!DOCTYPE html>
<html><body><h1>Hello from Go CRD! | Hello from Go CRD! | Hello from Go CRD!</h1><p>Served by HelloApp <b>my-first-hello</b> (replicas: 3)</p></body></html>
```

*(Or port-forward to open in your browser: `kubectl -n demo-ns port-forward svc/my-first-hello-svc 8088:80` -> `http://localhost:8088`)*

### 6. Verify OpenAPI Schema Validation
Try patching `spec.count` to `99` (exceeding `// +kubebuilder:validation:Maximum=10`):
```bash
kubectl patch helloapp my-first-hello -n demo-ns --type='merge' -p '{"spec":{"count":99}}'
```
Expected rejection from the Kubernetes API server:
```text
The HelloApp "my-first-hello" is invalid: spec.count: Invalid value: 99: spec.count in body should be less than or equal to 10
```

Try a valid update (`count: 2`) and check the updated greeting:
```bash
kubectl patch helloapp my-first-hello -n demo-ns --type='merge' -p '{"spec":{"count":2}}'
kubectl get helloapp my-first-hello -n demo-ns -o jsonpath='{.status.renderedGreeting}{"\n"}'
```

### 7. Verify Child `ConfigMap` & Self-Healing (`OwnerReferences`)
Inspect the child `ConfigMap` created by the operator:
```bash
kubectl get configmap my-first-hello-greeting -n demo-ns -o yaml
```
Delete the child `ConfigMap` manually and verify the controller immediately recreates it:
```bash
kubectl delete configmap my-first-hello-greeting -n demo-ns
kubectl get configmap my-first-hello-greeting -n demo-ns
```

### 8. Verify Finalizer Pre-Delete Hook
Check the finalizer attached to `HelloApp`:
```bash
kubectl get helloapp my-first-hello -n demo-ns -o jsonpath='{.metadata.finalizers}{"\n"}'
```
Delete `HelloApp` and observe the pre-delete cleanup logs in the controller output (and confirm the owned `ConfigMap` is garbage-collected automatically):
```bash
kubectl delete helloapp my-first-hello -n demo-ns
kubectl get configmap my-first-hello-greeting -n demo-ns # NotFound!
```

---

## Production Mode: Deploy Controller Inside Kubernetes

Instead of running `make run` on your host machine, you can build a minimal `FROM scratch` container image, generate least-privilege RBAC (`ClusterRole`), and run the controller as a `Deployment` inside the cluster (`demo-ns` namespace):

```bash
# Stop any local `make run` first, then run:
make deploy
```

Verify the controller Pod and watch its logs inside Kubernetes:
```bash
kubectl -n demo-ns get pods
kubectl -n demo-ns logs -f deployment/hello-controller-manager
```

Apply a `HelloApp` CR and watch the in-cluster Pod reconcile it:
```bash
kubectl apply -f config/samples/helloapp_sample.yaml
kubectl get helloapps -n demo-ns
```

---

## Cleanup

Delete sample resources, the in-cluster controller deployment/RBAC, and uninstall the CRD in one command:
```bash
make clean
```
