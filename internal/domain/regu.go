package domain

import "fmt"

// StatusRegu menunjukkan ketersediaan regu lapangan.
type StatusRegu string

const (
	ReguSiaga     StatusRegu = "SIAGA"     // siap ditugaskan
	ReguBertugas  StatusRegu = "BERTUGAS"  // sedang menangani satu tiket
	ReguIstirahat StatusRegu = "ISTIRAHAT" // di luar shift, tidak bisa ditugaskan
)

// Valid memeriksa apakah status regu dikenal.
func (s StatusRegu) Valid() bool {
	switch s {
	case ReguSiaga, ReguBertugas, ReguIstirahat:
		return true
	}
	return false
}

// Regu adalah satu tim lapangan (biasanya 2 sampai 3 petugas dan 1 kendaraan).
type Regu struct {
	ID      string     `json:"id"`
	Nama    string     `json:"nama"`
	Posko   string     `json:"posko"`
	Anggota []string   `json:"anggota"`
	Lokasi  Titik      `json:"lokasi"` // posisi terakhir yang diketahui
	Status  StatusRegu `json:"status"`
	TiketID string     `json:"tiket_id,omitempty"` // tiket yang sedang dikerjakan
}

// BisaDitugaskan bernilai true bila regu siaga dan tidak memegang tiket.
func (r Regu) BisaDitugaskan() bool {
	return r.Status == ReguSiaga && r.TiketID == ""
}

// AturStatusManual dipakai oleh koordinator untuk mengubah status regu
// (misalnya ganti shift). Status BERTUGAS tidak boleh diatur manual karena
// hanya boleh terjadi lewat proses penugasan tiket.
func (r *Regu) AturStatusManual(s StatusRegu) error {
	if s != ReguSiaga && s != ReguIstirahat {
		return fmt.Errorf("%w: status regu hanya bisa diatur ke SIAGA atau ISTIRAHAT", ErrValidasi)
	}
	if r.TiketID != "" {
		return fmt.Errorf("%w: regu %s masih memegang tiket %s", ErrReguTidakTersedia, r.ID, r.TiketID)
	}
	r.Status = s
	return nil
}
