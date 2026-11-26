# Arsitektur Posko Gangguan

## 1. Gambaran besar

```mermaid
flowchart LR
    subgraph Browser
        UI[UI web<br/>HTML + JS + Leaflet]
    end
    subgraph Binary["Binary Go (satu proses)"]
        MW[Middleware<br/>recover, log, CORS, kunci API]
        H[httpapi<br/>handler REST + SSE]
        S[service<br/>logika aplikasi + mutex]
        D[domain<br/>aturan bisnis murni]
        ST[store<br/>interface Penyimpanan]
        B[events<br/>broker pub/sub]
        W[Goroutine<br/>pengawas SLA]
        E[web<br/>berkas statis go:embed]
    end
    F[(data/posko.json)]

    UI -- "REST JSON" --> MW --> H
    UI -- "EventSource /peristiwa" --> MW
    H --> S
    S --> D
    S --> ST --> F
    S -- Terbitkan --> B -- channel --> H
    W -- "PeriksaSLA() tiap 30 detik" --> S
    MW --> E
```

## 2. Lapisan dan aturan ketergantungan

```
cmd/posko  ──>  httpapi  ──>  service  ──>  domain
                   │            │  └────>  store  ──> domain
                   │            └───────>  events
                   └──────────────────────> events
```

Aturan yang dijaga:

- **domain tidak mengimpor apa pun** dari proyek ini. Isinya hanya struct, konstanta, dan fungsi murni. Karena itu paling mudah diuji.
- **service hanya mengenal interface** `store.Penyimpanan` dan `service.Penerbit`. Implementasinya disuntikkan dari `main.go` (dependency injection manual, tanpa framework).
- **httpapi tidak mengandung aturan bisnis.** Tugasnya membaca JSON, memanggil service, dan memetakan galat ke kode HTTP.
- Folder `internal/` membuat paket-paket ini tidak bisa diimpor dari luar modul.

## 3. Alur satu request: menugaskan regu

```mermaid
sequenceDiagram
    participant UI
    participant H as httpapi.tugaskan
    participant S as service.Tugaskan
    participant DB as store.Memori
    participant B as events.Broker

    UI->>H: POST /api/v1/tiket/{id}/tugaskan
    H->>S: Tugaskan(id, "")
    S->>S: mu.Lock()
    S->>DB: AmbilTiket(id)
    S->>DB: DaftarRegu()
    S->>S: hitung jarak, pilih regu SIAGA terdekat
    S->>S: tiket.UbahStatus(DITUGASKAN)
    S->>DB: Simpan(tiket + regu)  [satu kali tulis berkas]
    S->>B: Terbitkan(tiket.diperbarui), Terbitkan(regu.diperbarui)
    S->>S: mu.Unlock()
    S-->>H: TiketTampil
    H-->>UI: 200 JSON
    B-->>UI: event SSE ke semua browser
```

## 4. Konkurensi

| Tempat | Mekanisme | Alasan |
|---|---|---|
| `store.Memori` | `sync.RWMutex` | map Go tidak aman diakses bersamaan. Banyak pembaca, satu penulis |
| `service.Service` | `sync.Mutex` untuk operasi tulis | mencegah *check-then-act race*: dua request melihat regu yang sama SIAGA lalu sama-sama menugaskannya |
| `events.Broker` | `sync.Mutex` + channel ber-buffer + `select default` | pelanggan lambat tidak memblokir penerbit |
| Pengawas SLA | goroutine + `time.Ticker` + `context` | berhenti rapi saat aplikasi dimatikan |
| Server HTTP | `BaseContext` dari `signal.NotifyContext` | koneksi SSE ikut berhenti saat Ctrl+C |

Kenapa kunci global di service, bukan per regu? Untuk beban posko (puluhan operasi per menit), satu kunci jauh lebih sederhana dan cukup cepat. Operasi di dalam kunci hanya membaca map dan menulis satu berkas kecil.

Data yang keluar dari store selalu **salinan dalam** (deep copy), sehingga slice `Riwayat` tidak pernah dibagi antar-goroutine.

## 5. Penyimpanan

- Data aktif disimpan di map dalam memori.
- Setiap perubahan ditulis ulang ke `data/posko.json` secara **atomik**: tulis ke berkas sementara, `fsync`, lalu `rename`.
- Bila penulisan berkas gagal, perubahan di memori dibatalkan (rollback) agar memori dan disk sama.
- `DATA_FILE=memori` mematikan penulisan ke disk.

Mengganti ke PostgreSQL cukup dengan membuat tipe baru yang memiliki 7 method interface `Penyimpanan`. Service, handler, dan test service tidak perlu diubah.

## 6. Real-time dengan SSE

SSE dipilih daripada WebSocket karena arah data hanya server ke browser. Browser menyambung ulang otomatis bila koneksi putus. Saat menerima peristiwa, UI memuat ulang data (dengan debounce 150 ms), jadi pesan yang terbuang tidak membuat tampilan salah.

Server mengirim komentar `: ping` tiap 25 detik agar proxy tidak memutus koneksi yang dianggap menganggur, dan menghapus `WriteTimeout` khusus untuk koneksi SSE lewat `http.ResponseController`.

## 7. Keamanan

| Ancaman | Penanganan |
|---|---|
| Request raksasa | `http.MaxBytesReader` 64 KB |
| Slowloris | `ReadHeaderTimeout`, `ReadTimeout`, `WriteTimeout`, `IdleTimeout` |
| Perubahan data oleh orang lain di demo publik | `API_KEY` opsional untuk semua metode selain GET |
| Timing attack pada kunci | `subtle.ConstantTimeCompare` |
| XSS dari isian pelapor | fungsi `esc()` di UI untuk semua teks |
| Kebocoran detail galat | galat tak terduga hanya ditulis di log, klien menerima pesan umum |
| Panic di handler | middleware `pulihkanPanic` |

## 8. Keputusan desain (ringkas)

| Keputusan | Alternatif | Alasan memilih |
|---|---|---|
| Pustaka standar saja | Gin, Echo, GORM | `ServeMux` Go 1.22 sudah mendukung metode dan parameter path. Lebih mudah dipelajari dan nol dependensi |
| Berkas JSON | SQLite, PostgreSQL | demo satu instance, tanpa CGO, mudah dibaca. Antarmuka siap diganti |
| Mesin status di map `transisiSah` | `if` tersebar | aturan terkumpul di satu tempat, mudah diuji dan digambar |
| Waktu disuntikkan (`Opsi.Jam`) | `time.Now()` langsung | test SLA deterministik tanpa menunggu |
| SSE | WebSocket, polling | satu arah, sederhana, sambung ulang otomatis |
| UI tanpa framework | React | fokus proyek ini backend Go. Proyek Pantau Distribusi sudah menunjukkan React |

## 9. Konfigurasi

| Variabel | Bawaan | Fungsi |
|---|---|---|
| `PORT` | `8080` | port HTTP (Render mengisinya otomatis) |
| `DATA_FILE` | `data/posko.json` | lokasi berkas data. `memori` = tidak disimpan |
| `API_KEY` | kosong | bila diisi, perubahan data wajib header `X-API-Key` |
| `CORS_ORIGIN` | kosong | origin yang diizinkan memanggil API dari domain lain |
| `DEMO_MODE` | `true` | aktifkan endpoint reset demo |
| `SLA_INTERVAL` | `30s` | jeda pengawas SLA |
| `LOG_FORMAT` | teks | `json` untuk log JSON |
