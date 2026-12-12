# Arsitektur ChargeGrid

Pada mode default, dua proses Go dijalankan secara terpisah. Untuk mode V2 eksperimental dengan gateway dan worker terpisah, lihat [Distributed gateway](distributed.md). Proses API memuat gateway WebSocket, handler HTTP, logika bisnis, scheduler, penerbit outbox, dan konsumen Kafka. Proses simulator mempunyai database SQLite sendiri. Konsol React dikompilasi ke aset statis dan dilayani dari origin API.

```mermaid
flowchart TD
  UI[Console] <-->|REST dan SSE| API[API dan gateway]
  SIM[Simulator] <-->|OCPP JSON| API
  SIM <-->|WAL| SQ[(SQLite)]
  API -->|commit| PG[(PostgreSQL)]
  PG -->|outbox| REL[Relay]
  REL --> K[Kafka]
  K --> C[Consumer]
  C -->|processed_events dan topic_counts| PG
  PR[Prometheus] -->|metrics| API
  GF[Grafana] --> PR
```

## Alur satu transaksi

1. Simulator mengirim Basic Auth dengan username ID stasiun dan password unik hasil HMAC untuk armada demo. Provisioning manual mengembalikan password acak satu kali. Server menyimpan digest. Setiap koneksi baru mendapat nomor generasi untuk mencegah sesi WebSocket lama menimpa status baru.
2. Gateway mensyaratkan subprotokol `ocpp2.0.1`, frame teks maksimal 64 KiB dan BootNotification yang valid sebelum menerima event lain. Batas baca saat koneksi diam adalah 70 detik. Simulator mengirim Heartbeat setiap 30 detik dan TransactionEvent berkala setiap 5 detik secara default.
3. Simulator menulis state dan pesan belum diakui secara atomik per perangkat ke SQLite. Penulis mengelompokkan sampai 256 perubahan atau menunggu hingga 2 ms. Goroutine menunggu commit sebelum mengirim. Satu CALL perangkat sedang menunggu respons pada tiap koneksi. CALL yang belum diakui dikirim ulang memakai ID yang sama. Saat koneksi hilang, sesi aktif terus menghasilkan data dengan penanda offline. Proses yang dimatikan tidak menghasilkan energi selama tidak berjalan.
4. Server memvalidasi skema, menulis inbox, memperbarui proyeksi transaksi, dan mencatat outbox dalam satu transaksi PostgreSQL. CALLRESULT dikirim setelah commit. Duplikasi transport diperiksa pada pasangan stasiun dan ID pesan. Duplikasi bisnis diperiksa pada stasiun, ID transaksi dan seqNo. Perbedaan payload dengan kunci sama membuka insiden EVENT_CONFLICT.
5. Jalur normal memperbarui meter terakhir. Jika urutan terputus, engine membaca ulang berdasarkan seqNo. Sesi berstatus Incomplete selama ada gap, meter hilang atau menurun. Nilai akhir valid menghasilkan paling banyak satu tagihan melalui primary key gabungan. Insiden tetap terbuka sebagai catatan untuk teknisi.
6. Biaya dihitung dalam integer rupiah dengan pembulatan setengah ke atas, `(selisih_Wh × tarif + 500) / 1000` menggunakan pembagian bulat. Tarif disalin dari lokasi pada penerimaan pertama untuk transaksi tersebut. Energi yang direkonsiliasi dibukukan ke bucket jam pemrosesan sampel pemulih berdasarkan timestamp sampel.
7. Relay membaca maksimal 500 baris per batch dan menandai published sesudah broker mengakui batch. Pengulangan publish mungkin terjadi. Konsumen menerapkan deduplikasi eventId dan pembaruan topic_counts dalam satu statement sebelum commit offset. Proyeksi ini dipakai pada chargegrid_projected_events_total. Tagihan dan reservasi tetap dijalankan secara sinkron di PostgreSQL. Dashboard menerima sinyal SSE dua detik sekali untuk memuat ulang kueri aktif sesuai hak akses.

