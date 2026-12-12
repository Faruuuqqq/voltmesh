# Distributed gateway — V2 development checkpoint

Mode default (`docker compose up --build -d`) tetap menjalankan modular monolith. Overlay opsional memisahkan tanggung jawab pada proses Go yang sama melalui `PROCESS_ROLE`: `api`, `gateway`, `worker`, atau `all`. Tidak ada Redis maupun gRPC pada checkpoint ini; PostgreSQL menjadi sumber kebenaran ownership dan antrean.

```mermaid
flowchart LR
 UI[React console] --> API[API process]
 SIM[Simulator + SQLite] --> LB[NGINX WebSocket proxy]
 LB --> GA[Gateway A]
 LB --> GB[Gateway B]
 API --> DB[(PostgreSQL)]
 GA <--> DB
 GB <--> DB
 W[Worker] <--> DB
 W <--> K[Kafka]
```

## Menjalankan

Hentikan stack lama terlebih dahulu. Jangan menjalankan binary lama pada database yang sama selama migrasi.

```sh
docker compose -f compose.yaml -f compose.distributed.yaml up --build -d
# Dashboard: http://localhost:8080; OCPP: ws://localhost:8081/ocpp/{stationId}
docker compose -f compose.yaml -f compose.distributed.yaml logs -f api gateway-a gateway-b worker simulator
# Opsional: --profile monitoring sebelum up
# Hentikan tanpa menghapus volume:
docker compose -f compose.yaml -f compose.distributed.yaml --profile monitoring down
```

API melakukan migration dan seed sebelum membuka HTTP. Gateway dan worker menunggu health check API. NGINX menyeimbangkan koneksi baru dan menggunakan DNS Docker untuk menemukan alamat gateway. Perpindahan gateway membutuhkan reconnect perangkat, bukan pemindahan socket aktif.

## Ownership dan fencing

- Saat WebSocket diterima, satu statement SQL mengubah `gateway_owner`, menaikkan `generation`, dan membuat lease 90 detik. Ingest valid dan respons perintah memperpanjang lease. Batas read idle 70 detik tetap berlaku.
- Ingest dan reply memverifikasi owner, generation, dan lease. Disconnect lama tidak dapat menghapus status koneksi pemilik baru. Scheduler menandai lease kedaluwarsa offline serta menaikkan generation.
- Dispatch mengambil command hanya untuk owner lokal yang masih online dan menyimpan `sent_generation`. Claim menggunakan `FOR UPDATE SKIP LOCKED`; sebelum write dilakukan pemeriksaan ulang fence.
- Perintah yang sudah diklaim tetapi koneksinya gagal tidak dikirim ulang otomatis, karena charger mungkin sudah menjalankannya. Perintah tersebut timeout dan membutuhkan pengecekan. PostgreSQL dan device tidak memiliki transaksi atomik bersama: fencing membatasi efek database, tetapi tidak menjamin exactly-once aksi fisik. Uji race/failover nyata masih diperlukan.
- Worker tunggal disarankan. Advisory transaction lock mencegah dua relay mengambil batch outbox bersamaan. Kafka tetap at-least-once: crash setelah publish sebelum commit dapat menghasilkan duplikasi; proyeksi sudah idempoten.
- Envelope Kafka yang tidak valid diteruskan ke `charging.deadletter.events` bersama topic, partition, offset, alasan, dan payload base64. Commit offset menunggu pengiriman DLQ dan proyeksi berhasil. DLQ dapat terduplikasi setelah crash; key stabil bukan jaminan deduplikasi broker.

## Metrik

`chargegrid_local_connections` adalah jumlah koneksi di proses tersebut. `chargegrid_connected_stations`, outbox pending, dan projected events merupakan gauge global dari DB; jangan menjumlahkannya antar proses. Counter event, reconnect, dan command timeout bersifat per proses. Overlay monitoring men-scrape semua proses; dashboard Grafana lama masih merupakan dashboard MVP dan belum diadaptasi sepenuhnya untuk agregasi multi-instance.

## Uji failover

Gunakan database baru untuk menghindari jumlah seed historis yang berbeda. Jalankan `STATIONS=20 HISTORY=false docker compose -p cgdist -f compose.yaml -f compose.distributed.yaml up --build -d` jika ingin eksperimen terisolasi; untuk menjalankan script dengan project name tersebut, set `COMPOSE_PROJECT_NAME=cgdist` dan `STATIONS=20` pada environment. Default script memakai project `chargegrid`.

```sh
STATIONS=20 python3 tests/distributed.py
```

Script menunggu dua owner, menghentikan gateway A, menunggu seluruh perangkat terhubung ke gateway B, mengirim remote command, lalu menyalakan gateway A. `TestGatewayOwnership` memakai PostgreSQL terisolasi untuk menguji stale generation, routing, dan expiry. Kedua uji tersebut tersedia tetapi **belum dijalankan dalam checkpoint V2**.

## TLS

`TLS_CERT_FILE` dan `TLS_KEY_FILE` dapat diset bersama untuk listener HTTPS/WSS native. Mount sertifikat yang dapat dibaca user runtime, dan gunakan CA yang dipercaya simulator. Mode Compose default masih HTTP/WS lokal; proxy TLS, mTLS, rotasi kredensial, dan validasi OCPP Security Profile belum lengkap. Jangan expose stack ini ke internet.
