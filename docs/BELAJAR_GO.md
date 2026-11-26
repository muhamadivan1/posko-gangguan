# Belajar Go Lewat Proyek Ini

Dokumen ini untuk kamu yang sudah bisa Python atau JavaScript tetapi belum pernah memakai Go. Semua berkas `.go` di proyek ini berisi komentar `CATATAN BELAJAR GO` yang menjelaskan konsep tepat di tempat konsep itu dipakai.

## 1. Persiapan (sekali saja)

1. Pasang Go 1.24 atau lebih baru dari https://go.dev/dl/ (Windows: unduh `.msi`, klik Next sampai selesai).
2. Tutup lalu buka lagi Git Bash, cek: `go version`.
3. Pasang ekstensi **Go** (dari tim Go di Google) di VS Code. Saat diminta memasang alat tambahan (gopls, dlv), pilih **Install All**.
4. Dari folder proyek: `go test ./...` lalu `go run ./cmd/posko`.

Tur resmi singkat dan interaktif: https://go.dev/tour (sekitar 2 sampai 3 jam, sangat disarankan sebelum membaca kode).

## 2. Urutan membaca kode

Baca dari yang paling sederhana (tanpa ketergantungan) ke yang paling kompleks.

| Urutan | Berkas | Konsep utama yang dipelajari |
|---|---|---|
| 1 | `internal/domain/errors.go` | package, `var`, error sebagai nilai, sentinel error |
| 2 | `internal/domain/tiket.go` | tipe bentukan, `const`, method dan receiver, map, slice, struct tag JSON, pointer, `fmt.Errorf` dengan `%w` |
| 3 | `internal/domain/regu.go` | receiver nilai vs receiver pointer |
| 4 | `internal/domain/geo.go` | fungsi sebagai nilai, paket `math`, `time.Duration` |
| 5 | `internal/domain/sla.go` | `switch` tanpa ekspresi, dereference `*p`, waktu sebagai parameter agar mudah diuji |
| 6 | `internal/domain/domain_test.go` | test, table-driven test, `t.Run` |
| 7 | `internal/store/store.go` | **interface**, generics `[T any]`, deep copy |
| 8 | `internal/store/memori.go` | `sync.RWMutex`, `defer`, `make`, `sort.Slice`, embedding, penulisan berkas atomik |
| 9 | `internal/events/broker.go` | **channel**, `select` + `default`, closure, `sync.Once` |
| 10 | `internal/service/service.go` | dependency injection, interface kecil, `sync.Mutex`, **goroutine**, `context`, `time.Ticker` |
| 11 | `internal/service/service_test.go` | jam palsu, `sync.WaitGroup`, test konkurensi |
| 12 | `internal/httpapi/server.go` | `http.ServeMux` dengan `GET /path/{id}` |
| 13 | `internal/httpapi/handlers.go` | handler, `r.PathValue`, query, struct anonim |
| 14 | `internal/httpapi/respon.go` | `encoding/json`, `errors.Is` vs `errors.As` |
| 15 | `internal/httpapi/middleware.go` | middleware, `recover`, perbandingan waktu konstan |
| 16 | `internal/httpapi/sse.go` | Server-Sent Events, `http.ResponseController` |
| 17 | `web/embed.go` | `//go:embed` |
| 18 | `cmd/posko/main.go` | environment variable, `signal.NotifyContext`, graceful shutdown |

## 3. Kamus singkat Python → Go

| Python | Go | Catatan |
|---|---|---|
| `x = 5` | `x := 5` | `:=` membuat variabel baru. `=` hanya untuk mengubah |
| `def f(a: int) -> str:` | `func f(a int) string {` | tipe ditulis setelah nama |
| `return a, b` | `return a, b` | Go juga bisa banyak nilai kembali |
| `raise ValueError(...)` | `return fmt.Errorf("...")` | tidak ada exception. Error dikembalikan |
| `try/except` | `if err != nil { ... }` | diperiksa langsung setelah pemanggilan |
| `list` | slice `[]T` | `append(s, x)` |
| `dict` | `map[K]V` | `v, ok := m[k]` |
| `class` | `struct` + method | tanpa pewarisan |
| abstract class / Protocol | `interface` | dipenuhi otomatis tanpa `implements` |
| `None` | `nil` | hanya untuk pointer, slice, map, channel, interface, fungsi |
| `with open(...)` | `defer f.Close()` | `defer` jalan saat fungsi selesai |
| `threading.Thread` | `go f()` | goroutine jauh lebih ringan dari thread |
| `queue.Queue` | `chan T` | channel |
| `asyncio.wait(..., FIRST_COMPLETED)` | `select { case ... }` | |
| `_private` | huruf kecil di awal nama | huruf besar = public (exported) |
| `pytest` | `go test` | berkas `_test.go`, fungsi `TestXxx` |
| `pip` + `requirements.txt` | `go.mod` | proyek ini tidak punya dependensi |

