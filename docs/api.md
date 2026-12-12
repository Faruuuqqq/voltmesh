# Pengembangan dan API

Semua route konsol memakai prefiks `/api/v1`. Gunakan JSON dan cookie HttpOnly yang diberikan saat login, atau header `Authorization: Bearer <token>`. Perubahan data memakai `Content-Type: application/json` termasuk DELETE. Waktu API dalam RFC 3339. UI menampilkan WIB. ID dan nama demo tidak merujuk operator sungguhan.

## Coba dari terminal

Contoh Bash berikut memakai port default. Ganti ID dan port EVSE dengan perangkat yang tersedia di instalasi sendiri.

```bash
BASE=http://localhost:8080/api/v1
COOKIE=$(mktemp)
curl -fsS -c "$COOKIE" -H 'Content-Type: application/json' \
  -d '{"email":"admin@chargegrid.local","password":"ChargeGrid-Demo!"}' "$BASE/auth/login" >/dev/null
curl -fsS -b "$COOKIE" "$BASE/stations/CS-JKT-001"
curl -fsS -b "$COOKIE" -H 'Content-Type: application/json' \
  -H "Idempotency-Key: demo-$(date +%s)" \
  -d '{"station":"CS-JKT-001","evse":1,"minutes":30}' "$BASE/reservations"
curl -fsS -b "$COOKIE" "$BASE/reservations"
rm "$COOKIE"
```

## Route

| Metode dan path | Isi atau fungsi |
| --- | --- |
| POST /auth/login, POST /auth/logout, GET /me | Login memakai email dan password. Logout memakai objek kosong. |
| GET /sites, GET /sites/{id}/power | Kapasitas, lokasi, jumlah online dan daya terukur |
| POST /sites | site, name, city, capacityW, tariff |
| GET /stations, GET /stations/{id} | Detail EVSE, connector dan status koneksi |
| POST /stations | station, site, serial, vendor, model, maxW. Password muncul sekali. |
| GET /stations/{id}/telemetry | 100 event meter terakhir |
| POST /stations/{id}/commands | evse dan action. Pilihan RequestStartTransaction, RequestStopTransaction, Reset, GetCompositeSchedule, ClearChargingProfile. Tambahkan reservation berupa nomor untuk memulai reservasi sendiri. |
| GET /commands, GET /commands/{id} | Pantau penerimaan perintah, payload dan respons perangkat |
| GET /sessions, GET /sessions/{id} | Tambahkan ?live=1 untuk sesi yang belum berakhir |
| GET /reservations, POST /reservations | station, evse, minutes, starts opsional. Header Idempotency-Key wajib saat membuat. |
| DELETE /reservations/{id} | Batalkan jadwal atau kirim CancelReservation |
| POST /sites/{id}/charging-plan | capacityW dalam watt, strategy (fair/priority/deadline), peakW opsional, preferences per EVSE; mengantrekan SetChargingProfile |
| GET /analytics, GET /billing | Energi per jam, rincian tagihan dan penahanan rekonsiliasi |
| GET /incidents, PATCH /incidents/{id} | status bernilai Acknowledged, Investigating atau Resolved, beserta note |
| GET /incidents/{id}/actions | Riwayat tindakan |
| GET /events, GET /events/stream | Inbox OCPP dan sinyal SSE untuk refresh data |
| POST /simulation | action dan station atau percent. Opsi disconnect, reconnect, peak, duplicate, delay, meter-reset, fault dan reject-profile |
| GET /audit-logs | Riwayat tindakan tulis operator |
| GET /members, POST /members | name, email, password, role, site opsional kecuali Manager |

Filter lokasi dengan `?site=JKT`. Event dan perintah juga menerima `?station=CS-JKT-001&action=Heartbeat`. Endpoint daftar mengembalikan data terbaru terbatas, termasuk maksimum 3.000 sesi atau tagihan, 500 reservasi atau insiden, dan 150 event atau perintah. CSV mengekspor data yang telah dimuat. Kode 202 memperlihatkan perintah masuk antrean. Tunggu respons charger melalui riwayat command dan event.

## WebSocket

Rute `ws://localhost:8080/ocpp/{stationId}` memerlukan subprotokol `ocpp2.0.1` dan autentikasi Basic. Contoh CALL setelah BootNotification adalah `[2,"hb-1","Heartbeat",{}]`. Simpan ID yang sama untuk retry pesan yang belum diakui. Satu ID baru dipakai untuk setiap pesan baru.

## Pengembangan native

Diperlukan Go 1.24+, compiler C untuk driver SQLite, Node.js 22+, serta PostgreSQL dengan hak membuat ekstensi btree_gist. Buat database terpisah yang kosong. Kafka opsional saat development. Jika variabel KAFKA_BROKERS kosong, outbox tetap menyimpan data sampai relay diaktifkan. Contoh Bash untuk environment lokal, jalankan ekspor pada kedua terminal Go.

```bash
set -a
. ./.env.example
set +a
export DATABASE_URL='postgres://cg:cg-local-only@127.0.0.1:5432/chargegrid?sslmode=disable'
# Bila ada broker lokal:
# export KAFKA_BROKERS=127.0.0.1:9092
```

1. Dari root jalankan `cd frontend && npm ci && npm run build && cd ..`.
2. Pada terminal pertama jalankan `go run ./cmd/api`. Goose otomatis menerapkan migrasi.
3. Pada terminal kedua jalankan `go run ./cmd/simulator`.
4. Jalankan `npm run dev` di folder frontend untuk hot reload opsional. Vite memproksi /api ke port 8080.

Query autentikasi dan metrik dibangkitkan memakai sqlc 1.29.0. Jalankan `sqlc generate` dari root setelah mengubah database/queries. Handler transaksi memakai pgx langsung agar lock dan batas commit eksplisit.

## Smart charging V2

Contoh body POST `/sites/JKT/charging-plan`:

```json
{"capacityW":120000,"peakW":80000,"strategy":"priority","preferences":[{"station":"CS-JKT-001","evse":1,"priority":100}]}
```

`strategy` default `fair`. `priority` (0–100) lebih tinggi didahulukan, atau gunakan `deadline` RFC3339 untuk mode deadline; tanpa deadline berada di urutan terakhir. Kelompok dengan rank sama berbagi daya max-min. Peak cap 0 menonaktifkan cap tambahan. Request hanya boleh memuat EVSE di lokasi yang dipilih, tanpa duplikasi. Respons mencantumkan `stations`, `evses`, `watts` dan `commands` dengan indeks yang bersesuaian. Preferensi dan peak cap hanya berlaku untuk pengiriman plan ini, belum disimpan sebagai policy otomatis. Semua EVSE terkonfigurasi dihitung, termasuk idle. Alokasi deadline bukan jaminan kWh/SOC saat waktu tersebut.
