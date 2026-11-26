# Rencana dan Hasil Uji

## 1. Strategi

| Tingkat | Alat | Cakupan |
|---|---|---|
| Unit | `testing` | domain (mesin status, validasi, jarak, SLA), store, broker |
| Integrasi service | `testing` + store memori + jam palsu | penugasan, konkurensi, SLA, ringkasan, data demo |
| API | `net/http/httptest` | semua kode galat, kunci API, CORS, SSE |
| Konkurensi | `go test -race` | seluruh paket |
| Manual | browser + curl | alur UI, peta, notifikasi SSE, restart |

Perintah:

```bash
go test -race -count=1 ./...          # semua test
go test -v ./internal/service         # rinci satu paket
go test -run TestTugaskan ./...       # hanya test bernama TestTugaskan...
go test -cover ./internal/...         # persentase cakupan
```

Hasil terakhir (Go 1.24, Linux): **39 fungsi test (79 termasuk sub-test) lulus dengan race detector**.

| Paket | Cakupan baris |
|---|---|
| domain | 85,2% |
| events | 96,3% |
| service | 82,3% |
| httpapi | 77,6% |
| store | 63,5% |

## 2. Kasus uji otomatis

### domain (`internal/domain/domain_test.go`)

| ID | Test | Yang dibuktikan |
|---|---|---|
| D1 | TestTransisiStatus | 12 pasangan transisi sah dan tidak sah |
| D2 | TestUbahStatusMengisiWaktuDanRiwayat | cap waktu ditugaskan/tiba/selesai terisi, 4 baris riwayat |
| D3 | TestUbahStatusDitolak | lompatan status → ErrTransisiTidakValid, status tidak berubah. Status asing → ErrValidasi |
| D4 | TestKembaliKeBaruMelepasRegu | kembali ke BARU mengosongkan regu, jarak, waktu ditugaskan |
| D5 | TestValidasiTiketBaru | perapian input, prioritas otomatis dan manual, 6 jenis input salah |
| D6 | TestJarakKM | haversine: 1° di khatulistiwa ≈ 111,19 km, titik sama = 0 |
| D7 | TestPerkiraanWaktuTempuh | 15 km pada 30 km/jam = 30 menit |
| D8 | TestEvaluasiSLA | AMAN, WASPADA di 80%, TERLAMPAUI, TERPENUHI, TIDAK_BERLAKU |
| D9 | TestReguAturStatusManual | BERTUGAS manual ditolak, regu pemegang tiket tidak bisa istirahat |

### store (`internal/store/memori_test.go`)

| ID | Test | Yang dibuktikan |
|---|---|---|
| S1 | TestSimpanDanBacaUlangDariBerkas | data, penanda SLA, dan nomor urut bertahan setelah restart. Tidak ada berkas sementara tertinggal |
| S2 | TestBerkasRusakDilaporkan | JSON rusak menghasilkan error, bukan data kosong diam-diam |
| S3 | TestTidakDitemukan | ErrTidakDitemukan untuk tiket dan regu |
| S4 | TestSalinanTerpisah | mengubah hasil baca tidak mengubah isi penyimpanan |
| S5 | TestGagalTulisDikembalikan | gagal tulis berkas → perubahan di memori dibatalkan |

### events (`internal/events/broker_test.go`)

| ID | Test | Yang dibuktikan |
|---|---|---|
| E1 | TestTerbitkanSampaiKeSemuaPelanggan | semua pelanggan menerima pesan |
| E2 | TestPelangganLambatTidakMemblokir | 100 pesan ke pelanggan yang tidak membaca selesai < 1 detik, 99 dibuang |
| E3 | TestBerhentiMenutupChannelDanAmanDipanggilDuaKali | berhenti() idempoten, terbitkan setelahnya tidak panic |

### service (`internal/service/service_test.go`)

