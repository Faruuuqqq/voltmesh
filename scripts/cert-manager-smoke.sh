#!/usr/bin/env bash
set -euo pipefail
[[ "$(kubectl config current-context)" == kind-* ]] || { echo "Only run on disposable kind clusters"; exit 1; }
ns=voltmesh-demo
k(){ kubectl -n "$ns" "$@"; }
kubectl apply -n "$ns" -f infrastructure/kubernetes/cert-manager-test-issuer.yaml
k wait --for=condition=Ready certificate/fixture-ca --timeout=120s
k wait --for=condition=Ready issuer/fixture-ca --timeout=120s
helm upgrade voltmesh infrastructure/helm/voltmesh -n "$ns" -f infrastructure/helm/voltmesh/values-demo.yaml -f infrastructure/helm/voltmesh/values-cert-test.yaml --wait --timeout 8m
k wait --for=condition=Ready certificate/voltmesh-api-rpc certificate/voltmesh-gateway-rpc --timeout=120s
tmp=$(mktemp -d)
pid=""
trap '[[ -z "$pid" ]] || kill "$pid" 2>/dev/null || true; rm -rf "$tmp"' EXIT
umask 077
for name in ca.crt tls.crt tls.key; do
  k get secret voltmesh-api-rpc-tls -o json | jq -r --arg n "$name" '.data[$n]' | base64 -d > "$tmp/$name"
done
k port-forward service/voltmesh-gateway 19091:9091 > "$tmp/forward.log" 2>&1 &
pid=$!
fingerprint(){
  timeout 8 openssl s_client -connect 127.0.0.1:19091 -servername voltmesh-gateway -verify_hostname voltmesh-gateway -verify_return_error -CAfile "$tmp/ca.crt" -cert "$tmp/tls.crt" -key "$tmp/tls.key" </dev/null 2>/dev/null | openssl x509 -noout -fingerprint -sha256
}
old=""
for i in $(seq 1 30); do
  if old=$(fingerprint); then break; fi
  sleep 2
done
[[ -n "$old" ]]
# Force issuance in an isolated test only. A production renewal should use cert-manager's normal lifecycle.
k delete secret voltmesh-gateway-rpc-tls
new=""
for i in $(seq 1 90); do
  if new=$(fingerprint) && [[ "$new" != "$old" ]]; then
    echo "PASS: gateway presented reissued leaf over a new verified mTLS handshake without manual restart"
    exit 0
  fi
  sleep 3
done
echo "Gateway did not present renewed leaf" >&2
exit 1
