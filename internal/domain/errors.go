// Package domain berisi "inti bisnis" aplikasi: tipe data (Tiket, Regu),
// aturan perpindahan status, perhitungan SLA, dan perhitungan jarak.
//
// CATATAN BELAJAR GO
//   - Setiap berkas .go selalu diawali "package <nama>". Semua berkas di satu
//     folder wajib memakai nama package yang sama.
//   - Package domain sengaja TIDAK mengimpor HTTP, database, atau JSON berkas.
//     Tujuannya agar aturan bisnis mudah diuji dan tidak bergantung pada
//     teknologi apa pun. Pola ini sering disebut "clean architecture" atau
//     "hexagonal architecture".
package domain

import "errors"

// Di Go, error adalah nilai biasa (bukan exception seperti di Java/Python).
// Fungsi yang bisa gagal mengembalikan error sebagai nilai terakhir, lalu
// pemanggil memeriksanya dengan "if err != nil { ... }".
//
// Variabel di bawah ini disebut "sentinel error": error yang sudah disiapkan
// sejak awal agar pemanggil bisa mengenali jenis kegagalan memakai
// errors.Is(err, domain.ErrTidakDitemukan). Lapisan HTTP memakainya untuk
// memilih kode status (404, 409, 422, dan seterusnya).
var (
	// ErrTidakDitemukan dipakai saat tiket atau regu dengan ID tertentu tidak ada.
	ErrTidakDitemukan = errors.New("data tidak ditemukan")

	// ErrValidasi dipakai saat input dari pengguna tidak memenuhi aturan.
	ErrValidasi = errors.New("input tidak valid")

	// ErrTransisiTidakValid dipakai saat status tiket diubah ke status yang
	// tidak diizinkan, misalnya dari BARU langsung ke SELESAI.
	ErrTransisiTidakValid = errors.New("perubahan status tidak diizinkan")

	// ErrReguTidakTersedia dipakai saat regu yang dipilih sedang bertugas
	// atau istirahat, atau saat tidak ada satu pun regu yang siaga.
	ErrReguTidakTersedia = errors.New("regu tidak tersedia")
)
