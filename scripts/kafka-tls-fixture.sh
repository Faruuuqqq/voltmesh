#!/usr/bin/env bash
set -euo pipefail
# Disposable test keys only. Never reuse for external brokers.
dir=certs/kafka
umask 077
mkdir -p "$dir"
[[ ! -e "$dir/ca.key" ]] || { echo "Existing test CA; use an isolated checkout" >&2; exit 1; }
openssl req -x509 -newkey rsa:2048 -nodes -days 2 -subj '/CN=VoltMesh Test Kafka CA' -keyout "$dir/ca.key" -out "$dir/ca.crt" -addext 'basicConstraints=critical,CA:TRUE'
openssl req -newkey rsa:2048 -nodes -subj '/CN=kafka' -keyout "$dir/broker.key" -out "$dir/broker.csr"
printf 'subjectAltName=DNS:kafka,DNS:localhost\nextendedKeyUsage=serverAuth\n' > "$dir/broker.ext"
openssl x509 -req -in "$dir/broker.csr" -CA "$dir/ca.crt" -CAkey "$dir/ca.key" -CAcreateserial -days 2 -extfile "$dir/broker.ext" -out "$dir/broker.crt"
openssl pkcs12 -export -in "$dir/broker.crt" -inkey "$dir/broker.key" -certfile "$dir/ca.crt" -name kafka -passout pass:fixture-only-keystore -out "$dir/broker.p12"
printf '%s' fixture-only-keystore > "$dir/password"
printf 'KafkaServer { org.apache.kafka.common.security.scram.ScramLoginModule required; };\n' > "$dir/jaas.conf"
chmod 644 "$dir/ca.crt"
# CI runner can sudo chown; only broker runtime receives its keystore.
sudo chown 1000:1000 "$dir/broker.p12" "$dir/password" "$dir/jaas.conf"
