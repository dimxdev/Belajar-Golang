[English](README.md) | **Bahasa Indonesia**

# Belajar Golang

Repositori belajar pribadi untuk bahasa pemrograman Go, ditulis selama belajar Go dari nol. Isinya gabungan kode contoh yang dapat dijalankan dan catatan belajar (dalam bahasa Indonesia), dengan alur dari dasar bahasa, server `net/http` biasa, framework web Gin, sampai lapisan basis data dengan GORM.

Repositori ini dimaksudkan sebagai catatan belajar mandiri dan rujukan untuk dibuka kembali, bukan aplikasi yang sudah jadi. File contoh pertama mencatat tanggal mulai belajar, yaitu 2 Agustus 2026.

## Materi yang dibahas

Setiap folder bernomor adalah modul Go tersendiri dengan kode contoh, dan sebagian besar memiliki folder `docs/` berisi catatan untuk setiap topik.

| Folder | Topik | Catatan di `docs/` |
|---|---|---|
| `01-basic` | Dasar-dasar Go | variabel dan tipe data, function, struct, slice, map, if/else, for dan switch, penanganan error, method, pointer (biasa, di struct, di function, di method), goroutine dan channel |
| `02-net` | Server web dengan paket standar `net/http` | apa itu `net/http`, GET, POST, kode status HTTP |
| `03-gin` | REST API dengan framework Gin | apa itu Gin, `gin.Context`, GET, POST, validasi dengan tag `binding`, middleware (logging dan CORS), `database/sql` dengan PostgreSQL atau MySQL, pengenalan GORM |
| `04-gorm` | Koneksi ke PostgreSQL dengan GORM | belum ada, hanya uji koneksi kecil di `main.go` |
| `05-playground` | Rencana proyek Gin dan GORM berlapis | struktur proyek, setup dan koneksi, penjelasan tiap lapisan, dan daftar langkah bertahap |
| `docs/` | Catatan umum | pengenalan Go dalam bentuk cerita (sejarah, tujuan, kelebihan, siapa yang memakai) dan lembar contekan perintah CLI Go |

Beberapa rincian isi kode contoh:

- `01-basic` memiliki `main.go` yang memanggil satu fungsi per topik dari paket `src/` lalu mencetak hasilnya.
- `02-net` melayani `/`, `/profile` (profil JSON), `/user` (membaca body JSON), dan `POST /product` (memvalidasi body dan mengembalikan kode status yang berbeda) pada port 1501.
- `03-gin` melayani `/`, `/profile`, `/user/search`, `/user/me/:id`, `POST /admin/v1/product`, dan `POST /admin/v2/register` (dilindungi pemeriksaan header token sederhana) pada port 8000. Contoh ini juga memakai logger kustom, CORS untuk `http://localhost:3000`, dan Swagger UI yang dibuat dengan `swaggo`.
- `05-playground` hanya berisi dokumentasi. Isinya menjelaskan tata letak target (`cmd/`, `internal/config`, `database`, `model`, `repository`, `service`, `handler`) untuk proyek yang dibangun bertahap.

## Memulai

Prasyarat: [Go](https://go.dev/dl/). Setiap folder memiliki `go.mod` sendiri, jadi jalankan perintah di dalam folder tersebut (lihat `go.mod` masing-masing untuk versi Go yang dipakai saat menulisnya).

```bash
git clone https://github.com/dimxdev/Belajar-Golang.git
cd Belajar-Golang

# Dasar Go: menjalankan semua topik secara berurutan
cd 01-basic && go run .

# Server net/http di http://localhost:1501
cd ../02-net && go run .

# API Gin di http://localhost:8000 (Swagger UI di /swagger/index.html)
cd ../03-gin && go run .
```

`04-gorm` memerlukan basis data PostgreSQL bernama `belajar_gorm` yang sedang berjalan. Atur string koneksi di variabel lingkungan `DATABASE_DSN` sebelum menjalankannya, misalnya `host=localhost user=postgres password=... dbname=belajar_gorm port=5432 sslmode=disable`.

## Konteks

Proyek belajar mandiri pribadi. Catatannya ditulis dengan gaya bahasa Indonesia yang santai, sebagai catatan belajar untuk penulisnya.
