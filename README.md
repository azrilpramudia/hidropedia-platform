# Hidropedia

Platform edukasi pertanian modern. MVP berfokus pada artikel publik dan CMS untuk administrator.

## Tech stack

- Frontend: Next.js, TypeScript, Tailwind CSS
- Backend: Go, Gin, PostgreSQL
- Development: Docker Compose, Air, Make

## Menjalankan lingkungan lokal

1. Salin `.env.example` menjadi `.env` dan sesuaikan nilainya bila diperlukan.
2. Jalankan `make dev` (atau `docker compose up --build`).
3. Buka frontend di <http://localhost:3000>.
4. Periksa API di <http://localhost:5000/health/live> dan readiness/database di <http://localhost:5000/health/ready>.

Hentikan layanan dengan `make down`. Data PostgreSQL dan object storage development disimpan pada named volume `postgres_data` dan `garage_data`.

### Menjalankan service secara terpisah

- Frontend: `cd frontend && bun install --frozen-lockfile && bun run dev`
- Backend: `cd backend && air -c .air.toml`
- Database saja: `docker compose up -d db`
- Object storage saja: `make storage`

Backend membutuhkan PostgreSQL dan object storage. Saat backend dijalankan di host, jalankan `docker compose up -d db garage`; gunakan `DATABASE_URL` dengan hostname `localhost` dan `STORAGE_ENDPOINT=http://localhost:3900`. Di Compose, hostname servicenya adalah `db` dan `garage`.

API membaca konfigurasi database, sesi, storage (`STORAGE_ENDPOINT`, `STORAGE_REGION`, `STORAGE_BUCKET`, `STORAGE_ACCESS_KEY`, `STORAGE_SECRET_KEY`), `MEDIA_PUBLIC_BASE_URL`, dan `MAX_UPLOAD_SIZE` dari environment. Compose menjalankan Garage satu node untuk development; production harus memakai layanan S3-compatible dengan HTTPS, kredensial khusus, dan redundansi/backup yang sesuai. Gunakan origin frontend yang eksplisit untuk CORS; konfigurasi production wajib menyediakannya.

Atur `NEXT_PUBLIC_SITE_URL` ke origin publik frontend (contoh: `https://hidropedia.example`) sebelum build production. Nilai ini digunakan untuk metadata, canonical URL, sitemap, dan robots; default `http://localhost:3000` hanya untuk development.

Setelah migrasi dan seed, buat admin pertama dengan `make admin-bootstrap ADMIN_NAME="Nama Admin" ADMIN_EMAIL="admin@example.com"`. Password diminta dua kali tanpa ditampilkan di terminal; proses bootstrap hanya berhasil jika belum ada admin.

## Perintah pengembangan

- `make dev`: build dan jalankan semua service dengan Compose.
- `make down`: hentikan service.
- `make logs`: ikuti log Compose.
- `make migrate-up`: jalankan migrasi yang belum diterapkan.
- `make migrate-down`: rollback satu migrasi terakhir di lingkungan lokal.
- `make migrate-version`: tampilkan versi migrasi database.
- `make seed`: tambahkan role, kategori, dan tag awal untuk pengembangan.
- `make fmt`: format kode Go.
- `make lint`: jalankan ESLint dan `go vet`.

Migrasi SQL berpasangan ada di `backend/migrations/`. Setelah menjalankan migrasi pada database kosong, jalankan `make seed` untuk data awal pengembangan. Jangan menjalankan rollback pada database yang menyimpan data penting.

Dokumen produk dan kontrak ada di [`docs/`](docs/). Lingkup kerja bertahap tercatat di [`docs/ROADMAP.md`](docs/ROADMAP.md).
