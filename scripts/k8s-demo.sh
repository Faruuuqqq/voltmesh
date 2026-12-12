#!/usr/bin/env bash
set -euo pipefail
# Explicit local kind context guard. Never install disposable dependencies into a cloud cluster.
context="$(kubectl config current-context)"
[[ "$context" == kind-* ]] || { echo "This script requires a kind context" >&2; exit 1; }
namespace="${NAMESPACE:-voltmesh-demo}"
release="${RELEASE:-voltmesh}"
tag="${IMAGE_TAG:-dev}"
kubectl create namespace "$namespace" --dry-run=client -o yaml | kubectl apply -f -
if ! kubectl -n "$namespace" get secret voltmesh-demo-db >/dev/null 2>&1; then
  db_password="$(openssl rand -hex 24)"
  kubectl -n "$namespace" create secret generic voltmesh-demo-db --from-literal=password="$db_password"
  kubectl -n "$namespace" create secret generic voltmesh-runtime \
    --from-literal=DATABASE_URL="postgres://cg:$db_password@postgres:5432/chargegrid?sslmode=disable" \
    --from-literal=JWT_SECRET="$(openssl rand -hex 32)" \
    --from-literal=SIM_KEY="$(openssl rand -hex 32)" \
    --from-literal=DEVICE_SECRET="$(openssl rand -hex 32)" \
    --from-literal=DISPATCH_RPC_SECRET="$(openssl rand -hex 32)" \
    --from-literal=DEMO_PASSWORD="${DEMO_PASSWORD:-ChargeGrid-Demo!}"
fi
kubectl -n "$namespace" apply -f infrastructure/kubernetes/demo-dependencies.yaml
for name in postgres redis kafka; do
  kubectl -n "$namespace" rollout status deployment/"$name" --timeout=240s
done
helm upgrade --install "$release" infrastructure/helm/voltmesh -n "$namespace" \
  -f infrastructure/helm/voltmesh/values-demo.yaml --set-string image.tag="$tag" --wait --timeout 8m
