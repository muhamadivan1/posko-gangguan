# Model Data

Sumber kebenaran: `internal/domain/*.go`. Tabel di bawah memakai nama field JSON.

## 1. Diagram relasi

```mermaid
erDiagram
    TIKET ||--o{ KEJADIAN : "riwayat"
    REGU |o--o| TIKET : "sedang menangani"
    TIKET {
        string id PK "TKT-YYYYMMDD-NNNN"
        string pelapor
        string id_pelanggan "opsional"
        string alamat
        float lat
        float lng
        string penyulang "opsional, contoh PYL-01"
        string kategori
        string prioritas
        string keterangan "maks 500"
        string status
        string regu_id FK "kosong bila belum ada regu"
        float jarak_km
        datetime dibuat_pada
        datetime ditugaskan_pada "null"
        datetime tiba_pada "null"
        datetime selesai_pada "null"
    }
    KEJADIAN {
        datetime waktu
        string dari "kosong untuk catatan biasa"
        string ke
        string catatan
    }
    REGU {
        string id PK "RG-01"
        string nama
        string posko
        string anggota "array nama"
        float lat
        float lng
        string status
        string tiket_id FK "kosong bila tidak bertugas"
    }
```

## 2. Tiket

| Field JSON | Tipe Go | Wajib saat dibuat | Keterangan |
|---|---|---|---|
| `id` | string | dibuat sistem | `TKT-` + tanggal WIB + nomor urut 4 digit |
| `pelapor` | string | ya | dipangkas spasinya |
| `id_pelanggan` | string | tidak | |
| `alamat` | string | ya | |
| `lokasi.lat`, `lokasi.lng` | float64 | ya | rentang sah, tidak boleh (0,0) |
| `penyulang` | string | tidak | diubah ke huruf besar |
| `kategori` | Kategori | ya | lihat enum |
| `prioritas` | Prioritas | tidak | kosong = otomatis dari kategori |
| `keterangan` | string | tidak | maksimal 500 karakter |
| `status` | StatusTiket | dibuat sistem | awal `BARU` |
| `regu_id` | string | - | diisi saat ditugaskan |
| `jarak_km` | float64 | - | jarak regu ke lokasi saat ditugaskan, 2 desimal |
| `dibuat_pada` | time.Time | dibuat sistem | UTC |
| `ditugaskan_pada` | *time.Time | - | null sampai ditugaskan, kembali null bila regu dilepas |
| `tiba_pada` | *time.Time | - | diisi saat status `PENANGANAN` |
| `selesai_pada` | *time.Time | - | diisi saat status `SELESAI` |
| `riwayat` | []Kejadian | - | bertambah setiap perubahan |

Field internal (tidak tampil di API, tetapi disimpan di berkas): `peringatan_tiba`, `peringatan_pulih` (bool) agar peringatan SLA tidak tercatat dua kali.

Field tambahan di respons API (`TiketTampil`, dihitung saat diminta, tidak disimpan):

| Field | Keterangan |
|---|---|
| `sla.tiba`, `sla.pulih` | `status`, `target_menit`, `berjalan_menit`, `persen`, `batas_waktu` |
| `nama_regu` | nama regu yang menangani |
| `tujuan_berikutnya` | daftar status yang boleh dituju |

## 3. Regu

| Field JSON | Tipe Go | Keterangan |
|---|---|---|
| `id` | string | `RG-01` dst. |
| `nama` | string | |
| `posko` | string | |
| `anggota` | []string | |
| `lokasi` | Titik | posisi terakhir yang diketahui |
| `status` | StatusRegu | `SIAGA`, `BERTUGAS`, `ISTIRAHAT` |
| `tiket_id` | string | tiket yang sedang ditangani |

**Invarian (selalu benar):** regu berstatus `BERTUGAS` ⇔ `tiket_id` terisi ⇔ tiket itu aktif dan `regu_id`-nya menunjuk balik ke regu ini. Diuji di `TestIsiDataDemoKonsisten` dan test alur service.

## 4. Enum

| Tipe | Nilai |
|---|---|
| Kategori | `PADAM_SATU_RUMAH`, `PADAM_SATU_AREA`, `KABEL_PUTUS`, `TIANG_MIRING`, `TEGANGAN_TIDAK_NORMAL`, `LAINNYA` |
| Prioritas | `TINGGI`, `SEDANG`, `RENDAH` |
| StatusTiket | `BARU`, `DITUGASKAN`, `PERJALANAN`, `PENANGANAN`, `SELESAI`, `DIBATALKAN` |
| StatusRegu | `SIAGA`, `BERTUGAS`, `ISTIRAHAT` |
| StatusSLA | `AMAN`, `WASPADA`, `TERLAMPAUI`, `TERPENUHI`, `TIDAK_BERLAKU` |

## 5. Rumus SLA

```
berjalan  = (waktu tahap tercapai ATAU sekarang) − dibuat_pada
persen    = berjalan / target × 100

TERPENUHI     : tahap sudah tercapai dan berjalan ≤ target
TERLAMPAUI    : berjalan > target
WASPADA       : belum tercapai dan berjalan ≥ 80% target
AMAN          : belum tercapai dan berjalan < 80% target
TIDAK_BERLAKU : tiket dibatalkan sebelum tahap tercapai
```

## 6. Rumus jarak (haversine)

```
h = sin²(Δlat/2) + cos(lat1) · cos(lat2) · sin²(Δlng/2)
d = 2 · R · asin(√h),   R = 6371 km
waktu tempuh = d / 30 km/jam (dibulatkan ke menit)
```

## 7. Bentuk berkas `data/posko.json`

```json
{
  "versi": 1,
  "tiket": [ { "id": "TKT-20261125-0001", "...": "...", "peringatan_tiba": false, "peringatan_pulih": false } ],
  "regu":  [ { "id": "RG-01", "...": "..." } ],
  "nomor": { "TKT-20261125": 7 }
}
```

`nomor` menyimpan nomor urut terakhir per hari supaya ID tidak bentrok setelah restart.
