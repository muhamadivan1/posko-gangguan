# Panduan Menjalankan (Windows + Git Bash)

## 1. Pasang Go

1. Buka https://go.dev/dl/ lalu unduh installer Windows (`go1.24.x.windows-amd64.msi` atau yang lebih baru).
2. Jalankan installer, klik Next sampai selesai.
3. **Tutup semua jendela Git Bash**, lalu buka lagi.
4. Cek:

```bash
go version
# contoh hasil: go version go1.24.7 windows/amd64
```

Bila muncul `go: command not found`, restart komputer agar PATH baru terbaca.

## 2. Ekstrak dan masuk ke folder proyek

```bash
cd ~/Documents
unzip ~/Downloads/posko-gangguan.zip
cd posko-gangguan
```

(Atau ekstrak lewat File Explorer, lalu klik kanan folder → **Open Git Bash here**.)

## 3. Jalankan test dulu

```bash
go test ./...
```

Hasil yang benar: semua paket `ok`.

Catatan Windows: opsi `-race` butuh compiler C (gcc). Bila `go test -race ./...` gagal dengan pesan tentang cgo atau gcc, jalankan tanpa `-race`. GitHub Actions (Linux) tetap menjalankan versi `-race`.

## 4. Jalankan aplikasi

```bash
go run ./cmd/posko
```

Buka **http://localhost:8080**. Hentikan dengan `Ctrl+C`.

Saat pertama jalan, aplikasi membuat `data/posko.json` berisi data demo. Untuk memulai dari awal, hapus folder `data` atau klik **Muat ulang data demo**.

Bila Windows Firewall bertanya soal akses jaringan, pilih **Allow** untuk jaringan privat (atau Cancel, localhost tetap bisa diakses).

## 5. Pengaturan lewat environment variable

Di Git Bash, tulis variabel di depan perintah:

```bash
PORT=9000 go run ./cmd/posko                     # port lain
SLA_INTERVAL=5s go run ./cmd/posko               # pengawas SLA lebih sering (enak untuk demo)
DATA_FILE=memori go run ./cmd/posko              # tidak menyimpan ke disk
API_KEY=rahasia go run ./cmd/posko               # perubahan data wajib kunci
```

Daftar lengkap ada di [ARSITEKTUR.md bagian 9](ARSITEKTUR.md#9-konfigurasi).

## 6. Mencoba API dengan curl

Buka Git Bash **kedua** (aplikasi tetap jalan di Git Bash pertama).

```bash
B=http://localhost:8080/api/v1

# ringkasan
curl -s $B/ringkasan

# buat tiket
curl -s -X POST $B/tiket -H "Content-Type: application/json" \
  -d '{"pelapor":"Uji Curl","alamat":"Jl. Demo Uji","lat":-6.915,"lng":107.62,"kategori":"KABEL_PUTUS"}'

# lihat kandidat regu (ganti ID sesuai hasil di atas)
curl -s "$B/tiket/TKT-20261125-0008/kandidat?maks=3"

# tugaskan regu terdekat
curl -s -X POST $B/tiket/TKT-20261125-0008/tugaskan

# majukan status
curl -s -X POST $B/tiket/TKT-20261125-0008/status -d '{"status":"PERJALANAN"}'

# dengarkan peristiwa langsung (Ctrl+C untuk berhenti)
curl -N $B/peristiwa
```

Skrip demo otomatis: `bash scripts/demo.sh` (butuh aplikasi sedang jalan).

ID tiket memakai tanggal hari ini (WIB), jadi sesuaikan `20261125` dengan tanggal saat kamu mencoba. Lihat ID yang benar dari respons `POST /tiket`.

## 7. Membuat binary

```bash
go build -o posko.exe ./cmd/posko
./posko.exe
```

Berkas `posko.exe` sudah berisi UI. Bisa disalin ke komputer lain tanpa memasang Go.

## 8. Membuat ulang diagram BPMN (opsional)

```bash
pip install pillow
python scripts/buat_bpmn.py
```

## 9. Masalah yang sering terjadi

| Gejala | Penyebab | Solusi |
|---|---|---|
| `listen tcp :8080: bind: Only one usage of each socket address` | port dipakai aplikasi lain (mungkin Pantau atau Gerbang) | `PORT=8081 go run ./cmd/posko` |
| Peta abu-abu tanpa jalan | tidak ada internet (ubin OpenStreetMap) | aplikasi tetap berfungsi, sambungkan internet |
| `berkas data/posko.json rusak` | berkas diedit manual dan salah format | hapus folder `data` |
| Indikator "● menyambung ulang" | server dimatikan | jalankan lagi, browser akan menyambung sendiri |
| `go: cannot find main module` | belum `cd` ke folder proyek | `cd posko-gangguan` |
