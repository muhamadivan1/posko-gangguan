# Diagram UML

Semua diagram ditulis dengan Mermaid sehingga tampil langsung di GitHub. Untuk laporan, buka https://mermaid.live, tempel kodenya, lalu ekspor PNG/SVG.

## 1. Use case

Mermaid belum punya diagram use case resmi, jadi digambar dengan flowchart. Versi PNG semua diagram ada di folder [uml/](uml/).

```mermaid
flowchart LR
    OP([Operator posko])
    RG([Regu lapangan])
    SP([Supervisor])
    SYS([Pengawas SLA<br/>sistem])

    subgraph Posko Gangguan
        UC1(Mencatat laporan gangguan)
        UC2(Melihat antrean tiket)
        UC3(Melihat regu siaga terdekat)
        UC4(Menugaskan regu)
        UC5(Melepas regu dari tiket)
        UC6(Membatalkan tiket)
        UC7(Memperbarui status penanganan)
        UC8(Mengatur status regu)
        UC9(Melihat ringkasan kinerja)
        UC10(Mengevaluasi SLA berkala)
        UC11(Menerima pembaruan langsung)
    end

    OP --- UC1 & UC2 & UC3 & UC4 & UC5 & UC6 & UC8 & UC11
    RG --- UC7
    SP --- UC9 & UC2
    SYS --- UC10
    UC4 -. include .-> UC3
    UC10 -. extend: terlambat .-> UC11
```

Catatan: di v1, pembaruan status oleh regu dilakukan operator atas laporan radio/telepon regu.

## 2. Diagram kelas

```mermaid
classDiagram
    direction LR

    class Tiket {
        +string ID
        +string Pelapor
        +string IDPelanggan
        +string Alamat
        +Titik Lokasi
        +string Penyulang
        +Kategori Kategori
        +Prioritas Prioritas
        +StatusTiket Status
        +string ReguID
        +float64 JarakKM
        +time DibuatPada
        +time? DitugaskanPada
        +time? TibaPada
        +time? SelesaiPada
        +[]Kejadian Riwayat
        +UbahStatus(ke, waktu, catatan) error
        +Catat(waktu, dari, ke, catatan)
    }
    class Kejadian {
        +time Waktu
        +StatusTiket Dari
        +StatusTiket Ke
        +string Catatan
    }
    class Regu {
        +string ID
        +string Nama
        +string Posko
        +[]string Anggota
        +Titik Lokasi
        +StatusRegu Status
        +string TiketID
        +BisaDitugaskan() bool
        +AturStatusManual(s) error
    }
    class Titik {
        +float64 Lat
        +float64 Lng
        +Validasi() error
    }
    class StatusTiket {
        <<enumeration>>
        BARU
        DITUGASKAN
        PERJALANAN
        PENANGANAN
        SELESAI
        DIBATALKAN
        +BolehKe(tujuan) bool
        +Aktif() bool
    }
    class KebijakanSLA {
        <<map Prioritas ke TargetSLA>>
        +Evaluasi(tiket, sekarang) EvaluasiSLA
    }
    class Penyimpanan {
        <<interface>>
        +AmbilTiket(id)
        +DaftarTiket()
        +AmbilRegu(id)
        +DaftarRegu()
        +Simpan(Perubahan)
        +NomorBerikutnya(kunci)
        +Reset(tiket, regu, nomor)
    }
    class Memori {
        -RWMutex mu
        -map tiket
        -map regu
        -string path
        -tulisBerkas() error
    }
    class Penerbit {
        <<interface>>
        +Terbitkan(jenis, data)
    }
    class Broker {
        -map pelanggan
        +Langganan() chan, berhenti
        +Terbitkan(jenis, data)
    }
    class Service {
        -Mutex mu
        +BuatTiket(in) TiketTampil
        +DaftarTiket(filter)
        +KandidatRegu(id, maks)
        +Tugaskan(tiketID, reguID)
        +UbahStatus(id, ke, catatan)
        +AturStatusRegu(id, status)
        +Ringkasan()
        +PeriksaSLA() int
        +JalankanPengawasSLA(ctx, interval)
    }
    class Server {
        +Handler() http.Handler
    }

    Tiket "1" *-- "many" Kejadian
    Tiket --> Titik
    Regu --> Titik
    Tiket "0..1" -- "0..1" Regu : sedang menangani
    Memori ..|> Penyimpanan
    Broker ..|> Penerbit
    Service --> Penyimpanan
    Service --> Penerbit
    Service --> KebijakanSLA
    Server --> Service
    Server --> Broker
```

