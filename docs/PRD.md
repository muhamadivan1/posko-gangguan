# PRD: Posko Gangguan

| | |
|---|---|
| Versi dokumen | 1.0 |
| Versi aplikasi | 1.0.0 |
| Tanggal | 25 November 2026 |
| Penyusun | Muhamad Ivan Fadilah |
| Status | Selesai untuk portofolio |

> Semua data dan angka target di dokumen ini fiktif atau asumsi demo. Tidak berafiliasi dengan PLN.

## 1. Latar belakang

Gangguan jaringan distribusi (kabel putus, padam satu area, tiang miring, tegangan tidak normal) dilaporkan pelanggan melalui telepon atau aplikasi. Laporan lalu diteruskan ke posko, dan koordinator posko memilih regu yang akan berangkat.

Tanpa alat bantu, koordinator menghadapi tiga masalah:

1. **Urutan prioritas tidak jelas.** Laporan kabel putus (berisiko keselamatan) bisa tertumpuk di bawah laporan padam satu rumah.
2. **Pemilihan regu mengandalkan ingatan.** Koordinator harus mengingat regu mana yang kosong dan di mana posisinya.
3. **Batas waktu tidak terlihat.** Tiket yang hampir melewati target baru disadari setelah terlambat.

## 2. Tujuan

| Kode | Tujuan | Ukuran keberhasilan (demo) |
|---|---|---|
| T1 | Antrean tiket otomatis terurut menurut prioritas lalu lama menunggu | urutan sesuai aturan di semua test |
| T2 | Rekomendasi regu siaga terdekat dalam satu klik | regu terdekat terpilih, regu istirahat/bertugas dilewati |
| T3 | Satu regu tidak pernah memegang dua tiket | 0 dobel penugasan pada uji 100 request bersamaan |
| T4 | SLA tiba dan pulih terlihat sebelum terlambat | status WASPADA muncul pada 80% target |
| T5 | Layar posko terbarui tanpa muat ulang | peristiwa SSE sampai ke browser |

## 3. Bukan tujuan (di luar cakupan v1)

- Integrasi dengan sistem pelanggan resmi atau aplikasi pelaporan resmi.
- Pelacakan GPS regu secara langsung (posisi regu diperbarui saat tiket selesai).
- Rute jalan sebenarnya (memakai jarak garis lurus).
- Login per pengguna dan hak akses per peran.
- Aplikasi seluler untuk regu.

## 4. Pengguna

| Peran | Kebutuhan utama |
|---|---|
| Operator / koordinator posko | mencatat laporan, melihat antrean, menugaskan regu, memantau SLA |
| Regu lapangan (diwakili operator di v1) | memperbarui status: berangkat, tiba, selesai |
| Supervisor | melihat ringkasan kinerja: rata-rata waktu tiba dan pulih, persen tepat SLA |
| Sistem lain (masa depan) | membuat tiket lewat REST API |

## 5. Kebutuhan fungsional

| Kode | Kebutuhan | Prioritas |
|---|---|---|
| F1 | Membuat tiket dengan pelapor, alamat, koordinat, kategori, penyulang, keterangan | Wajib |
| F2 | Prioritas otomatis dari kategori, bisa ditimpa manual | Wajib |
| F3 | ID tiket berurutan per hari: `TKT-YYYYMMDD-NNNN` (tanggal WIB) | Wajib |
| F4 | Validasi input, semua kesalahan dilaporkan sekaligus | Wajib |
| F5 | Daftar tiket dengan saringan status, prioritas, dan "hanya aktif" | Wajib |
| F6 | Kandidat regu siaga terurut dari yang terdekat, dengan jarak dan perkiraan waktu tempuh | Wajib |
| F7 | Tugaskan regu terdekat otomatis atau regu pilihan | Wajib |
| F8 | Perubahan status mengikuti mesin status. Transisi tidak sah ditolak | Wajib |
| F9 | Regu dilepas saat tiket kembali ke BARU, selesai, atau dibatalkan | Wajib |
| F10 | Posisi regu pindah ke lokasi tiket saat tiket selesai | Sebaiknya |
| F11 | Status regu manual: SIAGA atau ISTIRAHAT (tidak boleh bila memegang tiket) | Wajib |
| F12 | Evaluasi SLA tiba dan pulih per tiket | Wajib |
| F13 | Pengawas SLA berkala mencatat peringatan sekali per tiket per jenis | Wajib |
| F14 | Riwayat perubahan per tiket | Wajib |
| F15 | Ringkasan: jumlah per status, regu per status, SLA bermasalah, rata-rata, persen tepat | Wajib |
| F16 | Peristiwa langsung (SSE) untuk tiket dibuat, diperbarui, regu, SLA, reset | Wajib |
| F17 | Peta tiket dan regu, klik peta untuk mengisi koordinat | Sebaiknya |
| F18 | Data demo fiktif dan tombol muat ulang demo | Wajib untuk portofolio |

