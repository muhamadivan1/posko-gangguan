# Panduan Hosting di Render (gratis)

Posko Gangguan adalah satu binary yang sudah berisi UI, jadi cukup **satu layanan web**. Tidak perlu GitHub Pages terpisah.

## 1. Sebelum mulai

- Repository `posko-gangguan` sudah di-push ke GitHub (lihat [PANDUAN_GITHUB.md](PANDUAN_GITHUB.md)).
- Punya akun Render (https://render.com), boleh daftar memakai akun GitHub.

## 2. Cara A: Blueprint (paling cepat)

Repository ini sudah berisi `render.yaml`.

1. Di dashboard Render, klik **New +** → **Blueprint**.
2. Pilih repository `muhamadivan1/posko-gangguan`. Bila belum muncul, klik **Configure account** dan beri Render akses ke repository itu.
3. Render membaca `render.yaml` dan menampilkan layanan `posko-gangguan`.
4. Render akan meminta nilai `API_KEY` (karena `sync: false`).
   - Kosongkan bila ingin pengunjung bisa mencoba mengubah data.
   - Isi kata acak bila ingin hanya kamu yang bisa mengubah data. Pengunjung tetap bisa melihat.
5. Klik **Apply** dan tunggu build selesai (biasanya beberapa menit).
6. Buka alamat `https://posko-gangguan-xxxx.onrender.com`.

## 3. Cara B: Web Service manual

1. **New +** → **Web Service** → pilih repository.
2. Isi:

| Kolom | Nilai |
|---|---|
| Language / Runtime | Go |
| Branch | main |
| Build Command | `go build -o posko ./cmd/posko` |
| Start Command | `./posko` |
| Instance Type | Free |

3. **Advanced** → Health Check Path: `/healthz`.
4. Environment Variables: `DEMO_MODE=true`, `LOG_FORMAT=json`, dan `API_KEY` bila perlu.
5. **Create Web Service**.

`PORT` tidak perlu diisi. Render mengisinya sendiri dan aplikasi membacanya.

## 4. Hal yang perlu diketahui tentang paket gratis

- Layanan **tidur setelah sekitar 15 menit** tanpa kunjungan. Kunjungan pertama setelah tidur butuh waktu bangun (bisa hingga sekitar satu menit).
- Disk **tidak permanen**. Setelah tidur atau deploy ulang, data kembali ke data demo. Untuk portofolio ini justru baik karena pengunjung selalu melihat data yang rapi.
- Pengawas SLA tetap jalan selama layanan bangun.

**Tips sebelum wawancara:** buka alamat aplikasi 2 sampai 3 menit sebelum demo agar sudah bangun. Klik **Muat ulang data demo** supaya ada tiket yang sedang WASPADA dan akan berubah menjadi TERLAMPAUI beberapa menit kemudian.

## 5. Mengecek setelah deploy

```bash
U=https://posko-gangguan-xxxx.onrender.com
curl -s $U/healthz
curl -s $U/api/v1/info
```

Di dashboard Render, tab **Logs** menampilkan log JSON, termasuk baris `"msg":"http"` untuk setiap request API dan `"SLA terlampaui"`.

## 6. Deploy ulang

Setiap `git push` ke branch `main` memicu deploy otomatis (bawaan Render). Bila ingin manual: **Manual Deploy** → **Deploy latest commit**.

## 7. Alternatif: Docker

`Dockerfile` sudah tersedia (multi-stage, image akhir Alpine, berjalan sebagai user non-root). **Belum di-build di lingkungan pengembangan**, jadi uji dulu di komputer yang memiliki Docker:

```bash
docker build -t posko-gangguan .
docker run --rm -p 8080:8080 -v posko-data:/data posko-gangguan
```

Di Render, pilih Language **Docker** bila ingin memakai cara ini.

## 8. Memasang di website portofolio

Tambahkan kartu proyek di `muhamadivan1.github.io` dengan dua tautan:

- Demo: alamat Render
- Kode: `https://github.com/muhamadivan1/posko-gangguan`

Sertakan kalimat pendek: "Data fiktif, layanan gratis mungkin butuh beberapa detik untuk bangun."
