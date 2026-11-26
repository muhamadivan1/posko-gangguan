package service

import (
	"time"

	"github.com/muhamadivan1/posko-gangguan/internal/domain"
)

// Ringkasan adalah angka-angka untuk kartu dasbor posko.
type Ringkasan struct {
	Waktu time.Time `json:"waktu"`

	TiketPerStatus map[domain.StatusTiket]int `json:"tiket_per_status"`
	TiketAktif     int                        `json:"tiket_aktif"`
	ReguPerStatus  map[domain.StatusRegu]int  `json:"regu_per_status"`

	// Tiket aktif yang SLA-nya sedang bermasalah.
	AktifWaspada    int `json:"aktif_waspada"`
	AktifTerlampaui int `json:"aktif_terlampaui"`

	// Kinerja tiket yang sudah mencapai tahap tiba atau pulih.
	JumlahDiukurTiba   int     `json:"jumlah_diukur_tiba"`
	RataRataTibaMenit  float64 `json:"rata_rata_tiba_menit"`
	PersenTibaTepat    float64 `json:"persen_tiba_tepat"`
	JumlahDiukurPulih  int     `json:"jumlah_diukur_pulih"`
	RataRataPulihMenit float64 `json:"rata_rata_pulih_menit"`
	PersenPulihTepat   float64 `json:"persen_pulih_tepat"`
}

// Ringkasan menghitung statistik dari seluruh tiket dan regu.
func (s *Service) Ringkasan() (Ringkasan, error) {
	tiket, err := s.db.DaftarTiket()
	if err != nil {
		return Ringkasan{}, err
	}
	regu, err := s.db.DaftarRegu()
	if err != nil {
		return Ringkasan{}, err
	}

	now := s.sekarang()
	r := Ringkasan{
		Waktu:          now,
		TiketPerStatus: map[domain.StatusTiket]int{},
		ReguPerStatus:  map[domain.StatusRegu]int{},
	}

	// Isi semua status dengan 0 agar JSON selalu lengkap (UI tidak perlu
	// menebak status yang tidak muncul).
	for _, st := range []domain.StatusTiket{
		domain.StatusBaru, domain.StatusDitugaskan, domain.StatusPerjalanan,
		domain.StatusPenanganan, domain.StatusSelesai, domain.StatusDibatalkan,
	} {
		r.TiketPerStatus[st] = 0
	}
	for _, st := range []domain.StatusRegu{domain.ReguSiaga, domain.ReguBertugas, domain.ReguIstirahat} {
		r.ReguPerStatus[st] = 0
	}
	for _, rg := range regu {
		r.ReguPerStatus[rg.Status]++
	}

	var totalTiba, totalPulih float64
	var tepatTiba, tepatPulih int

	for _, t := range tiket {
		r.TiketPerStatus[t.Status]++
		ev := s.sla.Evaluasi(t, now)

		if t.Status.Aktif() {
			r.TiketAktif++
			switch terburuk(ev, t) {
			case domain.SLATerlampaui:
				r.AktifTerlampaui++
			case domain.SLAWaspada:
				r.AktifWaspada++
			}
		}
		if t.TibaPada != nil {
			r.JumlahDiukurTiba++
			totalTiba += ev.Tiba.BerjalanMenit
			if ev.Tiba.Status == domain.SLATerpenuhi {
				tepatTiba++
			}
		}
		if t.SelesaiPada != nil {
			r.JumlahDiukurPulih++
			totalPulih += ev.Pulih.BerjalanMenit
			if ev.Pulih.Status == domain.SLATerpenuhi {
				tepatPulih++
			}
		}
	}

	// Hati-hati pembagian dengan nol. Di Go, float dibagi 0 menghasilkan
	// NaN atau Inf, dan encoding/json akan GAGAL mengubah NaN ke JSON.
	if r.JumlahDiukurTiba > 0 {
		r.RataRataTibaMenit = bulat1(totalTiba / float64(r.JumlahDiukurTiba))
		r.PersenTibaTepat = bulat1(float64(tepatTiba) / float64(r.JumlahDiukurTiba) * 100)
	}
	if r.JumlahDiukurPulih > 0 {
		r.RataRataPulihMenit = bulat1(totalPulih / float64(r.JumlahDiukurPulih))
		r.PersenPulihTepat = bulat1(float64(tepatPulih) / float64(r.JumlahDiukurPulih) * 100)
	}
	return r, nil
}

// terburuk memilih status SLA paling buruk untuk tiket yang masih aktif.
// Target tiba hanya dihitung bila regu belum tiba.
func terburuk(ev domain.EvaluasiSLA, t domain.Tiket) domain.StatusSLA {
	daftar := []domain.StatusSLA{ev.Pulih.Status}
	if t.TibaPada == nil {
		daftar = append(daftar, ev.Tiba.Status)
	}
	hasil := domain.SLAAman
	for _, st := range daftar {
		if st == domain.SLATerlampaui {
			return domain.SLATerlampaui
		}
		if st == domain.SLAWaspada {
			hasil = domain.SLAWaspada
		}
	}
	return hasil
}

func bulat1(x float64) float64 {
	return float64(int(x*10+0.5)) / 10
}
