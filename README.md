# Article API

Jawaban Test Backend Sharing Vision 2023: API article dengan Go, Gin, dan MySQL.

Dashboard yang memakai API ini ada di [sharing-vision-frontend](https://github.com/sandirr/sharing-vision-frontend).

## Menjalankan

Butuh Docker dan Go 1.26 ke atas.

```bash
docker compose up -d --wait
go run .
```

API berjalan di http://127.0.0.1:8000. Saat pertama dijalankan, database `article` dan tabel `posts` dibuat otomatis dan masih kosong.

Pengaturan lewat environment variable:

| Variabel | Bawaan |
|---|---|
| `DB_HOST`, `DB_PORT`, `DB_USER`, `DB_PASSWORD`, `DB_NAME` | MySQL dari `docker-compose.yml` |
| `ADDR` | `127.0.0.1:8000` |

Kalau memakai MySQL sendiri, user-nya perlu izin membuat database.

## Test

```bash
go test ./...
```

Butuh MySQL yang sedang berjalan. Test memakai database terpisah (`test_article`) yang dihapus setelah selesai.

## Database

Ada dua cara, hasil tabelnya sama:

- **Migrate:** otomatis saat aplikasi dijalankan, memakai [golang-migrate](https://github.com/golang-migrate/migrate). File SQL-nya ada di `migrations/`.
- **Manual:** jalankan `schema.sql` sebelum menjalankan aplikasi:

```bash
docker compose exec -T mysql mysql -uroot -particle < schema.sql
```

## API

| Method | URL | Keterangan | Sukses |
|---|---|---|---|
| POST | `/article/` | Membuat article | 201 `{}` |
| GET | `/article/<limit>/<offset>` | Daftar article, terbaru lebih dulu | 200 |
| GET | `/article/<id>` | Satu article | 200 |
| PUT, PATCH, POST | `/article/<id>` | Mengubah article | 200 `{}` |
| DELETE | `/article/<id>` | Menghapus article | 204 |

Daftar article bisa disaring dengan `?status=publish`, `draft`, atau `thrash`. Jumlah seluruh article yang cocok ada di header `X-Total-Count`.

Data yang tidak valid dijawab 400 beserta alasan per kolom. Article yang tidak ada dijawab 404.

Untuk mencobanya di Postman, impor `postman_collection.json`. Isi variabel `id` dengan id article yang ada; id bisa dilihat dari request nomor 2.

## Keputusan yang saya ambil

- **Filter `status` dan header `X-Total-Count` adalah tambahan.** Frontend memerlukannya untuk tab dan pagination. Isi response tetap seperti di soal.
- **`id` ikut di response GET.** Contoh di soal tidak mencantumkannya, tetapi tanpa itu pemakai API tidak tahu article mana yang harus diubah atau dihapus.
- **Query ditulis dengan `database/sql`, tanpa ORM.** Hanya ada satu tabel, dan SQL-nya bisa langsung dibaca di `article.go`.
- **PATCH memerlukan semua kolom**, sama seperti PUT, karena soal meminta keempatnya wajib diisi saat mengubah article.
- **POST ke `/article/<id>` berarti mengubah**, bukan menghapus. Soal membolehkan POST untuk keduanya, jadi menghapus hanya lewat DELETE.
- **Draft juga divalidasi penuh**, karena soal tidak membedakan aturannya per status.
- **Belum ada login**, karena tidak diminta. Jangan dibuka ke publik apa adanya.
