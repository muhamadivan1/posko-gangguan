# Dokumentasi API

Basis URL lokal: `http://localhost:8080/api/v1`

Semua request dan respons memakai JSON (UTF-8). Waktu dalam format RFC 3339 UTC, misalnya `2026-11-25T01:00:00Z`.

## Autentikasi

Bila server dijalankan dengan `API_KEY`, semua request **selain GET** wajib menyertakan header:

```
X-API-Key: <kunci>
```

## Format galat

```json
{ "error": { "kode": "TRANSISI_TIDAK_VALID", "pesan": "perubahan status tidak diizinkan: dari BARU ke SELESAI" } }
```

| HTTP | kode | Penyebab |
|---|---|---|
| 400 | `JSON_TIDAK_VALID` | body kosong, JSON rusak, ada field tidak dikenal, lebih dari satu objek |
| 400 | `QUERY_TIDAK_VALID` | parameter query salah |
| 401 | `KUNCI_SALAH` | header `X-API-Key` tidak ada atau salah |
| 403 | `DEMO_NONAKTIF` | reset demo saat `DEMO_MODE=false` |
| 404 | `TIDAK_DITEMUKAN` | tiket atau regu tidak ada |
| 404 | `RUTE_TIDAK_ADA` | alamat API tidak dikenal |
| 409 | `TRANSISI_TIDAK_VALID` | perubahan status tidak sesuai mesin status |
| 409 | `REGU_TIDAK_TERSEDIA` | regu sedang bertugas/istirahat, atau tidak ada regu siaga |
| 413 | `BODY_TERLALU_BESAR` | body lebih dari 64 KB |
| 422 | `VALIDASI` | isi field tidak memenuhi aturan |
| 500 | `INTERNAL` | galat server (detail hanya di log) |

## Ringkasan endpoint

| Metode | Path | Fungsi |
|---|---|---|
| GET | `/healthz` (tanpa `/api/v1`) | cek server hidup |
| GET | `/info` | referensi: kategori, target SLA, perlu kunci atau tidak |
| GET | `/ringkasan` | angka dasbor |
| GET | `/tiket` | daftar tiket |
| POST | `/tiket` | buat tiket |
| GET | `/tiket/{id}` | detail tiket |
| GET | `/tiket/{id}/kandidat` | regu siaga terurut jarak |
| POST | `/tiket/{id}/tugaskan` | tugaskan regu |
| POST | `/tiket/{id}/status` | ubah status |
| GET | `/regu` | daftar regu |
| POST | `/regu/{id}/status` | atur SIAGA / ISTIRAHAT |
| GET | `/peristiwa` | aliran Server-Sent Events |
| POST | `/demo/reset` | muat ulang data demo |

---

## GET /healthz

```json
{ "status": "ok", "versi": "1.0.0", "waktu": "2026-11-25T16:46:03Z", "pelanggan_sse": 1 }
```

## GET /info

```json
{
  "nama": "Posko Gangguan",
  "versi": "1.0.0",
  "perlu_kunci": false,
  "mode_demo": true,
  "kategori": [ { "kode": "KABEL_PUTUS", "prioritas_bawaan": "TINGGI" } ],
  "target_sla": [ { "prioritas": "TINGGI", "tiba_menit": 30, "pulih_menit": 120 } ],
  "kecepatan_kmj": 30,
  "catatan": "Data fiktif. Target SLA adalah asumsi demo, bukan standar resmi."
}
```

## GET /ringkasan

```json
{
  "waktu": "2026-11-25T16:46:03Z",
  "tiket_per_status": { "BARU": 2, "DITUGASKAN": 0, "PERJALANAN": 1, "PENANGANAN": 1, "SELESAI": 2, "DIBATALKAN": 1 },
  "tiket_aktif": 4,
  "regu_per_status": { "SIAGA": 3, "BERTUGAS": 2, "ISTIRAHAT": 1 },
  "aktif_waspada": 2,
  "aktif_terlampaui": 0,
  "jumlah_diukur_tiba": 3,
  "rata_rata_tiba_menit": 46.7,
  "persen_tiba_tepat": 66.7,
  "jumlah_diukur_pulih": 2,
  "rata_rata_pulih_menit": 125,
  "persen_pulih_tepat": 100
}
```

## GET /tiket

Query opsional: `status`, `prioritas`, `aktif=true`.

```
GET /api/v1/tiket?aktif=true&prioritas=TINGGI
```

```json
{ "data": [ /* TiketTampil, lihat di bawah */ ], "jumlah": 2 }
```

## POST /tiket

Request:

