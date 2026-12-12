#!/usr/bin/env bash
set -euo pipefail
umask 077
dir="${1:-certs/rpc}"
mkdir -p "$dir"
if [[ -e "$dir/ca.key" ]]; then echo "Refusing to overwrite existing CA" >&2; exit 1; fi
openssl req -x509 -newkey rsa:3072 -nodes -days 365 -subj '/CN=VoltMesh Local RPC CA' -keyout "$dir/ca.key" -out "$dir/ca.crt" -addext 'basicConstraints=critical,CA:TRUE' -addext 'keyUsage=critical,keyCertSign,cRLSign'
for name in api gateway-a gateway-b; do
  usage=serverAuth
  [[ "$name" == api ]] && usage=clientAuth
  openssl req -newkey rsa:2048 -nodes -subj "/CN=$name" -keyout "$dir/$name.key" -out "$dir/$name.csr"
  printf 'basicConstraints=critical,CA:FALSE\nkeyUsage=critical,digitalSignature,keyEncipherment\nextendedKeyUsage=%s\nsubjectAltName=DNS:%s\n' "$usage" "$name" > "$dir/$name.ext"
  openssl x509 -req -in "$dir/$name.csr" -CA "$dir/ca.crt" -CAkey "$dir/ca.key" -CAcreateserial -days 30 -sha256 -extfile "$dir/$name.ext" -out "$dir/$name.crt"
  rm "$dir/$name.csr" "$dir/$name.ext"
done
echo "Local certificates generated. Keep CA key offline; do not commit keys."
