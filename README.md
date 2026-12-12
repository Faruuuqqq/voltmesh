# VoltMesh

**Distributed EV Charging Platform — Connect. Charge. Scale.**

![EV charging microhub](frontend/public/hub.png)

VoltMesh is a Go-based Charging Station Management System (CSMS) and React operations console for virtual EV charging networks. It demonstrates distributed WebSocket ownership, event-driven processing, fault recovery, energy-aware scheduling, tenant isolation and cloud-native deployment using a subset of OCPP 2.0.1.

[![Verify](https://github.com/Faruuuqqq/voltmesh/actions/workflows/verify.yml/badge.svg)](https://github.com/Faruuuqqq/voltmesh/actions/workflows/verify.yml) [![Kubernetes](https://github.com/Faruuuqqq/voltmesh/actions/workflows/kubernetes.yml/badge.svg)](https://github.com/Faruuuqqq/voltmesh/actions/workflows/kubernetes.yml)

> [VoltMesh v0.7.0](https://github.com/Faruuuqqq/voltmesh/releases/tag/v0.7.0) is the verified portfolio baseline merged in PR #1. Simulation only: not OCPP-certified, not approved for physical charger control, and not a real payment system. Check CI for the exact commit under evaluation.

## Architecture

```mermaid
flowchart LR
    UI[React operations console] --> API[Control API]
    API --> REDIS[Redis rate limiting]
    API --> DB[(PostgreSQL / TimescaleDB)]
    API -. gRPC mTLS wake .-> GW[OCPP gateway replicas]
    DEV[Virtual charger fleet / SQLite] <-->|WebSocket| GW
    GW --> DB
    S[Smart charging scheduler] --> DB
    DB --> R[Outbox relay]
    R --> K[Kafka]
    K --> P[Idempotent projector]
    P --> DB
    API -. OTLP .-> O[Jaeger / Prometheus]
    GW -. OTLP .-> O
    R -. OTLP .-> O
    P -. OTLP .-> O
```

PostgreSQL is the authoritative command queue and gateway lease store. gRPC wakes are optional; polling recovers missed notifications. The transactional outbox is at-least-once, and projections deduplicate event IDs. Automatic reduction-first profiles require explicit simulator-only enablement; the default is shadow scheduling.

## Engineering highlights

| Area | Implementation |
| --- | --- |
| Backend | Go 1.24, Chi, pgx, Goose, OCPP WebSockets, protobuf/gRPC |
| Data | PostgreSQL, optional TimescaleDB, retention and rollups, Kafka, Redis |
| Reliability | Leases, generation fencing, outbox, SQLite replay, fault injection |
| Security | Argon2id, short-lived JWT, rotating refresh credentials, tenant scope, optional mTLS and Kafka TLS/SCRAM |
| Energy | Fair/priority/deadline/energy planning, persistent targets, simulated reduction-first barrier |
| Finance | Simulated IDR bills and append-only correction ledger |
| Frontend | React, TypeScript, TanStack Query, Recharts, Tailwind and shadcn-style primitives |
| Infrastructure | Docker Compose, Helm, kind, Terraform for an existing cluster, OCI publish workflow |
| Verification | Go race tests, E2E, Testcontainers, Toxiproxy, Kubernetes failover, benchmark artifacts |

## Release

The verified `v0.7.0` tag points to `3397adc`. [Release](https://github.com/Faruuuqqq/voltmesh/releases/tag/v0.7.0) and amd64 OCI image `ghcr.io/faruuuqqq/voltmesh:v0.7.0` were published by [release CI](https://github.com/Faruuuqqq/voltmesh/actions/runs/48962851836). Package anonymous-pull visibility is not verified. Use Compose to run the full stack; the image alone is not the complete application deployment.

## Quick start

```bash
docker compose up --build -d
```

Open http://localhost:8080. Use **Open demo workspace** for local demonstration only. Docker Engine/Desktop with Compose v2 is required. For distributed services:

```bash
docker compose -f compose.yaml -f compose.distributed.yaml up --build -d
```

![Operations dashboard — historical local screenshot](docs/screenshots/dashboard.png)

## Measured engineering evidence

The Kubernetes baseline at commit `49511f7` connected 20 stations, verified gateway replacement and API scaling, and handled **13,214 requests with zero errors at 880.57 requests/s** (p95 13.42 ms). Eight concurrent clients, 15-second closed-loop read benchmark on a shared CI runner; not production capacity. [Report and raw data](docs/benchmark-report.md).

All four 100–2,000 station Kafka-enabled matrix jobs passed at commit `a54ed2f`. The 2,000-station run maintained 2,000 online, observed 556.42 projected events/s, and measured API p95 372.49 ms with zero HTTP errors. This was a short shared-runner test, not a sustained capacity guarantee. The results expose a read-latency scaling tradeoff; JSON evidence is linked in the report. See [benchmark protocol](docs/benchmarking.md) and [CI](https://github.com/Faruuuqqq/voltmesh/actions/workflows/fleet-benchmark.yml). Historical V1 results remain separately documented.

## Documentation

- [Architecture and OCPP scope](docs/architecture.md)
- [API reference](docs/api.md)
- [Kubernetes lab](docs/kubernetes.md) · [Terraform deployment](docs/cloud-deployment.md) · [No-cost deployment](docs/free-deployment.md)
- [Session security](docs/security-sessions.md) · [Kafka TLS/SCRAM](docs/kafka-security.md) · [Certificate lifecycle](docs/certificate-lifecycle.md)
- [Automatic simulation profiles](docs/auto-charging.md) · [Energy targets and billing](docs/ADR-006-energy-billing.md)
- [Test and release checklist](docs/release-checklist.md) · [Benchmark report](docs/benchmark-report.md)

## Compatibility

VoltMesh was previously ChargeGrid. Historical module paths, demo credentials and metric names are retained for compatibility. No cloud resources are created automatically. Production infrastructure, independent electrical protection, external billing and certification are outside this demonstration.

## Panduan penggunaan (Bahasa Indonesia)

**Charging Station Management System (CSMS)** untuk memantau dan mengendalikan jaringan pengisian kendaraan listrik virtual. Versi ini memuat konsol operator, backend Go dan simulator mandiri dengan koneksi OCPP 2.0.1 melalui WebSocket.

![Dashboard operator dari pengujian lokal](docs/screenshots/dashboard.png)

## Jalankan di laptop

Gunakan Docker Desktop dengan Linux containers atau Docker Engine dan Compose v2. Koneksi internet diperlukan untuk mengunduh image dan dependensi saat build pertama. Semua harga, perusahaan, perangkat, nama pengguna, sesi dan kejadian merupakan simulasi.

1. Ekstrak ZIP terlebih dahulu. Buka folder **VoltMesh** yang memuat `compose.yaml`.
2. Nyalakan Docker. Di Windows, klik dua kali **start.bat**. Di macOS atau Linux jalankan `sh start.sh`. Alternatif dari terminal VS Code di semua platform adalah `docker compose up --build -d`.
3. Buka [http://localhost:8080](http://localhost:8080) dan klik **Open demo workspace** untuk masuk sebagai admin. Tunggu proses seed dan boot stasiun selesai. Jika Docker baru selesai membangun image, cek `docker compose logs -f api simulator`.
4. Hentikan dengan `docker compose --profile monitoring down`. Volume PostgreSQL, Kafka dan SQLite tetap tersimpan.

API menyajikan hasil build React pada port yang sama. Tidak perlu membuka HTML secara langsung. Untuk menggunakan port lain, salin `.env.example` ke `.env` sebelum menjalankan Compose, lalu ubah `PORT`.

### Mode distributed

Mode default di atas dipertahankan. Untuk mencoba API terpisah, dua gateway dan worker, gunakan:

```sh
docker compose -f compose.yaml -f compose.distributed.yaml up --build -d
```

Lihat [panduan distributed gateway](docs/distributed.md) dan [status V2](docs/CHANGELOG-V2.md). Konfigurasi distributed sudah melewati pengujian CI; periksa commit yang digunakan. Halaman Smart charging kini menyediakan pilihan fair, priority, deadline dan peak cap manual.

### Akun demo

Password awal semua akun adalah `ChargeGrid-Demo!`. Gunakan menu profil di kanan atas untuk keluar dan mencoba akun lain.

| Email | Peran dan akses |
| --- | --- |
| admin@chargegrid.local | Administrator organisasi, lokasi, provisioning dan akun |
| operator@chargegrid.local | Operasi jaringan, remote command, simulasi dan audit |
| manager@chargegrid.local | Manajer lokasi JKT, termasuk alokasi daya |
| tech@chargegrid.local | Diagnostik, event dan tindak lanjut gangguan |
| finance@chargegrid.local | Analitik dan tagihan IDR |
| driver@chargegrid.local | Reservasi serta mulai dan berhenti untuk sesi sendiri |

Default untuk demo lokal. Jangan buka port ke internet. Password demo dan kunci contoh diketahui publik. Gunakan kredensial acak terpisah sebelum inisialisasi untuk lingkungan lain. Password operator awal dan rahasia perangkat disimpan saat pembuatan pertama. Mengganti nilai di konfigurasi saja tidak merotasi data yang sudah tersimpan.

## Demo yang bisa dicoba

| Langkah | Tindakan | Hasil yang diperiksa |
| --- | --- | --- |
| 1 | Buka **Station explorer**, filter Available lalu pilih satu stasiun. Tekan **Start session**. | Lihat respons di Remote commands, tunggu meter bertambah. |
| 2 | Salin ID stasiun. Di **Simulation lab** pilih stasiun tersebut dan jalankan **Network outage**. | Status berubah menjadi Offline. Sesi tetap terbuka dan data terakhir diberi tanda Stale. |
| 3 | Setelah 10–15 detik pilih **Reconnect** atau tunggu 30 detik. | Di detail stasiun, Telemetry menampilkan Offline replay. Periksa seqNo di Event explorer. |
| 4 | Jalankan **Duplicate event**, lalu **Out-of-order delivery**. | Periksa counter duplikasi di /metrics. Celah urutan dicatat di Incident center. Sesi pulih saat event yang tertinggal masuk. |
| 5 | Buka **Smart charging**, pilih lokasi yang sama, ubah batas lalu kirim. | Bandingkan Proposed dan Applied. Simulasikan Reject next profile sebelum pengiriman berikutnya untuk menguji penolakan. |
| 6 | Hentikan sesi di detail stasiun. | Di Billing klik transaksi untuk membaca meter awal, meter akhir, tarif dan biaya. |
| 7 | Masuk sebagai driver, buat reservasi untuk port tersedia dengan waktu mulai kosong. | Setelah Confirmed pilih Start session pada reservasi. Hentikan lewat Live sessions. |

**Meter reset** sengaja menghasilkan pembacaan yang meragukan pada sesi aktif. Tagihan untuk sesi itu ditahan sampai ditinjau. Gunakan transaksi terpisah jika ingin memperagakan penghitungan normal.

![Simulation Lab](docs/screenshots/lab.png)

## Isi proyek

| Bagian | Implementasi |
| --- | --- |
| Backend | Go 1.24, Chi, Coder WebSocket, pgx, sqlc, Goose, JWT dan Argon2id |
| Simulator | Go, goroutine per stasiun, SQLite WAL, antrean persisten, reconnect dengan backoff dan jitter |
| Penyimpanan | PostgreSQL, exclusion constraint, indeks sesi aktif, agregasi per jam |
| Event | Inbox dan outbox transaksional, Apache Kafka, franz-go, proyeksi idempoten |
| Console | React, TypeScript, Vite, TanStack Query, Recharts, Lucide, CSS responsif, SSE |
| Operasi | Compose, Prometheus, Grafana, GitHub Actions, Helm/kind dan Terraform untuk cluster yang sudah ada |

Setelan awal membuat 100 stasiun dengan dua EVSE per stasiun di lima lokasi. Simulator memulai sebagian sesi secara deterministik. Setiap EVSE memiliki satu konektor dalam demo. Riwayat 14 hari berawalan DEMO dibuat hanya saat inisialisasi supaya grafik dapat langsung digunakan. Setel `HISTORY=false` sebelum inisialisasi bila hanya menginginkan data dari simulator. Grafik membandingkan jam lengkap terakhir terhadap periode sebelumnya. Angka meter dan status menggunakan data yang terus diperbarui.

## Pemantauan dan pengujian

Jalankan `docker compose --profile monitoring up --build -d` untuk menambahkan [Prometheus](http://localhost:9090) dan [Grafana](http://localhost:3000). Akun Grafana lokal menggunakan `admin` dan password awal `ChargeGrid-Demo!`. Cari dashboard **VoltMesh Operations**. [Health check](http://localhost:8080/healthz) dan [metrik](http://localhost:8080/metrics) tersedia lewat API.

- [Arsitektur dan kontrak OCPP](docs/architecture.md)
- [Referensi API dan panduan pengembangan](docs/api.md)
- [Pengujian dan hasil benchmark](benchmarks/README.md)
- [Deployment Kubernetes lokal](infrastructure/README.md)

**Batas penggunaan** — Mode standar menggunakan satu gateway; overlay distributed menyediakan dua gateway. Proyek mendukung sebagian pesan OCPP 2.0.1. Seluruh kontrol daya, autentikasi pengemudi dan billing ditujukan untuk perangkat virtual. Tidak ada pembayaran asli, sertifikasi OCPP, interoperabilitas charger fisik, atau deployment cloud. Uji 1.000 perangkat merupakan uji singkat. Detail kegagalan yang diuji dan batasannya ada di laporan benchmark.

## Jika ada kendala

- **Port sudah dipakai** — ubah PORT di .env dan ulangi Compose. Buka port yang baru.
- **Jumlah online masih nol** — periksa log api, db dan simulator. Pastikan DEVICE_SECRET dan jumlah stasiun sesuai dengan data yang digunakan saat registrasi. Simulator menyambung ulang otomatis.
- **Outbox bertambah** — periksa `docker compose logs kafka api`. Selama Kafka terputus, PostgreSQL tetap menyimpan antrean. Setelah broker aktif, jumlah pending akan turun.
- **Ganti skala eksperimen** — pakai proyek Compose baru, misalnya `docker compose -p cg1000 up --build -d`, setelah mengubah STATIONS dan menghentikan proyek awal. Gunakan nama proyek yang sama saat menghentikannya. Ini memisahkan data laboratorium tanpa menghapus volume lama.
- **Ruang disk** — event dan riwayat PostgreSQL tumbuh selama simulator aktif. Hentikan stack setelah demo. Belum ada kebijakan retensi otomatis PostgreSQL.