```json
{
  "pelapor": "Pak Dedi",
  "id_pelanggan": "DEMO-000102",
  "alamat": "Jl. Demo Utara No. 3",
  "lat": -6.881,
  "lng": 107.612,
  "penyulang": "PYL-01",
  "kategori": "KABEL_PUTUS",
  "prioritas": "",
  "keterangan": "Kabel menjuntai ke jalan"
}
```

Wajib: `pelapor`, `alamat`, `lat`, `lng`, `kategori`. `prioritas` kosong berarti otomatis.

Respons `201 Created`, header `Location: /api/v1/tiket/TKT-20261125-0008`:

```json
{
  "id": "TKT-20261125-0008",
  "pelapor": "Pak Dedi",
  "id_pelanggan": "DEMO-000102",
  "alamat": "Jl. Demo Utara No. 3",
  "lokasi": { "lat": -6.881, "lng": 107.612 },
  "penyulang": "PYL-01",
  "kategori": "KABEL_PUTUS",
  "prioritas": "TINGGI",
  "keterangan": "Kabel menjuntai ke jalan",
  "status": "BARU",
  "dibuat_pada": "2026-11-25T16:46:13Z",
  "ditugaskan_pada": null,
  "tiba_pada": null,
  "selesai_pada": null,
  "riwayat": [
    { "waktu": "2026-11-25T16:46:13Z", "ke": "BARU", "catatan": "laporan diterima, prioritas TINGGI" }
  ],
  "sla": {
    "tiba":  { "status": "AMAN", "target_menit": 30,  "berjalan_menit": 0, "persen": 0, "batas_waktu": "2026-11-25T17:16:13Z" },
    "pulih": { "status": "AMAN", "target_menit": 120, "berjalan_menit": 0, "persen": 0, "batas_waktu": "2026-11-25T18:46:13Z" }
  },
  "tujuan_berikutnya": ["DITUGASKAN", "DIBATALKAN"]
}
```

## GET /tiket/{id}/kandidat

Query opsional: `maks` (bilangan bulat ≥ 0, 0 = semua).

```json
{
  "data": [
    { "regu": { "id": "RG-03", "nama": "Regu Charlie", "status": "SIAGA", "...": "..." }, "jarak_km": 0.81, "perkiraan_tiba_menit": 2 },
    { "regu": { "id": "RG-01", "nama": "Regu Alfa", "status": "SIAGA", "...": "..." }, "jarak_km": 4.9, "perkiraan_tiba_menit": 10 }
  ],
  "jumlah": 2
}
```

## POST /tiket/{id}/tugaskan

Body opsional. Kosong atau `regu_id` kosong = regu siaga terdekat.

```json
{ "regu_id": "RG-03" }
```

Respons `200` berisi `TiketTampil` dengan `status: "DITUGASKAN"`, `regu_id`, `nama_regu`, `jarak_km`.

## POST /tiket/{id}/status

```json
{ "status": "PERJALANAN", "catatan": "regu berangkat" }
```

Status yang boleh dikirim: `PERJALANAN`, `PENANGANAN`, `SELESAI`, `BARU` (lepas regu), `DIBATALKAN`. Untuk `DITUGASKAN` gunakan endpoint tugaskan. `catatan` maksimal 300 karakter.

## GET /regu

```json
{
  "data": [
    {
      "id": "RG-01", "nama": "Regu Alfa", "posko": "Posko Demo Utara",
      "anggota": ["Petugas A1", "Petugas A2"],
      "lokasi": { "lat": -6.8735, "lng": 107.605 },
      "status": "SIAGA"
    }
  ],
  "jumlah": 6
}
```

## POST /regu/{id}/status

```json
{ "status": "ISTIRAHAT" }
```

Hanya `SIAGA` atau `ISTIRAHAT`. Ditolak (409) bila regu sedang memegang tiket.

## GET /peristiwa (Server-Sent Events)

```
event: tiket.dibuat
data: {"jenis":"tiket.dibuat","waktu":"2026-11-25T16:46:13Z","data":{ ...TiketTampil... }}
```

| event | data |
|---|---|
| `tiket.dibuat` | TiketTampil |
| `tiket.diperbarui` | TiketTampil |
| `regu.diperbarui` | Regu |
| `sla.terlampaui` | TiketTampil |
| `data.direset` | kosong |

Contoh di JavaScript:

```js
const es = new EventSource("/api/v1/peristiwa");
es.addEventListener("tiket.dibuat", (e) => console.log(JSON.parse(e.data)));
```

## POST /demo/reset

Hanya bila `DEMO_MODE=true`. Respons: `{"pesan": "data demo dimuat ulang"}`.
