# Cluster lokal opsional

Gunakan Compose untuk menjalankan seluruh layanan dari nol. Folder ini memuat alternatif deployment aplikasi ke cluster Kubernetes lokal yang sudah memiliki StorageClass, PostgreSQL dan Kafka yang dapat dihubungi dari pod. Tidak ada resource AWS yang dibuat.

1. Bangun image dengan `docker build -t chargegrid:local .`. Jika menggunakan Kind, muat image dengan `kind load docker-image chargegrid:local --name chargegrid`.
2. Gunakan namespace chargegrid pada konteks lokal milikmu. Buat Secret cg-api-secrets dengan DATABASE_URL, JWT_SECRET, DEMO_PASSWORD, KAFKA_BROKERS dan HISTORY. Buat Secret cg-fleet-secrets berisi DEVICE_SECRET, SIM_KEY dan STATIONS. Gunakan konfigurasi database privat yang terpisah. Semua secret aplikasi kecuali alamat harus sekurangnya 16 karakter. Hindari memasukkan rahasia ke git atau Terraform state.
3. Terapkan manifest dengan `kubectl -n chargegrid apply -f infrastructure/kubernetes`. Alternatif melalui Terraform dari folder infrastructure/terraform adalah `terraform init`, `terraform validate` dan `terraform plan -var="kube_context=kind-chargegrid"`. Tinjau perubahan sebelum menerapkannya. Pilih satu pengelola untuk resource yang sama.
4. Tunggu rollout lalu gunakan `kubectl -n chargegrid port-forward service/cg-api 8080:8080`. Simulator dan layanan API memakai ClusterIP. Pertahankan satu replika setiap deployment untuk implementasi ini.

Manifest menggunakan PVC untuk SQLite dan strategi Recreate. Penghapusan PVC dapat menghilangkan event yang belum terkirim. Terraform mengimpor manifest YAML dan mengharuskan konteks lokal eksplisit. Format HCL dan inisialisasi penyedia diperiksa, tetapi validasi semantik penyedia terhalang saat plugin Kubernetes tidak bisa memulai komunikasi. Deployment cluster belum diuji.
