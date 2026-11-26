// Package store menangani penyimpanan data tiket dan regu.
//
// CATATAN BELAJAR GO: INTERFACE
// Interface adalah daftar method. Tipe apa pun yang punya semua method itu
// OTOMATIS memenuhi interface tersebut (tidak perlu menulis "implements").
// Service hanya mengenal interface Penyimpanan, sehingga nanti kita bisa
// mengganti penyimpanan berkas JSON dengan PostgreSQL tanpa mengubah service.
package store

import "github.com/muhamadivan1/posko-gangguan/internal/domain"

// Perubahan adalah sekumpulan data yang harus disimpan BERSAMAAN.
// Contoh: saat penugasan, tiket dan regu berubah bersama. Bila hanya salah
// satu yang tersimpan, data menjadi tidak konsisten.
type Perubahan struct {
	Tiket []domain.Tiket
	Regu  []domain.Regu
}

// Penyimpanan adalah kontrak yang harus dipenuhi oleh semua jenis penyimpanan.
type Penyimpanan interface {
	AmbilTiket(id string) (domain.Tiket, error)
	DaftarTiket() ([]domain.Tiket, error)
	AmbilRegu(id string) (domain.Regu, error)
	DaftarRegu() ([]domain.Regu, error)

	// Simpan menyimpan semua isi Perubahan sebagai satu kesatuan.
	Simpan(p Perubahan) error

	// NomorBerikutnya memberi nomor urut yang terus naik untuk sebuah kunci,
	// misalnya "TKT-20261125". Dipakai untuk membuat ID tiket.
	NomorBerikutnya(kunci string) (int, error)

	// Reset mengganti seluruh isi penyimpanan, termasuk nomor urut.
	// Dipakai oleh fitur demo dan saat mengisi data contoh pertama kali.
	Reset(tiket []domain.Tiket, regu []domain.Regu, nomor map[string]int) error
}

// salinTiket membuat salinan DALAM (deep copy) dari sebuah tiket.
//
// Kenapa perlu? Struct yang disalin dengan "b := a" hanya menyalin field
// di level pertama. Field bertipe slice (Riwayat) tetap menunjuk ke array
// yang sama di memori. Bila dua goroutine sama-sama melakukan append, bisa
// terjadi data race. Dengan deep copy, setiap pemanggil memegang data
// miliknya sendiri.
func salinTiket(t domain.Tiket) domain.Tiket {
	t.Riwayat = append([]domain.Kejadian(nil), t.Riwayat...)
	t.DitugaskanPada = salinPointer(t.DitugaskanPada)
	t.TibaPada = salinPointer(t.TibaPada)
	t.SelesaiPada = salinPointer(t.SelesaiPada)
	return t
}

func salinRegu(r domain.Regu) domain.Regu {
	r.Anggota = append([]string(nil), r.Anggota...)
	return r
}

// salinPointer menyalin nilai yang ditunjuk pointer ke alamat memori baru.
func salinPointer[T any](p *T) *T {
	// Fungsi ini memakai GENERICS ([T any]), fitur sejak Go 1.18.
	// Artinya fungsi bisa dipakai untuk pointer tipe apa pun.
	if p == nil {
		return nil
	}
	v := *p
	return &v
}