| ID | Test | Yang dibuktikan |
|---|---|---|
| V1 | TestBuatTiketMembuatIDBerurutan | `TKT-20261125-0001`, `-0002`, peristiwa terbit |
| V2 | TestBuatTiketInputSalah | input kosong ditolak |
| V3 | TestTugaskanMemilihReguSiagaTerdekat | regu istirahat dilewati walau paling dekat, jarak ≈ 0,56 km |
| V4 | TestTugaskanReguTertentuYangSibukDitolak | regu sibuk/istirahat ditolak, tiket tidak bisa ditugaskan dua kali |
| V5 | TestTanpaReguSiaga | tidak ada regu → ErrReguTidakTersedia |
| V6 | **TestTugaskanBersamaanTidakDobel** | 100 goroutine dilepas bersamaan, 1 regu → tepat 1 berhasil |
| V7 | TestAlurLengkapMelepasDanMemindahkanRegu | SLA tiba 20 menit TERPENUHI, regu SIAGA dan pindah ke lokasi tiket |
| V8 | TestUbahStatusKeDitugaskanHarusLewatTugaskan | jalan pintas ditolak |
| V9 | TestBatalkanMelepasRegu | regu dilepas tanpa pindah lokasi |
| V10 | TestDaftarTiketUrutanAntrean | urutan prioritas, lama menunggu, tiket tutup di bawah, saringan |
| V11 | TestPeriksaSLAMencatatSekali | peringatan muncul tepat setelah 30 menit dan hanya sekali |
| V12 | TestJalankanPengawasSLABerhentiSaatContextBatal | goroutine berhenti setelah context batal |
| V13 | TestRingkasan | hitungan status, rata-rata dan persen tepat SLA |
| V14 | TestIsiDataDemoKonsisten | invarian regu-tiket di data demo, nomor ID berlanjut |

### httpapi (`internal/httpapi/server_test.go`)

| ID | Test | Yang dibuktikan |
|---|---|---|
| H1 | TestAlurLengkapLewatHTTP | buat → kandidat → tugaskan → 3 status → ringkasan |
| H2 | TestKodeGalat | 11 kasus: 400, 403, 404, 409, 422 dengan kode yang benar |
| H3 | TestBodyTerlaluBesar | body > 64 KB → 413 |
| H4 | TestKunciAPI | GET terbuka, POST tanpa/salah kunci 401, benar 201 |
| H5 | TestCORSPreflight | OPTIONS → 204 dengan header CORS |
| H6 | TestResetDemo | reset mengembalikan 7 tiket demo |
| H7 | TestBerkasStatisDanHealthz | index.html dan /healthz |
| H8 | TestSSEMenerimaPeristiwa | server sungguhan, klien menerima `event: tiket.dibuat` |

## 3. Uji manual (UAT)

| ID | Langkah | Hasil yang diharapkan | Hasil |
|---|---|---|---|
| M1 | Jalankan `go run ./cmd/posko`, buka `localhost:8080` | 7 tiket demo, 6 regu, indikator "● langsung" hijau | Lulus |
| M2 | Klik tiket BARU prioritas TINGGI | detail, batang SLA, daftar regu siaga terdekat | Lulus |
| M3 | Klik "Tugaskan regu terdekat" | status DITUGASKAN, regu jadi Bertugas di tabel | Lulus |
| M4 | Buka dua tab browser, tugaskan di tab 1 | tab 2 ikut berubah tanpa muat ulang | Lulus (SSE) |
| M5 | Klik peta, isi form laporan baru | koordinat terisi, tiket baru muncul di antrean | Perlu cek di laptop (ubin peta butuh internet) |
| M6 | Majukan tiket sampai SELESAI | regu kembali Siaga, ringkasan berubah | Lulus |
| M7 | Coba "Istirahatkan" regu yang bertugas | tombol tidak muncul. Lewat API → 409 | Lulus |
| M8 | Tunggu tiket TINGGI melewati 30 menit | notifikasi merah "SLA terlampaui", riwayat berisi PERINGATAN | Lulus (SLA_INTERVAL=2s) |
| M9 | Ctrl+C saat browser masih terbuka | log "server berhenti" tanpa menunggu 10 detik | Lulus |
| M10 | Jalankan lagi | data terakhir tetap ada, ID berlanjut | Lulus |
| M11 | Jalankan dengan `API_KEY=rahasia`, ubah status tanpa kunci | pesan galat "X-API-Key tidak ada atau salah" | Lulus |
| M12 | Isi pelapor `<script>alert(1)</script>` | teks tampil apa adanya, tidak dieksekusi | Lulus |

## 4. Belum diuji

- Docker image belum di-build di lingkungan pengembangan ini.
- Deploy ke Render belum dicoba (dilakukan sendiri mengikuti PANDUAN_HOSTING).
- Ubin peta OpenStreetMap tidak bisa dimuat di lingkungan uji (tanpa internet). Pustaka Leaflet, penanda tiket dan regu sudah terlihat berjalan.
- Uji beban (load test) belum dilakukan.