Tanda `?` pada tipe berarti field boleh kosong (pointer `*time.Time` bernilai nil).

## 3. State diagram tiket

```mermaid
stateDiagram-v2
    [*] --> BARU: laporan dibuat
    BARU --> DITUGASKAN: tugaskan regu
    BARU --> DIBATALKAN: laporan ganda / salah lapor
    DITUGASKAN --> PERJALANAN: regu berangkat
    DITUGASKAN --> BARU: lepas regu
    DITUGASKAN --> DIBATALKAN
    PERJALANAN --> PENANGANAN: regu tiba (TibaPada diisi)
    PERJALANAN --> BARU: lepas regu (kendaraan mogok, dsb.)
    PERJALANAN --> DIBATALKAN
    PENANGANAN --> SELESAI: gangguan beres (SelesaiPada diisi)
    SELESAI --> [*]
    DIBATALKAN --> [*]
```

Sumber kebenaran: map `transisiSah` di `internal/domain/tiket.go`.

## 4. State diagram regu

```mermaid
stateDiagram-v2
    [*] --> SIAGA
    SIAGA --> BERTUGAS: ditugaskan ke tiket
    BERTUGAS --> SIAGA: tiket selesai / batal / dilepas
    SIAGA --> ISTIRAHAT: diatur manual
    ISTIRAHAT --> SIAGA: diatur manual
```

`BERTUGAS` tidak bisa diatur manual. Regu yang memegang tiket tidak bisa diistirahatkan.

## 5. Sequence: membuat tiket

```mermaid
sequenceDiagram
    actor OP as Operator
    participant UI
    participant H as httpapi
    participant S as Service
    participant D as domain
    participant DB as Penyimpanan
    participant B as Broker

    OP->>UI: isi form, klik Simpan
    UI->>H: POST /api/v1/tiket
    H->>H: bacaJSON (batas 64 KB, tolak field asing)
    H->>S: BuatTiket(in)
    S->>D: in.Validasi()
    alt input salah
        D-->>S: ErrValidasi
        S-->>H: error
        H-->>UI: 422 {"error":{"kode":"VALIDASI"}}
    else input benar
        S->>DB: NomorBerikutnya("TKT-20261125")
        S->>DB: Simpan(tiket)
        S->>B: Terbitkan("tiket.dibuat")
        S-->>H: TiketTampil
        H-->>UI: 201 Created + Location
    end
```

## 6. Sequence: pengawas SLA

```mermaid
sequenceDiagram
    participant M as main
    participant W as goroutine pengawas
    participant S as Service
    participant B as Broker
    participant UI as Semua browser

    M->>W: go JalankanPengawasSLA(ctx, 30s)
    loop setiap tick
        W->>S: PeriksaSLA()
        S->>S: Evaluasi SLA semua tiket aktif
        opt baru melewati target dan belum dicatat
            S->>S: tandai, tambah riwayat PERINGATAN
            S->>B: Terbitkan("sla.terlampaui")
            B-->>UI: event SSE, UI menampilkan notifikasi
        end
    end
    M->>W: ctx dibatalkan (Ctrl+C / SIGTERM)
    W-->>M: return
```

## 7. Activity: memilih regu terdekat

```mermaid
flowchart TD
    A([Mulai: Tugaskan tiketID, reguID]) --> L[Kunci mutex]
    L --> B{Tiket ada?}
    B -- tidak --> X1[[404 TIDAK_DITEMUKAN]]
    B -- ya --> C{Status tiket BARU?}
    C -- tidak --> X2[[409 TRANSISI_TIDAK_VALID]]
    C -- ya --> D{reguID diisi?}
    D -- ya --> E{Regu SIAGA dan<br/>tidak memegang tiket?}
    E -- tidak --> X3[[409 REGU_TIDAK_TERSEDIA]]
    E -- ya --> H
    D -- tidak --> F[Hitung jarak haversine<br/>semua regu SIAGA]
    F --> G{Ada kandidat?}
    G -- tidak --> X3
    G -- ya --> G2[Ambil jarak terkecil]
    G2 --> H[Tiket: DITUGASKAN, isi ReguID dan jarak<br/>Regu: BERTUGAS, isi TiketID]
    H --> I[Simpan tiket + regu bersamaan]
    I --> J[Terbitkan peristiwa]
    J --> K([Lepas mutex, kembalikan tiket])
```
