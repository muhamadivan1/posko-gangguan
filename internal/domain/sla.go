package domain

import (
	"math"
	"time"
)

// SLA (Service Level Agreement) di aplikasi ini terdiri dari dua ukuran:
//
//  1. Waktu TIBA  : dari laporan dibuat sampai regu tiba di lokasi
//                   (status PENANGANAN). Dikenal juga sebagai response time.
//  2. Waktu PULIH : dari laporan dibuat sampai gangguan selesai
//                   (status SELESAI). Dikenal juga sebagai recovery time.
//
// PENTING: angka target di KebijakanBawaan adalah ASUMSI DEMO. Angka ini
// bukan standar resmi PLN. Di aplikasi nyata, target diambil dari aturan
// internal perusahaan dan sebaiknya bisa diatur tanpa mengubah kode.

// TargetSLA menyimpan batas waktu untuk satu tingkat prioritas.
type TargetSLA struct {
	Tiba  time.Duration
	Pulih time.Duration
}

// KebijakanSLA memetakan prioritas ke target waktunya.
type KebijakanSLA map[Prioritas]TargetSLA

// KebijakanBawaan mengembalikan target SLA demo.
func KebijakanBawaan() KebijakanSLA {
	return KebijakanSLA{
		PrioritasTinggi: {Tiba: 30 * time.Minute, Pulih: 2 * time.Hour},
		PrioritasSedang: {Tiba: 60 * time.Minute, Pulih: 4 * time.Hour},
		PrioritasRendah: {Tiba: 120 * time.Minute, Pulih: 8 * time.Hour},
	}
}

// AmbangWaspada: bila waktu berjalan sudah 80% dari target, status SLA
// berubah menjadi WASPADA agar koordinator sempat bertindak.
const AmbangWaspada = 0.8

// StatusSLA adalah hasil penilaian SLA.
type StatusSLA string

const (
	SLAAman         StatusSLA = "AMAN"          // masih berjalan, di bawah 80%
	SLAWaspada      StatusSLA = "WASPADA"       // masih berjalan, 80% sampai 100%
	SLATerlampaui   StatusSLA = "TERLAMPAUI"    // melewati target
	SLATerpenuhi    StatusSLA = "TERPENUHI"     // sudah selesai dan tepat waktu
	SLATidakBerlaku StatusSLA = "TIDAK_BERLAKU" // tiket dibatalkan sebelum tahap ini
)

// HasilSLA adalah hasil penilaian satu ukuran (tiba atau pulih).
// Durasi disajikan dalam menit agar mudah dibaca UI dan laporan.
type HasilSLA struct {
	Status        StatusSLA `json:"status"`
	TargetMenit   float64   `json:"target_menit"`
	BerjalanMenit float64   `json:"berjalan_menit"`
	Persen        float64   `json:"persen"` // 100 berarti tepat di batas target
	BatasWaktu    time.Time `json:"batas_waktu"`
}

// EvaluasiSLA berisi dua hasil sekaligus.
type EvaluasiSLA struct {
	Tiba  HasilSLA `json:"tiba"`
	Pulih HasilSLA `json:"pulih"`
}

// Evaluasi menilai SLA sebuah tiket pada waktu "sekarang".
//
// Perhatikan bahwa waktu sekarang DIKIRIM sebagai parameter, bukan diambil
// di dalam fungsi dengan time.Now(). Dengan begitu test bisa memakai waktu
// tetap dan hasilnya selalu sama (deterministik).
func (k KebijakanSLA) Evaluasi(t Tiket, sekarang time.Time) EvaluasiSLA {
	target, ada := k[t.Prioritas]
	if !ada {
		target = k[PrioritasRendah]
	}
	dibatalkan := t.Status == StatusDibatalkan
	return EvaluasiSLA{
		Tiba:  nilai(t.DibuatPada, t.TibaPada, target.Tiba, sekarang, dibatalkan),
		Pulih: nilai(t.DibuatPada, t.SelesaiPada, target.Pulih, sekarang, dibatalkan),
	}
}

// nilai adalah fungsi bantu untuk menilai satu ukuran SLA.
// selesai bernilai nil bila tahap tersebut belum tercapai.
func nilai(mulai time.Time, selesai *time.Time, target time.Duration, sekarang time.Time, dibatalkan bool) HasilSLA {
	h := HasilSLA{
		TargetMenit: target.Minutes(),
		BatasWaktu:  mulai.Add(target),
	}

	// Tiket batal dan tahap ini belum tercapai: SLA tidak relevan lagi.
	if selesai == nil && dibatalkan {
		h.Status = SLATidakBerlaku
		return h
	}

	akhir := sekarang
	if selesai != nil {
		akhir = *selesai // *selesai = "isi dari pointer" (dereference)
	}
	berjalan := akhir.Sub(mulai)
	if berjalan < 0 {
		berjalan = 0
	}
	h.BerjalanMenit = bulat1(berjalan.Minutes())
	if target > 0 {
		h.Persen = bulat1(float64(berjalan) / float64(target) * 100)
	}

	switch {
	// "switch" tanpa ekspresi = rangkaian if/else if yang lebih rapi.
	case selesai != nil && berjalan <= target:
		h.Status = SLATerpenuhi
	case berjalan > target:
		h.Status = SLATerlampaui
	case float64(berjalan) >= AmbangWaspada*float64(target):
		h.Status = SLAWaspada
	default:
		h.Status = SLAAman
	}
	return h
}

// bulat1 membulatkan ke satu angka di belakang koma.
func bulat1(x float64) float64 {
	return math.Round(x*10) / 10
}
