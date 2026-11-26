# Posko Gangguan

Aplikasi backend **Golang** untuk mengelola laporan gangguan listrik distribusi dan menugaskan **regu lapangan terdekat**, lengkap dengan pemantauan **SLA waktu tiba dan waktu pulih** secara langsung.

> **Disclaimer.** Proyek portofolio pribadi. Semua data (pelanggan, alamat, posko, regu, penyulang) adalah **fiktif**. Target SLA adalah **asumsi demo**, bukan standar resmi. Proyek ini **tidak berafiliasi** dengan PT PLN (Persero) maupun anak perusahaannya.

![Proses bisnis](docs/bpmn/penanganan-gangguan.png)

## Kenapa proyek ini dibuat

Saat ada gangguan, posko menerima banyak laporan sekaligus. Koordinator harus cepat menjawab tiga pertanyaan: laporan mana yang paling mendesak, regu mana yang paling dekat dan sedang kosong, dan tiket mana yang sudah mendekati batas waktu. Aplikasi ini menjawab ketiganya dalam satu layar.

Proyek ini juga melengkapi dua proyek sebelumnya:

| Proyek | Peran |
|---|---|
| Pantau Distribusi (Python + React) | memantau beban dan padam penyulang |
| Gerbang Telemetri (Go) | membaca perangkat lewat Modbus TCP dan meneruskan data |
| **Posko Gangguan (Go)** | menangani laporan pelanggan dan menugaskan regu |

## Fitur

- **Tiket gangguan** dengan 6 kategori. Prioritas terisi otomatis dari kategori (bisa diubah manual).
- **Mesin status** `BARU → DITUGASKAN → PERJALANAN → PENANGANAN → SELESAI`, ditambah `DIBATALKAN` dan "lepas regu". Lompatan status ditolak dengan HTTP 409.
- **Regu terdekat** dihitung dengan rumus haversine. Perkiraan waktu tempuh memakai asumsi 30 km/jam.
- **Anti dobel penugasan.** Satu regu tidak bisa terpilih untuk dua tiket walau dua koordinator menekan tombol bersamaan (dibuktikan oleh test dengan 100 goroutine).
- **SLA tiba dan pulih** dengan status AMAN, WASPADA (≥ 80%), TERLAMPAUI, TERPENUHI.
- **Pengawas SLA** berupa goroutine latar belakang yang mencatat peringatan sekali per tiket.
- **Pembaruan langsung** ke browser lewat Server-Sent Events (SSE).
- **Riwayat (audit trail)** setiap perubahan status.
- **Ringkasan dasbor:** tiket aktif, SLA bermasalah, rata-rata waktu tiba dan pulih, persentase tepat SLA.
- **Satu berkas binary.** UI (HTML, CSS, JS, Leaflet) tertanam lewat `go:embed`.
- **Tanpa dependensi luar.** Hanya pustaka standar Go 1.24.
- Penyimpanan berkas JSON dengan **penulisan atomik**, kunci API opsional, CORS, graceful shutdown.

## Teknologi

| Bagian | Pilihan |
|---|---|
| Bahasa | Go 1.24 (pustaka standar saja) |
| Router | `net/http.ServeMux` dengan pola metode dan `{id}` (Go 1.22+) |
| Log | `log/slog` |
| Real-time | Server-Sent Events |
| Penyimpanan | memori + berkas JSON atomik (antarmuka siap diganti PostgreSQL) |
| UI | HTML, CSS, JavaScript biasa, Leaflet 1.9.4 |
| Uji | `testing`, `httptest`, race detector |
| CI / hosting | GitHub Actions, Render (runtime Go), Dockerfile |

## Menjalankan cepat

```bash
go run ./cmd/posko
# buka http://localhost:8080
```

Test:

```bash
go test -race ./...
```

Panduan lengkap untuk Windows (Git Bash) ada di [docs/PANDUAN_MENJALANKAN.md](docs/PANDUAN_MENJALANKAN.md).

## Struktur folder

```
cmd/posko/            titik masuk program (main.go)
internal/domain/      aturan bisnis: tiket, regu, status, SLA, jarak
internal/store/       penyimpanan (interface + implementasi berkas JSON)
internal/service/     logika aplikasi: penugasan, status, ringkasan, pengawas SLA
internal/events/      broker publish/subscribe untuk SSE
internal/httpapi/     handler REST, middleware, SSE
internal/seed/        data demo fiktif
web/static/           antarmuka (tertanam di binary)
docs/                 PRD, arsitektur, UML, BPMN, API, model data, rencana uji, panduan
scripts/              pembuat diagram BPMN dan skrip demo curl
```

## Dokumentasi

| Dokumen | Isi |
|---|---|
| [PRD](docs/PRD.md) | masalah, pengguna, kebutuhan fungsional dan non-fungsional |
| [Arsitektur](docs/ARSITEKTUR.md) | lapisan, alur request, konkurensi, keputusan desain |
| [UML](docs/UML.md) | use case, kelas, sequence, state, activity |
| [BPMN](docs/bpmn/) | `.bpmn` (buka di bpmn.io atau Camunda Modeler) dan `.png` |
| [API](docs/API.md) | semua endpoint, contoh request dan respons, kode galat |
| [Model data](docs/MODEL_DATA.md) | struktur Tiket, Regu, Kejadian, SLA |
| [Rencana uji](docs/RENCANA_UJI.md) | daftar kasus uji otomatis dan uji manual |
| [Belajar Go](docs/BELAJAR_GO.md) | urutan membaca kode dan peta konsep Go per berkas |
| [Panduan menjalankan](docs/PANDUAN_MENJALANKAN.md) | instalasi Go, menjalankan, contoh curl |
| [Panduan GitHub](docs/PANDUAN_GITHUB.md) | urutan commit sampai push |
| [Panduan hosting](docs/PANDUAN_HOSTING.md) | deploy ke Render |
| [Catatan wawancara](docs/CATATAN_WAWANCARA.md) | poin teknis untuk dijelaskan saat demo |
| [CHANGELOG](CHANGELOG.md) | riwayat versi |

## Batasan yang disadari

- Jarak memakai garis lurus, bukan rute jalan.
- Penyimpanan berkas JSON cocok untuk demo satu instance. Untuk banyak instance perlu database.
- Belum ada login per pengguna. Kunci API hanya membedakan "boleh mengubah" dan "hanya membaca".
- Belum terhubung dengan sistem pelanggan atau aplikasi pelaporan resmi.

## Lisensi

MIT untuk kode proyek ini. Leaflet disertakan dengan lisensi BSD-2-Clause (lihat `web/static/vendor/leaflet/LICENSE`). Ubin peta © kontributor OpenStreetMap.
