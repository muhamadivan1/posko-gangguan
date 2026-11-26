# Catatan untuk Wawancara dan Demo

## 1. Cerita 30 detik

"Posko Gangguan adalah backend Go untuk menangani laporan gangguan distribusi. Sistem mengurutkan tiket berdasarkan prioritas, merekomendasikan regu siaga terdekat, mencegah satu regu ditugaskan dua kali, dan memantau SLA waktu tiba dan pulih secara langsung lewat Server-Sent Events. Saya membangunnya hanya dengan pustaka standar Go, dengan 39 fungsi test yang lolos race detector. Ini proyek pertama saya yang benar-benar mendalami Go, dan saya memakai AI untuk mempercepat, tetapi setiap perilaku saya kunci dengan test."

## 2. Alur demo (5 menit)

1. Buka aplikasi (sudah dibangunkan sebelumnya). Tunjuk kartu ringkasan: ada tiket WASPADA.
2. Klik tiket "Perumahan Demo Timur Blok C" (TINGGI, belum ada regu). Tunjuk batang SLA dan daftar regu terdekat. Jelaskan bahwa Regu Foxtrot tidak muncul karena istirahat.
3. Klik **Tugaskan regu terdekat**. Tabel regu berubah jadi Bertugas.
4. Buka tab browser kedua berdampingan. Ubah status di tab pertama, tunjuk tab kedua ikut berubah (SSE).
5. Coba lompat status lewat curl untuk menunjukkan 409:
   `curl -X POST .../tiket/<id>/status -d '{"status":"SELESAI"}'`
6. Tunjuk riwayat tiket. Bila sudah lewat 30 menit, ada baris merah PERINGATAN dari goroutine pengawas.
7. Buka `internal/service/service_test.go`, tunjuk `TestTugaskanBersamaanTidakDobel`.

## 3. Pertanyaan yang mungkin muncul

**Kenapa tidak pakai Gin atau framework lain?**
Sejak Go 1.22, `net/http.ServeMux` sudah mendukung metode dan parameter path (`POST /tiket/{id}/status`). Untuk API sebesar ini, pustaka standar cukup, nol dependensi, dan lebih mudah dipelihara. Kalau tim memakai Gin atau Echo, pola handler-service-store tetap sama.

**Bagaimana mencegah race condition saat dua operator menugaskan bersamaan?**
Ada dua lapis. `store.Memori` memakai `RWMutex` agar map aman. `Service` memakai `Mutex` untuk seluruh operasi tulis, karena masalahnya *check-then-act*: membaca regu SIAGA lalu menulis BERTUGAS harus terjadi tanpa disela. Test melepas 100 goroutine bersamaan dan memastikan tepat satu berhasil. Kalau mutex dihapus, test itu gagal di sebagian percobaan.

**Kalau aplikasi dijalankan di beberapa server sekaligus?**
Mutex dalam proses tidak cukup. Solusinya pindah ke PostgreSQL dan pakai transaksi dengan `SELECT ... FOR UPDATE` pada baris regu, atau `UPDATE regu SET status='BERTUGAS' WHERE id=$1 AND status='SIAGA'` lalu cek jumlah baris yang berubah (optimistic). Karena service hanya bergantung pada interface `Penyimpanan`, perubahannya terlokalisasi di paket store.

**Kenapa SSE, bukan WebSocket?**
Arah datanya hanya server ke browser. SSE berjalan di atas HTTP biasa, browser menyambung ulang otomatis, dan tidak butuh pustaka tambahan.

**Bagaimana kalau browser lambat?**
Broker memakai channel ber-buffer dan `select` dengan `default`. Pesan untuk pelanggan lambat dibuang, bukan ditunggu, jadi tidak ada satu klien yang bisa membuat server macet. UI memuat ulang data penuh saat menerima peristiwa, jadi pesan yang terbuang tidak membuat tampilan salah.

**Bagaimana SLA dihitung dan diuji?**
Fungsi `Evaluasi` menerima waktu "sekarang" sebagai parameter, dan service menerima sumber waktu lewat `Opsi.Jam`. Di test saya pakai jam palsu yang bisa dimajukan 31 menit tanpa menunggu.

**Kenapa data disimpan di berkas JSON?**
Untuk demo satu instance tanpa CGO. Penulisannya atomik (tulis berkas sementara, fsync, rename) dan ada rollback bila gagal. Untuk produksi saya akan pindah ke PostgreSQL.

**Apa hubungannya dengan UP2D?**
UP2D mengatur distribusi dan menangani gangguan jaringan. Proyek Pantau Distribusi memantau penyulang, Gerbang Telemetri membaca perangkat lewat Modbus, dan Posko Gangguan menangani sisi laporan pelanggan dan regu. Langkah berikutnya yang masuk akal adalah tiket otomatis saat Pantau mendeteksi penyulang padam.

## 4. Sikap jujur yang perlu dijaga

- Semua data fiktif, tidak berafiliasi dengan PLN.
- Target SLA adalah asumsi demo. Saya tidak mengklaim itu standar resmi.
- Jarak memakai garis lurus, bukan rute jalan.
- Belum ada login per pengguna dan belum diuji beban.
- Saya baru mempelajari Go secara serius lewat proyek ini. Bila ditanya bagian yang belum dikuasai, jawab jujur lalu jelaskan cara mencarinya (dokumentasi `pkg.go.dev`, menulis test kecil).
