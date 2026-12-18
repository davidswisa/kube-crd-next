CONTROLLER_GEN ?= $(shell go env GOPATH)/bin/controller-gen
IMG ?= hello-crd-controller:v0.1.0
K3S_CONTAINER ?= k3s-service

.PHONY: manifests run deploy clean

## Generate DeepCopy methods and CRD/RBAC YAML manifests.
manifests:
	$(CONTROLLER_GEN) object paths="./api/..."
	$(CONTROLLER_GEN) crd rbac:roleName=manager-role paths="./..." output:crd:artifacts:config=config/crd/bases output:rbac:artifacts:config=config/rbac

## Run the controller locally against the cluster (for development).
run: manifests
	kubectl apply -f config/crd/bases
	go run ./cmd/main.go

## Build binary + image, load into k3s, and deploy CRD, RBAC, and Controller Pod.
deploy: manifests
	CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -o bin/manager ./cmd/main.go
	docker build -t $(IMG) .
	docker save $(IMG) | docker exec -i $(K3S_CONTAINER) ctr -n k8s.io images import -
	kubectl apply -f config/crd/bases
	kubectl apply -f config/rbac
	kubectl apply -f config/manager/manager.yaml
	kubectl -n demo-ns rollout restart deployment/hello-controller-manager

## Remove all HelloApp CRs (safely stripping finalizers if controller is stopped), controller Deployment, RBAC, and CRD.
clean:
	-kubectl delete helloapps --all -A --wait=false --ignore-not-found
	@if kubectl get crd helloapps.demo.example.com >/dev/null 2>&1; then \
		for item in $$(kubectl get helloapps -A -o jsonpath='{range .items[*]}{.metadata.namespace}/{.metadata.name}{" "}{end}' 2>/dev/null); do \
			ns=$${item%/*}; name=$${item#*/}; \
			kubectl patch helloapp "$$name" -n "$$ns" --type=merge -p '{"metadata":{"finalizers":null}}' 2>/dev/null || true; \
		done; \
	fi
	kubectl delete -f config/manager/manager.yaml --ignore-not-found
	kubectl delete -f config/rbac --ignore-not-found
	kubectl delete -f config/crd/bases --ignore-not-found




