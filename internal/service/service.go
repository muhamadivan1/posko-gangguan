// Package service berisi LOGIKA APLIKASI (use case): membuat tiket, memilih
// regu terdekat, mengubah status, menghitung ringkasan, dan mengawasi SLA.
//
// Alur lapisan:  HTTP handler  ->  service  ->  domain + store
// Handler hanya mengurus JSON dan kode status HTTP. Semua keputusan bisnis
// ada di sini dan di package domain.
package service

import (
	"context"
	"fmt"
	"io"
	"log/slog"
	"sort"
	"sync"
	"time"

	"github.com/muhamadivan1/posko-gangguan/internal/domain"
	"github.com/muhamadivan1/posko-gangguan/internal/events"
	"github.com/muhamadivan1/posko-gangguan/internal/seed"
	"github.com/muhamadivan1/posko-gangguan/internal/store"
)

// Penerbit adalah interface kecil untuk menerbitkan peristiwa.
//
// Idiom Go: interface didefinisikan oleh PEMAKAINYA, bukan oleh pembuatnya,
// dan sebaiknya sekecil mungkin. Service hanya butuh satu method, jadi
// interface-nya juga satu method. *events.Broker otomatis memenuhinya.
// Di test, kita bisa memakai penerbit palsu.
type Penerbit interface {
	Terbitkan(jenis string, data any)
}

// penerbitKosong dipakai bila tidak ada penerbit (misalnya di test).
type penerbitKosong struct{}

func (penerbitKosong) Terbitkan(string, any) {}

// Opsi berisi pengaturan opsional untuk Service.
type Opsi struct {
	SLA      domain.KebijakanSLA
	Zona     *time.Location   // zona waktu untuk tanggal di ID tiket
	Jam      func() time.Time // sumber waktu, bisa diganti saat test
	Penerbit Penerbit
	Log      *slog.Logger
}

// Service adalah pusat logika aplikasi.
type Service struct {
	// mu memastikan hanya SATU operasi tulis yang berjalan pada satu waktu.
	// Ini mencegah "race condition" klasik: dua koordinator menekan tombol
	// "Tugaskan" bersamaan dan regu yang sama terpilih untuk dua tiket.
	// Lihat TestTugaskanBersamaanTidakDobel di service_test.go.
	mu sync.Mutex

	db   store.Penyimpanan
	sla  domain.KebijakanSLA
	zona *time.Location
	jam  func() time.Time
	pub  Penerbit
	log  *slog.Logger
}

// Baru membuat Service. Nilai kosong pada Opsi diisi dengan nilai bawaan.
func Baru(db store.Penyimpanan, o Opsi) *Service {
	if o.SLA == nil {
		o.SLA = domain.KebijakanBawaan()
	}
	if o.Zona == nil {
		// WIB = UTC+7. FixedZone tidak butuh database zona waktu di server.
		o.Zona = time.FixedZone("WIB", 7*60*60)
	}
	if o.Jam == nil {
		o.Jam = time.Now
	}
	if o.Penerbit == nil {
		o.Penerbit = penerbitKosong{}
	}
	if o.Log == nil {
		o.Log = slog.New(slog.NewTextHandler(io.Discard, nil))
	}
	return &Service{db: db, sla: o.SLA, zona: o.Zona, jam: o.Jam, pub: o.Penerbit, log: o.Log}
}

// sekarang mengembalikan waktu saat ini dalam UTC, dibulatkan ke detik.
// Menyimpan semua waktu dalam UTC adalah kebiasaan baik. Konversi ke WIB
// dilakukan saat ditampilkan.
func (s *Service) sekarang() time.Time {
	return s.jam().UTC().Truncate(time.Second)
}

// ---------------------------------------------------------------------------
// TAMPILAN (view model)
// ---------------------------------------------------------------------------

// TiketTampil adalah tiket yang sudah dilengkapi informasi turunan untuk UI.
type TiketTampil struct {
	domain.Tiket                          // embedding: semua field Tiket ikut tampil
	SLA              domain.EvaluasiSLA   `json:"sla"`
	NamaRegu         string               `json:"nama_regu,omitempty"`
	TujuanBerikutnya []domain.StatusTiket `json:"tujuan_berikutnya"`
}

