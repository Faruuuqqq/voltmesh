# VoltMesh

**Distributed EV Charging Platform — Connect. Charge. Scale.**

VoltMesh is a virtual Charging Station Management System (CSMS) built with Go, React, PostgreSQL and Kafka. It demonstrates event-driven charger communication, concurrent reservations, offline recovery, idempotent simulated billing and smart power allocation using a subset of OCPP 2.0.1.

> Development status: V2 checkpoint. The multi-gateway configuration is experimental and has not passed full end-to-end integration tests. Not intended for production chargers or real payments.

![EV charging microhub](frontend/public/hub.png)

## Highlights

- WebSocket gateway with virtual charger fleet and durable SQLite offline replay.
- Transactional inbox/outbox, duplicate and out-of-order event handling.
- Reservation concurrency control and simulated billing in IDR.
- Smart charging: max-min fairness, priority and deadline ordering, and manual peak cap.
- Experimental multi-gateway deployment with PostgreSQL ownership leases and fencing.
- React operations console, Prometheus and Grafana configuration.

## Quick start

```bash
docker compose up --build -d
```

Open http://localhost:8080 and select **Open demo workspace**. Docker Engine or Docker Desktop with Compose v2 is required. See the Indonesian guide below for demo accounts, monitoring and distributed mode.

## Engineering evidence

The original V1 benchmark reports a short 1,000-connection run (approximately 99 seconds, Kafka relay disabled), not a sustained production throughput result. V2 smart-charging unit-test results and full-build limitations are recorded in [the benchmark directory](benchmarks/README.md) and [the V2 changelog](docs/CHANGELOG-V2.md). No new runtime or integration tests were run for this branding-only release.

## Roadmap

- Verify V2 builds, Docker Compose integration and multi-gateway failover.
- Extend distributed coordination, telemetry storage and dynamic smart charging.
- Harden authentication, TLS and observability.
- Validate sustained load with Kafka enabled and prepare cloud deployment.

## Compatibility and naming

VoltMesh was previously named ChargeGrid. Existing demo credentials, Go module paths, service identifiers, metric names, historical reports and benchmark screenshots are retained to avoid breaking compatibility. The demo configuration contains public sample credentials; do not expose it to the internet or commit your own `.env` file.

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

### Mode distributed (V2, eksperimental)

Mode default di atas dipertahankan. Untuk mencoba API terpisah, dua gateway dan worker, gunakan:

```sh
docker compose -f compose.yaml -f compose.distributed.yaml up --build -d
```

Lihat [panduan distributed gateway](docs/distributed.md) dan [status V2](docs/CHANGELOG-V2.md). Konfigurasi baru belum diuji end-to-end karena keterbatasan lingkungan pengerjaan. Halaman Smart charging kini menyediakan pilihan fair, priority, deadline dan peak cap manual.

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
| Operasi | Compose, Prometheus, Grafana, GitHub Actions, contoh Kubernetes dan Terraform lokal |

Setelan awal membuat 100 stasiun dengan dua EVSE per stasiun di lima lokasi. Simulator memulai sebagian sesi secara deterministik. Setiap EVSE memiliki satu konektor dalam demo. Riwayat 14 hari berawalan DEMO dibuat hanya saat inisialisasi supaya grafik dapat langsung digunakan. Setel `HISTORY=false` sebelum inisialisasi bila hanya menginginkan data dari simulator. Grafik membandingkan jam lengkap terakhir terhadap periode sebelumnya. Angka meter dan status menggunakan data yang terus diperbarui.

## Pemantauan dan pengujian

Jalankan `docker compose --profile monitoring up --build -d` untuk menambahkan [Prometheus](http://localhost:9090) dan [Grafana](http://localhost:3000). Akun Grafana lokal menggunakan `admin` dan password awal `ChargeGrid-Demo!`. Cari dashboard **VoltMesh Operations**. [Health check](http://localhost:8080/healthz) dan [metrik](http://localhost:8080/metrics) tersedia lewat API.

- [Arsitektur dan kontrak OCPP](docs/architecture.md)
- [Referensi API dan panduan pengembangan](docs/api.md)
- [Pengujian dan hasil benchmark](benchmarks/README.md)
- [Deployment Kubernetes lokal](infrastructure/README.md)

**Batas penggunaan** — Mode standar menggunakan satu gateway; overlay V2 menyediakan dua gateway eksperimental. Proyek mendukung sebagian pesan OCPP 2.0.1. Seluruh kontrol daya, autentikasi pengemudi dan billing ditujukan untuk perangkat virtual. Tidak ada pembayaran asli, sertifikasi OCPP, interoperabilitas charger fisik, atau deployment cloud. Uji 1.000 perangkat merupakan uji singkat. Detail kegagalan yang diuji dan batasannya ada di laporan benchmark.

## Jika ada kendala

- **Port sudah dipakai** — ubah PORT di .env dan ulangi Compose. Buka port yang baru.
- **Jumlah online masih nol** — periksa log api, db dan simulator. Pastikan DEVICE_SECRET dan jumlah stasiun sesuai dengan data yang digunakan saat registrasi. Simulator menyambung ulang otomatis.
- **Outbox bertambah** — periksa `docker compose logs kafka api`. Selama Kafka terputus, PostgreSQL tetap menyimpan antrean. Setelah broker aktif, jumlah pending akan turun.
- **Ganti skala eksperimen** — pakai proyek Compose baru, misalnya `docker compose -p cg1000 up --build -d`, setelah mengubah STATIONS dan menghentikan proyek awal. Gunakan nama proyek yang sama saat menghentikannya. Ini memisahkan data laboratorium tanpa menghapus volume lama.
- **Ruang disk** — event dan riwayat PostgreSQL tumbuh selama simulator aktif. Hentikan stack setelah demo. Belum ada kebijakan retensi otomatis PostgreSQL.
