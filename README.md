# KeuanganKu

Aplikasi web pencatatan keuangan berbasis Golang, REST API, SQLite, HTML, CSS, dan JavaScript.

## Fitur
- Dashboard ringkasan pemasukan, pengeluaran, saldo bersih, dan jumlah transaksi.
- CRUD transaksi (create, read, update, delete).
- CRUD kategori (create, read, delete; endpoint update juga tersedia).
- Pencarian transaksi dan filter jenis/tanggal.
- Grafik arus kas tahunan dan laporan bulanan.
- Database SQLite persisten.
- UI responsif untuk desktop dan mobile.

## Persyaratan
- Go 1.22 atau lebih baru.
- Koneksi internet saat pertama kali menjalankan `go mod tidy` untuk mengunduh driver SQLite dan Chart.js/font di browser.

## Menjalankan
```bash
go mod tidy
go run ./cmd/server
```
Buka http://localhost:8080

Data disimpan pada `./data/keuanganku.db`. Untuk mengganti lokasi database:
```bash
DB_PATH=/path/keuangan.db go run ./cmd/server
```
Windows PowerShell:
```powershell
$env:DB_PATH=".\data\keuanganku.db"
go run ./cmd/server
```

## Struktur
```text
keuanganku/
├── cmd/server/main.go
├── internal/
│   ├── handler/handler.go
│   ├── model/model.go
│   └── repository/repository.go
├── web/
│   ├── index.html
│   ├── style.css
│   └── app.js
├── data/                 # dibuat otomatis saat aplikasi dijalankan
├── go.mod
└── README.md
```

## Endpoint API

| Method | Endpoint | Keterangan |
|---|---|---|
| GET | `/api/summary?from=YYYY-MM-DD&to=YYYY-MM-DD` | Ringkasan periode |
| GET | `/api/transactions` | Daftar transaksi |
| GET | `/api/transactions?q=...&type=income&from=...&to=...` | Cari/filter |
| POST | `/api/transactions` | Tambah transaksi |
| PUT | `/api/transactions/{id}` | Ubah transaksi |
| DELETE | `/api/transactions/{id}` | Hapus transaksi |
| GET | `/api/categories` | Daftar kategori |
| GET | `/api/categories?type=expense` | Filter kategori |
| POST | `/api/categories` | Tambah kategori |
| PUT | `/api/categories/{id}` | Ubah kategori |
| DELETE | `/api/categories/{id}` | Hapus kategori |
| GET | `/api/report/monthly?year=2026` | Laporan bulanan |

### Contoh body transaksi
```json
{
  "title": "Belanja bahan baku",
  "type": "expense",
  "amount": 125000,
  "category_id": 4,
  "date": "2026-12-20",
  "note": "Belanja mingguan"
}
```

## Catatan produksi
Versi ini adalah fondasi MVP yang bisa dijalankan secara lokal. Sebelum dipakai untuk data keuangan sensitif di lingkungan produksi, tambahkan autentikasi dan otorisasi, CSRF protection, HTTPS, backup database terjadwal, audit log, rate limiting, migrasi skema berversi, serta pengujian otomatis. Chart.js dan Google Fonts dimuat dari CDN; untuk deployment offline, simpan aset tersebut secara lokal.


## Deployment production di Railway

Project ini sudah memiliki `Dockerfile`, `railway.toml`, endpoint `/healthz`,
dukungan `PORT`, dan Basic Authentication. Railway menyediakan HTTPS dan domain
publik setelah domain dibuat dari menu Networking.

### Deploy melalui GitHub

1. Buat repository GitHub baru, misalnya `keuanganku`.
2. Upload seluruh isi folder project (termasuk Dockerfile dan railway.toml).
3. Buat akun Railway dan pilih **New Project → Deploy from GitHub Repo**.
4. Pilih repository `keuanganku`. Railway akan mendeteksi Dockerfile di root.
5. Pada service → **Variables**, tambahkan:
   - `APP_ENV=production`
   - `APP_USERNAME` = username login yang kamu pilih
   - `APP_PASSWORD` = password acak yang panjang dan unik
   - `DB_PATH=/data/keuanganku.db`
   - `RAILWAY_RUN_UID=0` (agar proses dapat menulis ke Railway Volume yang dimount sebagai root)
6. Pada service → **Settings → Volumes**, tambahkan volume dengan mount path `/data`.
7. Pada service → **Settings → Networking**, pilih **Generate Domain**.
8. Tunggu deployment selesai. Buka domain HTTPS yang diberikan Railway.
9. Browser akan meminta username dan password Basic Authentication.

### Verifikasi

- Buka `https://DOMAIN-RAILWAY/healthz`; hasilnya harus `ok`.
- Buka halaman utama dan login.
- Buat transaksi uji, restart/redeploy service, lalu pastikan transaksi tetap ada.
- Hapus transaksi uji setelah verifikasi.

### Penting tentang SQLite dan volume

Volume harus dipasang tepat pada `/data`, karena `DB_PATH` menunjuk ke
`/data/keuanganku.db`. Jangan menghapus volume saat redeploy. Gunakan satu
replica/instance karena SQLite pada satu file dan Railway Volume bukan pola
yang tepat untuk beberapa instance aplikasi yang menulis bersamaan.

### Keamanan dan batasan MVP

Basic Authentication merupakan lapisan akses sederhana untuk penggunaan pribadi
atau tim kecil. Gunakan HTTPS dari domain Railway, password kuat, jangan membagikan
kredensial, dan aktifkan MFA pada akun GitHub/Railway. Sebelum penggunaan bisnis
yang lebih luas, tambahkan akun per pengguna, session management, CSRF protection,
audit log, backup terjadwal dan uji pemulihan backup. Jangan simpan data keuangan
penting sebelum backup dan pemulihan pernah diuji.