// Kandidat adalah regu siaga beserta jaraknya ke lokasi tiket.
type Kandidat struct {
	Regu               domain.Regu `json:"regu"`
	JarakKM            float64     `json:"jarak_km"`
	PerkiraanTibaMenit float64     `json:"perkiraan_tiba_menit"`
}

func (s *Service) tampilkan(t domain.Tiket, namaRegu map[string]string) TiketTampil {
	return TiketTampil{
		Tiket:            t,
		SLA:              s.sla.Evaluasi(t, s.sekarang()),
		NamaRegu:         namaRegu[t.ReguID],
		TujuanBerikutnya: t.Status.TujuanBerikutnya(),
	}
}

// petaNamaRegu membuat map ID regu -> nama regu untuk melengkapi tampilan.
func (s *Service) petaNamaRegu() (map[string]string, error) {
	daftar, err := s.db.DaftarRegu()
	if err != nil {
		return nil, err
	}
	peta := make(map[string]string, len(daftar))
	for _, r := range daftar {
		peta[r.ID] = r.Nama
	}
	return peta, nil
}

// ---------------------------------------------------------------------------
// TIKET
// ---------------------------------------------------------------------------

// BuatTiket memvalidasi input, membuat ID, lalu menyimpan tiket baru.
func (s *Service) BuatTiket(in domain.TiketBaru) (TiketTampil, error) {
	// Validasi dulu sebelum mengambil kunci, supaya input salah tidak
	// membuat operasi lain ikut menunggu.
	if err := in.Validasi(); err != nil {
		return TiketTampil{}, err
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	now := s.sekarang()

	// Format tanggal di Go memakai TANGGAL ACUAN: Mon Jan 2 15:04:05 2006.
	// "20060102" berarti tahun 4 digit, bulan 2 digit, tanggal 2 digit.
	awalan := "TKT-" + now.In(s.zona).Format("20060102")
	n, err := s.db.NomorBerikutnya(awalan)
	if err != nil {
		return TiketTampil{}, err
	}

	t := domain.Tiket{
		ID:          fmt.Sprintf("%s-%04d", awalan, n), // %04d = angka 4 digit, diisi nol
		Pelapor:     in.Pelapor,
		IDPelanggan: in.IDPelanggan,
		Alamat:      in.Alamat,
		Lokasi:      domain.Titik{Lat: in.Lat, Lng: in.Lng},
		Penyulang:   in.Penyulang,
		Kategori:    in.Kategori,
		Prioritas:   in.Prioritas,
		Keterangan:  in.Keterangan,
		Status:      domain.StatusBaru,
		DibuatPada:  now,
	}
	t.Catat(now, "", domain.StatusBaru, "laporan diterima, prioritas "+string(t.Prioritas))

	if err := s.db.Simpan(store.Perubahan{Tiket: []domain.Tiket{t}}); err != nil {
		return TiketTampil{}, err
	}

	hasil := s.tampilkan(t, nil)
	s.log.Info("tiket dibuat", "id", t.ID, "kategori", t.Kategori, "prioritas", t.Prioritas)
	s.pub.Terbitkan(events.TiketDibuat, hasil)
	return hasil, nil
}

// Filter untuk daftar tiket. Field kosong berarti "tidak disaring".
type Filter struct {
	Status     domain.StatusTiket
	Prioritas  domain.Prioritas
	HanyaAktif bool
}

// DaftarTiket mengembalikan tiket yang sudah diurutkan seperti antrean:
// tiket aktif di atas (paling mendesak dulu, lalu yang paling lama
// menunggu), disusul tiket yang sudah ditutup (terbaru dulu).
func (s *Service) DaftarTiket(f Filter) ([]TiketTampil, error) {
	semua, err := s.db.DaftarTiket()
	if err != nil {
		return nil, err
	}
	nama, err := s.petaNamaRegu()
	if err != nil {
		return nil, err
	}

	// "semua[:0]" memakai ulang array yang sama untuk hasil saringan.
	// Ini trik umum di Go untuk menyaring slice tanpa alokasi baru.
	tersaring := semua[:0]
	for _, t := range semua {
		if f.Status != "" && t.Status != f.Status {
			continue
		}
		if f.Prioritas != "" && t.Prioritas != f.Prioritas {
			continue
		}
		if f.HanyaAktif && !t.Status.Aktif() {
			continue
		}
		tersaring = append(tersaring, t)
	}

	sort.SliceStable(tersaring, func(i, j int) bool {
		a, b := tersaring[i], tersaring[j]
		if a.Status.Aktif() != b.Status.Aktif() {
			return a.Status.Aktif() // yang aktif di atas
		}
		if a.Status.Aktif() {
			if a.Prioritas != b.Prioritas {
				return a.Prioritas.LebihMendesak(b.Prioritas)
			}
			return a.DibuatPada.Before(b.DibuatPada) // menunggu paling lama di atas
		}
		return a.DibuatPada.After(b.DibuatPada) // tiket tutup: terbaru di atas
	})

	hasil := make([]TiketTampil, 0, len(tersaring))
	for _, t := range tersaring {
		hasil = append(hasil, s.tampilkan(t, nama))
	}
	return hasil, nil
}

// AmbilTiket mengembalikan satu tiket lengkap dengan SLA.
func (s *Service) AmbilTiket(id string) (TiketTampil, error) {
	t, err := s.db.AmbilTiket(id)
	if err != nil {
		return TiketTampil{}, err
	}
	nama, err := s.petaNamaRegu()
	if err != nil {
		return TiketTampil{}, err
	}
	return s.tampilkan(t, nama), nil
}

// ---------------------------------------------------------------------------
// PENUGASAN REGU
// ---------------------------------------------------------------------------

// KandidatRegu mengembalikan regu siaga yang diurutkan dari yang terdekat.
// maks <= 0 berarti tampilkan semua.
func (s *Service) KandidatRegu(tiketID string, maks int) ([]Kandidat, error) {
	t, err := s.db.AmbilTiket(tiketID)
	if err != nil {
		return nil, err
	}
	return s.hitungKandidat(t, maks)
}

func (s *Service) hitungKandidat(t domain.Tiket, maks int) ([]Kandidat, error) {
	daftar, err := s.db.DaftarRegu()
	if err != nil {
		return nil, err
	}
	var hasil []Kandidat
	for _, r := range daftar {
		if !r.BisaDitugaskan() {
			continue
		}
		jarak := domain.JarakKM(r.Lokasi, t.Lokasi)
		hasil = append(hasil, Kandidat{
			Regu:               r,
			JarakKM:            bulat2(jarak),
			PerkiraanTibaMenit: domain.PerkiraanWaktuTempuh(jarak).Minutes(),
		})
	}
	sort.SliceStable(hasil, func(i, j int) bool {
		if hasil[i].JarakKM != hasil[j].JarakKM {
			return hasil[i].JarakKM < hasil[j].JarakKM
		}
		return hasil[i].Regu.ID < hasil[j].Regu.ID
	})
	if maks > 0 && len(hasil) > maks {
		hasil = hasil[:maks]
	}
	return hasil, nil
}

// Tugaskan memasangkan regu ke tiket. Bila reguID kosong, regu siaga
// TERDEKAT dipilih otomatis.
func (s *Service) Tugaskan(tiketID, reguID string) (TiketTampil, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	t, err := s.db.AmbilTiket(tiketID)
	if err != nil {
		return TiketTampil{}, err
	}
	if !t.Status.BolehKe(domain.StatusDitugaskan) {
		return TiketTampil{}, fmt.Errorf("%w: tiket %s berstatus %s, hanya tiket BARU yang bisa ditugaskan",
			domain.ErrTransisiTidakValid, t.ID, t.Status)
	}

	var r domain.Regu
	var jarak float64
	if reguID == "" {
		kandidat, err := s.hitungKandidat(t, 1)
		if err != nil {
			return TiketTampil{}, err
		}
		if len(kandidat) == 0 {
			return TiketTampil{}, fmt.Errorf("%w: tidak ada regu yang siaga", domain.ErrReguTidakTersedia)
		}
		r, jarak = kandidat[0].Regu, kandidat[0].JarakKM
	} else {
		r, err = s.db.AmbilRegu(reguID)
		if err != nil {
			return TiketTampil{}, err
		}
		if !r.BisaDitugaskan() {
			return TiketTampil{}, fmt.Errorf("%w: %s sedang %s", domain.ErrReguTidakTersedia, r.Nama, r.Status)
		}
		jarak = bulat2(domain.JarakKM(r.Lokasi, t.Lokasi))
	}

	now := s.sekarang()
	t.ReguID = r.ID
	t.JarakKM = jarak
	catatan := fmt.Sprintf("ditugaskan ke %s (%.2f km, perkiraan tiba %.0f menit)",
		r.Nama, jarak, domain.PerkiraanWaktuTempuh(jarak).Minutes())
	if err := t.UbahStatus(domain.StatusDitugaskan, now, catatan); err != nil {
		return TiketTampil{}, err
	}

	r.Status = domain.ReguBertugas
	r.TiketID = t.ID

	// Tiket dan regu disimpan BERSAMAAN dalam satu Perubahan.
	if err := s.db.Simpan(store.Perubahan{Tiket: []domain.Tiket{t}, Regu: []domain.Regu{r}}); err != nil {
		return TiketTampil{}, err
	}

	hasil := s.tampilkan(t, map[string]string{r.ID: r.Nama})
	s.log.Info("tiket ditugaskan", "tiket", t.ID, "regu", r.ID, "jarak_km", jarak)
	s.pub.Terbitkan(events.TiketDiperbarui, hasil)
	s.pub.Terbitkan(events.ReguDiperbarui, r)
	return hasil, nil
}

// UbahStatus memajukan (atau membatalkan) tiket dan mengurus regunya.
func (s *Service) UbahStatus(tiketID string, ke domain.StatusTiket, catatan string) (TiketTampil, error) {
	if ke == domain.StatusDitugaskan {
		return TiketTampil{}, fmt.Errorf("%w: gunakan endpoint tugaskan untuk menugaskan regu", domain.ErrValidasi)
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	t, err := s.db.AmbilTiket(tiketID)
	if err != nil {
		return TiketTampil{}, err
	}
	reguLama := t.ReguID // simpan sebelum UbahStatus mengosongkannya

	now := s.sekarang()
	if err := t.UbahStatus(ke, now, catatan); err != nil {
		return TiketTampil{}, err
	}

	perubahan := store.Perubahan{Tiket: []domain.Tiket{t}}
	nama := map[string]string{}

	// Regu dilepas saat tiket kembali ke BARU, selesai, atau dibatalkan.
	lepas := ke == domain.StatusBaru || ke == domain.StatusSelesai || ke == domain.StatusDibatalkan
	var regu *domain.Regu
	if reguLama != "" {
		r, err := s.db.AmbilRegu(reguLama)
		if err != nil {
			return TiketTampil{}, err
		}
		nama[r.ID] = r.Nama
		if lepas {
			r.Status = domain.ReguSiaga
			r.TiketID = ""
			if ke == domain.StatusSelesai {
				// Setelah selesai, posisi terakhir regu = lokasi gangguan.
				// Ini membuat pemilihan regu berikutnya lebih realistis.
				r.Lokasi = t.Lokasi
			}
			perubahan.Regu = append(perubahan.Regu, r)
			regu = &r
		}
	}

	if err := s.db.Simpan(perubahan); err != nil {
		return TiketTampil{}, err
	}

	hasil := s.tampilkan(t, nama)
	s.log.Info("status tiket berubah", "tiket", t.ID, "ke", ke)
	s.pub.Terbitkan(events.TiketDiperbarui, hasil)
	if regu != nil {
		s.pub.Terbitkan(events.ReguDiperbarui, *regu)
	}
	return hasil, nil
}

// ---------------------------------------------------------------------------
// REGU
// ---------------------------------------------------------------------------

// DaftarRegu mengembalikan semua regu.
func (s *Service) DaftarRegu() ([]domain.Regu, error) {
	return s.db.DaftarRegu()
}

// AturStatusRegu mengubah status regu secara manual (SIAGA atau ISTIRAHAT).
func (s *Service) AturStatusRegu(id string, status domain.StatusRegu) (domain.Regu, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	r, err := s.db.AmbilRegu(id)
	if err != nil {
		return domain.Regu{}, err
	}
	if err := r.AturStatusManual(status); err != nil {
		return domain.Regu{}, err
	}
	if err := s.db.Simpan(store.Perubahan{Regu: []domain.Regu{r}}); err != nil {
		return domain.Regu{}, err
	}
	s.pub.Terbitkan(events.ReguDiperbarui, r)
	return r, nil
}

// ---------------------------------------------------------------------------
// DATA DEMO
// ---------------------------------------------------------------------------

// IsiDataDemo mengganti seluruh data dengan data fiktif dari package seed.
func (s *Service) IsiDataDemo() error {
	s.mu.Lock()
	defer s.mu.Unlock()

	tiket, regu, nomor := seed.Data(s.sekarang(), s.zona)
	if err := s.db.Reset(tiket, regu, nomor); err != nil {
		return err
	}
	s.log.Info("data demo dimuat", "tiket", len(tiket), "regu", len(regu))
	s.pub.Terbitkan(events.DataDireset, nil)
	return nil
}

// ---------------------------------------------------------------------------
// PENGAWAS SLA (goroutine latar belakang)
// ---------------------------------------------------------------------------

// PeriksaSLA memeriksa semua tiket aktif. Tiket yang baru saja melewati
// target diberi catatan di riwayat dan diumumkan lewat broker.
// Nilai kembalian = jumlah peringatan baru.
func (s *Service) PeriksaSLA() (int, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	semua, err := s.db.DaftarTiket()
	if err != nil {
		return 0, err
	}
	now := s.sekarang()
	var berubah []domain.Tiket

	for _, t := range semua {
		if !t.Status.Aktif() {
			continue
		}
		ev := s.sla.Evaluasi(t, now)
		diubah := false
		if ev.Tiba.Status == domain.SLATerlampaui && !t.PeringatanTibaTercatat {
			t.PeringatanTibaTercatat = true
			t.Catat(now, "", "", fmt.Sprintf("PERINGATAN: target tiba %.0f menit terlampaui", ev.Tiba.TargetMenit))
			diubah = true
		}
		if ev.Pulih.Status == domain.SLATerlampaui && !t.PeringatanPulihTercatat {
			t.PeringatanPulihTercatat = true
			t.Catat(now, "", "", fmt.Sprintf("PERINGATAN: target pulih %.0f menit terlampaui", ev.Pulih.TargetMenit))
			diubah = true
		}
		if diubah {
			berubah = append(berubah, t)
		}
	}

	if len(berubah) == 0 {
		return 0, nil
	}
	if err := s.db.Simpan(store.Perubahan{Tiket: berubah}); err != nil {
		return 0, err
	}
	for _, t := range berubah {
		s.log.Warn("SLA terlampaui", "tiket", t.ID, "prioritas", t.Prioritas)
		s.pub.Terbitkan(events.SLATerlampaui, s.tampilkan(t, nil))
	}
	return len(berubah), nil
}

// JalankanPengawasSLA memanggil PeriksaSLA setiap interval sampai ctx
// dibatalkan. Fungsi ini dijalankan sebagai goroutine dari main.go:
//
//	go svc.JalankanPengawasSLA(ctx, 30*time.Second)
//
// CATATAN BELAJAR GO: CONTEXT
// context.Context membawa sinyal "berhenti" ke semua goroutine. Saat
// server dimatikan (Ctrl+C), main membatalkan ctx, lalu ctx.Done() di bawah
// menjadi siap dibaca dan perulangan berakhir dengan rapi.
func (s *Service) JalankanPengawasSLA(ctx context.Context, interval time.Duration) {
	ticker := time.NewTicker(interval)
	defer ticker.Stop()

	for {
		// select menunggu SALAH SATU channel siap, mana yang lebih dulu.
		select {
		case <-ctx.Done():
			s.log.Info("pengawas SLA berhenti")
			return
		case <-ticker.C:
			if n, err := s.PeriksaSLA(); err != nil {
				s.log.Error("pemeriksaan SLA gagal", "err", err)
			} else if n > 0 {
				s.log.Info("peringatan SLA baru", "jumlah", n)
			}
		}
	}
}

func bulat2(x float64) float64 {
	return float64(int(x*100+0.5)) / 100
}
