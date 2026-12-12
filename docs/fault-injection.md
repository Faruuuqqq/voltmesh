# RPC network failure exercise

Run only on an isolated demo:

    STATIONS=20 HISTORY=false docker compose -f compose.yaml -f compose.distributed.yaml -f compose.faults.yaml up --build -d
    STATIONS=20 python3 tests/rpc_faults.py

The test creates two Toxiproxy TCP proxies on the internal network, disables both, submits an OCPP command, requires an Accepted response from the simulator, checks an RPC failure metric, and restores both proxies in finally. It does not simulate loss of PostgreSQL, Kafka or the OCPP socket. It verifies the durable polling fallback, not an exactly-once guarantee or successful RPC after restoration (the unit test checks authenticated RPC delivery). Do not expose the Toxiproxy management API outside localhost. This suite uses Compose, not Testcontainers. Testcontainers and latency/packet-loss experiments remain outstanding.
