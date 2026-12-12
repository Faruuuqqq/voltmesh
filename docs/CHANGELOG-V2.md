# ChargeGrid V2 — checkpoint pengembangan

Perubahan dari ZIP sebelumnya:

- Pemisahan role runtime `all/api/gateway/worker` tanpa mengganti binary Go atau menghapus mode MVP.
- Migrasi PostgreSQL 003: gateway owner, lease, fencing generation untuk pesan dan perintah, cleanup lease.
- Overlay Compose dua gateway + NGINX, konfigurasi Prometheus multiprocess, dan tes failover.
- Kafka dead-letter untuk envelope invalid, commit offset setelah proyeksi, advisory lock pada relay outbox.
- Smart charging fair / priority / deadline dengan peak cap opsional; API dan UI preview plus input per EVSE.
- Opsi HTTPS/WSS native melalui pasangan file sertifikat/kunci.
- Workflow CI untuk verifikasi overlay dan smoke test failover (belum dieksekusi).

## Status verifikasi checkpoint ini

| Pemeriksaan | Status |
| --- | --- |
| Go unit test smartcharging dengan race detector (4 tes) | Lulus pada Go 1.23.2, mode GOPATH tanpa dependency |
| Transpilasi sintaks TSX Operations | Lulus dengan TypeScript global; bukan typecheck/build aplikasi |
| Parsing YAML Compose dan Prometheus | Lulus dengan PyYAML; bukan `docker compose config` |
| Test Python syntax | Lulus bila `py_compile` berhasil |
| Full Go build, dependency tests, integration tests | Belum, Go 1.24 dan dependensi tidak tersedia, jaringan unduhan terblokir |
| Full frontend build | Belum, node_modules tidak tersedia dan jaringan unduhan terblokir |
| Compose, Kafka, PostgreSQL, NGINX 1.28, failover | Belum dijalankan; Docker Engine tidak tersedia |
| Benchmark 1.000 devices, soak 2 jam, 500 events/s | Belum diulang; hasil lama tidak membuktikan V2 |

## Masih tersisa

Redis/go-redis, gRPC/protobuf, executable terpisah (saat ini role satu binary), TimescaleDB/partitioning/retention/backup, rekonsiliasi manual, dynamic allocation saat sesi berubah, policy persistence dan jaminan target energi, keamanan OCPP lengkap/mTLS/refresh dan revocation, OpenTelemetry/tracing/lag monitoring/Alertmanager, Testcontainers/Toxiproxy, full CI execution, Kubernetes multi-gateway, AWS provisioning/deploy, Tailwind/shadcn dan pekerjaan UI lainnya. Peak cap V2 adalah cap manual, bukan deteksi beban puncak otomatis. Batas daya rencana tidak membuktikan daya fisik aktual karena charger dapat menolak atau terlambat menerima profil.