## 4. Konsep penting yang sering membingungkan

### 4.1 `:=` vs `=`

```go
x := 1   // deklarasi + isi
x = 2    // ubah
x := 3   // ERROR: x sudah ada di lingkup yang sama
```

### 4.2 Nilai vs pointer

```go
func (r Regu) Ganti()  { r.Nama = "B" } // mengubah SALINAN, aslinya tetap
func (r *Regu) Ganti() { r.Nama = "B" } // mengubah ASLINYA
```

Lihat `Regu.BisaDitugaskan` (nilai, hanya membaca) dan `Regu.AturStatusManual` (pointer, mengubah).

### 4.3 Error dibungkus lalu dikenali

```go
// domain:
return fmt.Errorf("%w: dari %s ke %s", ErrTransisiTidakValid, a, b)
// httpapi:
if errors.Is(err, domain.ErrTransisiTidakValid) { /* 409 */ }
```

### 4.4 Interface kecil di sisi pemakai

`service.Penerbit` hanya punya satu method. `*events.Broker` memenuhinya tanpa menyebut nama interface itu. Di test, `penerbitCatat` juga memenuhinya. Inilah cara Go melakukan "mock" tanpa pustaka tambahan.

### 4.5 Goroutine, channel, select

```go
go svc.JalankanPengawasSLA(ctx, 30*time.Second) // jalan di latar belakang

select {
case <-ctx.Done():   // sinyal berhenti
    return
case <-ticker.C:     // detak setiap interval
    svc.PeriksaSLA()
}
```

### 4.6 Race condition

Jalankan test ini dan baca komentarnya:

```bash
go test -race -run TestTugaskanBersamaanTidakDobel -v ./internal/service
```

Lalu coba **hapus sementara** dua baris `s.mu.Lock()` dan `defer s.mu.Unlock()` di `Service.Tugaskan`, dan jalankan 10 kali:

```bash
go test -race -count=10 -run TestTugaskanBersamaanTidakDobel ./internal/service
```

Sebagian percobaan akan gagal dengan pesan `berhasil = 2` (satu regu terpilih untuk dua tiket). Pada uji coba penulis, 6 dari 10 percobaan gagal. Hasilnya acak karena race condition memang bergantung pada urutan jadwal goroutine. Itulah sebabnya bug jenis ini sulit ditemukan tanpa test khusus. Kembalikan lagi barisnya setelah selesai.

## 5. Perintah yang sering dipakai

```bash
go run ./cmd/posko                 # jalankan
go build -o posko.exe ./cmd/posko  # buat binary (Windows)
go test ./...                      # semua test
go test -race ./...                # test + deteksi race
go test -v -run TestJarakKM ./internal/domain
go vet ./...                       # cari kesalahan umum
gofmt -w .                         # rapikan format (VS Code biasanya otomatis)
go doc net/http.ServeMux           # baca dokumentasi dari terminal
```

## 6. Latihan bertahap

Kerjakan satu per satu. Setiap latihan sebaiknya disertai test.

| No | Latihan | Petunjuk |
|---|---|---|
| 1 | Tambah kategori `TRAFO_BERBUNYI` dengan prioritas SEDANG | `tiket.go`: konstanta, `SemuaKategori`, `PrioritasBawaan`. Tambah satu baris di test |
| 2 | Ubah target SLA TINGGI menjadi 45 menit lewat environment variable | baca env di `main.go`, isi `service.Opsi.SLA` |
| 3 | Endpoint `GET /api/v1/regu/{id}` | contoh: handler `ambilTiket` |
| 4 | Saringan `?penyulang=PYL-01` di daftar tiket | tambah field di `service.Filter`, cek di `DaftarTiket` |
| 5 | Endpoint `POST /api/v1/regu/{id}/lokasi` untuk memperbarui posisi GPS regu | validasi dengan `Titik.Validasi()` |
| 6 | Statistik per regu: jumlah tiket selesai hari ini | fungsi baru di `ringkasan.go` |
| 7 | Ganti penyimpanan ke SQLite atau PostgreSQL | buat `store/postgres.go` yang memenuhi interface `Penyimpanan`. Gunakan `database/sql` |
| 8 | Hubungkan dengan Gerbang Telemetri: bila penyulang padam, buat tiket otomatis | endpoint webhook yang memanggil `svc.BuatTiket` |

## 7. Sumber belajar terpercaya

- A Tour of Go: https://go.dev/tour
- Effective Go: https://go.dev/doc/effective_go
- Go by Example: https://gobyexample.com
- Dokumentasi pustaka standar: https://pkg.go.dev/std
- Routing di Go 1.22: https://go.dev/blog/routing-enhancements
- Structured logging dengan slog: https://go.dev/blog/slog