## Reservasi dan kapasitas

Reservasi mengambil lock baris EVSE dan menggunakan interval setengah terbuka [mulai, selesai). Exclusion constraint GiST pada stasiun, EVSE dan interval tetap berlaku bila banyak request mencapai backend bersamaan. Idempotency-Key unik per pemilik. Untuk setiap permintaan baru gunakan kunci baru. Scheduled menjadi Pending saat waktunya tiba. Hanya respons Accepted atas ReserveNow yang menghasilkan Confirmed. Ketika pengemudi menggunakan reservasi, TransactionEvent Started mengikat pemiliknya dan status menjadi Used.

Remote command dikembalikan sebagai HTTP 202. Status Sent, Accepted, Rejected dan Timeout dicatat terpisah dari sesi. Batas waktu perintah adalah 12 detik. Jika pembatalan tidak diakui, reservasi kembali menjadi Confirmed agar slot tidak dijual dua kali. Jika ReserveNow timeout, status menjadi Timeout dan insiden dibuka. Operator perlu memeriksa perangkat yang mungkin telah menerapkan instruksi tanpa berhasil mengirim respons.

Max-min fairness mengurutkan permintaan dari yang terkecil, memberikan yang lebih kecil dari batas individu dan bagian kapasitas tersisa, lalu membagikan sisa ke EVSE berikutnya. Pembulatan satu watt menghasilkan selisih paling banyak satu watt pada permintaan yang tidak jenuh. Semua EVSE terdaftar termasuk yang idle mendapat profil konservatif TxDefaultProfile. Contoh lima EVSE 22 kW dan batas 100 kW menghasilkan 20 kW per EVSE. Profil yang ditolak tetap mempertahankan batas lama. Mengubah profil tidak menjamin kepatuhan daya fisik.

## Subset OCPP

| Dari stasiun | Dari CSMS |
| --- | --- |
| BootNotification, Heartbeat, StatusNotification, Authorize, TransactionEvent, MeterValues, NotifyEvent | RequestStartTransaction, RequestStopTransaction, ReserveNow, CancelReservation, SetChargingProfile, ClearChargingProfile, GetCompositeSchedule, Reset |

Server menerima tujuh jenis CALL tersebut. Simulator normal mengirim BootNotification, Heartbeat, StatusNotification dan TransactionEvent. Meter periodik sesi dibawa dalam TransactionEvent. Simulator mendukung delapan perintah dari server untuk skenario proyek. Authorize mengenali token demo dan NotifyEvent membuka insiden umum. Reset mensimulasikan restart koneksi. Telemetri transaksi memerlukan EVSE, waktu, register energi dan nomor urut mulai nol. MeterValues terpisah memperbarui snapshot daya. Implementasi tidak mencakup semua kombinasi opsional OCPP.

Skema JSON disertakan dari distribusi Python [ocpp 2.1.0](https://pypi.org/project/ocpp/2.1.0/), direktori v201. Versi paket berbeda dari versi protokol. File lisensi MIT disimpan bersama skema di internal/ocpp/schemas/LICENSE. Acuan protokol tersedia di [Open Charge Alliance](https://openchargealliance.org/protocols/open-charge-point-protocol/) dan [OCPP JSON schemas](https://ocpp-spec.org/schemas/v2.0.1/).

## Batas deployment

Mode default tetap satu proses API/gateway. Overlay V2 menambahkan ownership lintas gateway berbasis PostgreSQL, lease dan generation; pengujian failover penuh belum dijalankan. Redis, TimescaleDB, gRPC lintas layanan, tracing terdistribusi, mTLS, high availability penuh, rotasi kredensial, pemangkasan event dan AWS masih pekerjaan berikutnya. Demo memakai HTTP dan WS pada laptop atau jaringan simulasi tertutup. Gunakan TLS dan pengelolaan rahasia yang sesuai sebelum ekspansi. JWT berlaku satu jam dan keluar dari konsol menghapus cookie lokal.