## 6. Aturan bisnis

### 6.1 Prioritas bawaan

| Kategori | Prioritas | Alasan |
|---|---|---|
| KABEL_PUTUS | TINGGI | risiko keselamatan warga |
| PADAM_SATU_AREA | TINGGI | banyak pelanggan terdampak |
| TIANG_MIRING | SEDANG | berpotensi menjadi gangguan besar |
| TEGANGAN_TIDAK_NORMAL | SEDANG | dapat merusak peralatan pelanggan |
| PADAM_SATU_RUMAH | RENDAH | dampak terbatas |
| LAINNYA | RENDAH | perlu dinilai operator |

### 6.2 Target SLA (asumsi demo)

| Prioritas | Target tiba | Target pulih |
|---|---|---|
| TINGGI | 30 menit | 120 menit |
| SEDANG | 60 menit | 240 menit |
| RENDAH | 120 menit | 480 menit |

Waktu dihitung sejak tiket dibuat. Status WASPADA bila waktu berjalan ≥ 80% target.

### 6.3 Urutan antrean

1. Tiket aktif di atas tiket yang sudah ditutup.
2. Di antara tiket aktif: prioritas lebih tinggi dulu, lalu yang paling lama menunggu.
3. Di antara tiket tutup: yang terbaru dulu.

## 7. Kebutuhan non-fungsional

| Kode | Kebutuhan |
|---|---|
| NF1 | Hanya pustaka standar Go, satu binary, mudah di-deploy |
| NF2 | Aman untuk akses bersamaan: lolos `go test -race` |
| NF3 | Data tidak rusak saat proses mati mendadak (penulisan atomik) |
| NF4 | Server punya batas waktu baca/tulis dan batas ukuran body 64 KB |
| NF5 | Galat API berformat seragam `{"error":{"kode","pesan"}}` |
| NF6 | Graceful shutdown maksimal 10 detik |
| NF7 | Semua teks dari pengguna di-escape di UI (cegah XSS) |
| NF8 | Kode berkomentar bahasa Indonesia untuk keperluan belajar |

## 8. Risiko dan mitigasi

| Risiko | Mitigasi |
|---|---|
| Dua koordinator menugaskan regu yang sama | mutex di service + test konkurensi |
| Browser lambat membuat server macet | broker tidak memblokir, pesan untuk pelanggan lambat dibuang |
| Berkas data setengah tertulis | tulis ke berkas sementara, `Sync`, lalu `Rename` |
| Data hilang di hosting gratis | dinyatakan jelas sebagai demo, data demo dimuat ulang otomatis |

## 9. Rencana pengembangan berikutnya

1. Ganti penyimpanan dengan PostgreSQL (cukup membuat tipe baru yang memenuhi `store.Penyimpanan`).
2. Endpoint untuk regu memperbarui posisi GPS.
3. Login dan peran (operator, regu, supervisor).
4. Integrasi dengan Pantau Distribusi: tiket otomatis saat penyulang padam.
5. Rute jalan sebenarnya dengan layanan routing.
