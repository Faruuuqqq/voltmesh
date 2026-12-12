# Pengujian dan batas hasil

Data di bawah berasal dari eksekusi lokal pada 12 Desember 2026. Satu mesin virtual Linux amd64 menyediakan 9 CPU logis yang terlihat oleh proses (Intel Xeon Platinum 8573C) dan RAM sekitar 9,7 GiB. Versi yang dipakai meliputi Go 1.24.6, PostgreSQL 19.0 lokal dengan pengaturan default, ekstensi btree_gist, SQLite WAL synchronous FULL, dan Apache Kafka 3.9.1 mode KRaft untuk uji 100 stasiun. Satu proses CSMS, satu simulator, satu database dan maksimal satu broker. Semua koneksi di host yang sama. Compose menentukan PostgreSQL 17 dan belum dijalankan pada Docker Engine di lingkungan pengembangan ini.

## Hasil pengamatan

| Skenario | Hasil |
| --- | --- |
| 100 stasiun, Kafka aktif, data awal 14 hari dan beberapa siklus pengujian | 100 online. Gangguan pada 30 perangkat pulih. Tagihan sesi yang diperiksa berjumlah satu. |
| 1.000 stasiun, PostgreSQL kosong, HISTORY=false, relay Kafka nonaktif | 35 sampel selama sekitar 77 detik sejak simulator mulai, seluruh sampel mendeteksi 1.000 koneksi. Pengujian alur bisnis menyusul. Total waktu run sekitar 99 detik. |
| Konflik 1.000 request, 24 thread HTTP, satu slot sama pada run 1.000 stasiun | Satu HTTP 202, 999 HTTP 409. Durasi batch 1,34 detik. P95 yang terukur oleh klien 45,4 ms untuk campuran ini. |
| Gangguan 30% pada run 1.000 | Jumlah online turun, kembali menjadi 1.000. Pada transaksi yang ditelusuri ditemukan sampel Updated dengan offline=true, kemudian satu tagihan Rp153 sesuai selisih Wh. |
| Duplikasi, urutan terbalik, profil ditolak | Counter duplikasi naik, sesi uji kembali lengkap. Jumlah alokasi paling besar 100.000 W. Status Rejected teramati untuk charger sasaran. |
| Broker dihentikan dan dinyalakan kembali dalam uji 100 | Jumlah outbox pending teramati naik dari 0 ke 417, lalu turun kembali menjadi 0. Counter proyeksi bertambah. |
| Simulator dihentikan setelah memutus stasiun aktif | Dua transaksi pada CS-BDG-002 mengirim ulang sampel nomor 105 yang dibuat sebelum restart dan diterima setelah restart. |
| Go dan PostgreSQL | Kredensial perangkat, payload salah, isolasi organisasi, event berulang dan konflik, gap, meter turun, billing, deduplikasi consumer serta fairness diuji. |
| Konsol | Build TypeScript/Vite berhasil. Login, semua halaman admin, dialog reservasi serta tampilan desktop dan ponsel diperiksa lewat Chromium. |

[Log uji 100](results/run-100.txt) · [Log uji 1.000](results/run-1000.txt) · [Sampel skala](results/samples-1000.csv)

Pengukuran skala menggunakan 2 EVSE/stasiun, target aktivitas awal 60%, seed 42, meter 5 detik dan heartbeat 30 detik. Sejumlah port dibuat faulted. Cakupan pengamatan satu transaksi setelah event replay tidak membuktikan pemulihan semua transaksi. Run skala mengukur ingestion PostgreSQL tanpa publish Kafka. P95 batch konflik bukan P95 umum API. Uji skala dilakukan sebelum penambahan alur check-in khusus pengemudi dan penggantian beberapa query dengan sqlc. Uji 100 dengan Kafka dilakukan kembali sesudah perubahan tersebut.

Target 30 menit, soak test dua jam, 500 event/detik berkelanjutan, cakupan 80%, batas latensi SSE dan kegagalan lintas node belum diverifikasi. Pada percobaan awal skala besar, penolakan profil dapat terlambat karena antrean SQLite. Setelah perbaikan, simulator menggabungkan penulisan dan menunggu konfirmasi penerapan injeksi sebelum mengembalikan hasil.

## Menjalankan kembali

Gunakan lingkungan demo terpisah. Tes berikut mengubah state perangkat, membuat transaksi serta menjalankan fault injection.

```bash
go test -race ./...
go vet ./...
# Gunakan database pengujian terpisah, berbeda dari database aplikasi.
TEST_DATABASE_URL='postgres://postgres:password@localhost:5432/cgtest?sslmode=disable' go test -count=1 ./internal/csms
docker compose up --build -d
python3 tests/e2e.py
python3 tests/driver.py
```

Tes Python memakai Python 3.10+ tanpa library tambahan. Jalankan setelah API siap. Setel BASE_URL, STATIONS dan DEMO_PASSWORD pada shell jika mengubah default. Untuk uji 1.000 gunakan proyek dan volume terpisah dengan STATIONS=1000, HISTORY=false serta batas file descriptor setidaknya 4096. Tes mengirim 1.000 permintaan total dengan 24 thread. Variabel CONCURRENCY mengubah total request. Setel OFFLINE_SECONDS lebih panjang dari interval meter dan lebih pendek dari 30 detik.

```bash
docker compose --profile monitoring down
STATIONS=1000 HISTORY=false docker compose -p cg1000 up --build -d
STATIONS=1000 python3 tests/e2e.py
python3 benchmarks/sample.py --duration 1800 > sample.csv
k6 run -e VUS=10 -e DURATION=5m benchmarks/api.js
docker compose -p cg1000 down
```

Untuk mengamati kegagalan broker, jalankan `docker compose stop kafka`, lihat /metrics, lalu `docker compose start kafka`. Jangan biarkan pengujian menyala tanpa memantau kapasitas disk. Antrean terus bertambah selama broker dimatikan.
