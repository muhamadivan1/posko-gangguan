package service

import (
	"context"
	"errors"
	"sync"
	"testing"
	"time"

	"github.com/muhamadivan1/posko-gangguan/internal/domain"
	"github.com/muhamadivan1/posko-gangguan/internal/events"
	"github.com/muhamadivan1/posko-gangguan/internal/store"
)

// jamPalsu adalah jam yang bisa kita majukan sendiri di test.
// Dengan jam palsu, test SLA tidak perlu benar-benar menunggu 30 menit.
type jamPalsu struct {
	mu sync.Mutex
	t  time.Time
}

func (j *jamPalsu) Sekarang() time.Time  { j.mu.Lock(); defer j.mu.Unlock(); return j.t }
func (j *jamPalsu) Maju(d time.Duration) { j.mu.Lock(); defer j.mu.Unlock(); j.t = j.t.Add(d) }

// penerbitCatat menyimpan semua peristiwa agar bisa diperiksa test.
type penerbitCatat struct {
	mu    sync.Mutex
	jenis []string
}

func (p *penerbitCatat) Terbitkan(jenis string, _ any) {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.jenis = append(p.jenis, jenis)
}

// siapkan adalah fungsi bantu (test helper). t.Helper() membuat pesan error
// menunjuk ke baris pemanggil, bukan ke dalam fungsi ini.
func siapkan(t *testing.T, regu ...domain.Regu) (*Service, *jamPalsu, *penerbitCatat) {
	t.Helper()
	db, _, err := store.BaruMemori("")
	if err != nil {
		t.Fatal(err)
	}
	if err := db.Reset(nil, regu, nil); err != nil {
		t.Fatal(err)
	}
	jam := &jamPalsu{t: time.Date(2026, 11, 25, 1, 0, 0, 0, time.UTC)} // 08.00 WIB
	pub := &penerbitCatat{}
	return Baru(db, Opsi{Jam: jam.Sekarang, Penerbit: pub}), jam, pub
}

// Tiga regu dengan jarak berbeda dari titik (-6.90, 107.60).
func reguUji() []domain.Regu {
	return []domain.Regu{
		{ID: "RG-JAUH", Nama: "Jauh", Lokasi: domain.Titik{Lat: -6.80, Lng: 107.60}, Status: domain.ReguSiaga},
		{ID: "RG-DEKAT", Nama: "Dekat", Lokasi: domain.Titik{Lat: -6.905, Lng: 107.60}, Status: domain.ReguSiaga},
		{ID: "RG-REHAT", Nama: "Rehat", Lokasi: domain.Titik{Lat: -6.900, Lng: 107.60}, Status: domain.ReguIstirahat},
	}
}

func tiketUji(kategori domain.Kategori) domain.TiketBaru {
	return domain.TiketBaru{Pelapor: "Uji", Alamat: "Jl. Uji", Lat: -6.90, Lng: 107.60, Kategori: kategori}
}

func TestBuatTiketMembuatIDBerurutan(t *testing.T) {
	svc, _, pub := siapkan(t)
	a, err := svc.BuatTiket(tiketUji(domain.KategoriKabelPutus))
	if err != nil {
		t.Fatal(err)
	}
	b, _ := svc.BuatTiket(tiketUji(domain.KategoriLainnya))

	if a.ID != "TKT-20261125-0001" || b.ID != "TKT-20261125-0002" {
		t.Errorf("ID = %s, %s", a.ID, b.ID)
	}
	if a.Status != domain.StatusBaru || a.Prioritas != domain.PrioritasTinggi {
		t.Errorf("tiket a = %+v", a.Tiket)
	}
	if len(pub.jenis) != 2 || pub.jenis[0] != events.TiketDibuat {
		t.Errorf("peristiwa = %v", pub.jenis)
	}
}

func TestBuatTiketInputSalah(t *testing.T) {
	svc, _, _ := siapkan(t)
	_, err := svc.BuatTiket(domain.TiketBaru{})
	if !errors.Is(err, domain.ErrValidasi) {
		t.Fatalf("seharusnya ErrValidasi, didapat %v", err)
	}
}

func TestTugaskanMemilihReguSiagaTerdekat(t *testing.T) {
	svc, _, _ := siapkan(t, reguUji()...)
	tk, _ := svc.BuatTiket(tiketUji(domain.KategoriPadamSatuRumah))

	// RG-REHAT paling dekat (jarak 0) tetapi sedang istirahat, jadi dilewati.
	kandidat, err := svc.KandidatRegu(tk.ID, 0)
	if err != nil {
		t.Fatal(err)
	}
	if len(kandidat) != 2 || kandidat[0].Regu.ID != "RG-DEKAT" {
		t.Fatalf("kandidat = %+v", kandidat)
	}

	hasil, err := svc.Tugaskan(tk.ID, "")
	if err != nil {
		t.Fatal(err)
	}
	if hasil.ReguID != "RG-DEKAT" || hasil.Status != domain.StatusDitugaskan {
		t.Errorf("hasil = %s %s", hasil.ReguID, hasil.Status)
	}
	if hasil.JarakKM < 0.5 || hasil.JarakKM > 0.6 { // 0,005 derajat lintang = sekitar 0,56 km
		t.Errorf("jarak = %v", hasil.JarakKM)
	}

	r, _ := svc.db.AmbilRegu("RG-DEKAT")
	if r.Status != domain.ReguBertugas || r.TiketID != tk.ID {
		t.Errorf("regu belum bertugas: %+v", r)
	}
}

func TestTugaskanReguTertentuYangSibukDitolak(t *testing.T) {
	svc, _, _ := siapkan(t, reguUji()...)
	a, _ := svc.BuatTiket(tiketUji(domain.KategoriLainnya))
	b, _ := svc.BuatTiket(tiketUji(domain.KategoriLainnya))

	if _, err := svc.Tugaskan(a.ID, "RG-JAUH"); err != nil {
		t.Fatal(err)
	}
	if _, err := svc.Tugaskan(b.ID, "RG-JAUH"); !errors.Is(err, domain.ErrReguTidakTersedia) {
		t.Errorf("regu sibuk seharusnya ditolak, didapat %v", err)
	}
	if _, err := svc.Tugaskan(b.ID, "RG-REHAT"); !errors.Is(err, domain.ErrReguTidakTersedia) {
		t.Errorf("regu istirahat seharusnya ditolak, didapat %v", err)
	}
	if _, err := svc.Tugaskan(a.ID, ""); !errors.Is(err, domain.ErrTransisiTidakValid) {
		t.Errorf("tiket yang sudah ditugaskan tidak boleh ditugaskan lagi, didapat %v", err)
	}
	if _, err := svc.Tugaskan("TIDAK-ADA", ""); !errors.Is(err, domain.ErrTidakDitemukan) {
		t.Errorf("seharusnya ErrTidakDitemukan, didapat %v", err)
	}
}

func TestTanpaReguSiaga(t *testing.T) {
	svc, _, _ := siapkan(t) // tidak ada regu sama sekali
	tk, _ := svc.BuatTiket(tiketUji(domain.KategoriLainnya))
	if _, err := svc.Tugaskan(tk.ID, ""); !errors.Is(err, domain.ErrReguTidakTersedia) {
		t.Errorf("seharusnya ErrReguTidakTersedia, didapat %v", err)
	}
}

// TestTugaskanBersamaanTidakDobel membuktikan bahwa kunci (mutex) di Service
// mencegah satu regu ditugaskan ke dua tiket sekaligus.
//
// 100 goroutine menugaskan 100 tiket berbeda secara BERSAMAAN, padahal hanya
// ada 1 regu siaga. Hasil yang benar: tepat 1 berhasil, 99 ditolak.
// Jalankan dengan "go test -race" agar Go juga mendeteksi data race.
func TestTugaskanBersamaanTidakDobel(t *testing.T) {
	svc, _, _ := siapkan(t, domain.Regu{ID: "RG-1", Nama: "Satu", Lokasi: domain.Titik{Lat: -6.9, Lng: 107.6}, Status: domain.ReguSiaga})

	const n = 100
	ids := make([]string, n)
	for i := range ids {
		tk, err := svc.BuatTiket(tiketUji(domain.KategoriLainnya))
		if err != nil {
			t.Fatal(err)
		}
		ids[i] = tk.ID
	}

	var wg sync.WaitGroup        // WaitGroup menunggu sekumpulan goroutine selesai
	mulai := make(chan struct{}) // "gerbang start": semua goroutine menunggu di sini
	var mu sync.Mutex
	berhasil := 0
	for _, id := range ids {
		wg.Add(1)
		go func() {
			defer wg.Done()
			<-mulai // tunggu aba-aba supaya semua berlomba di saat yang sama
			if _, err := svc.Tugaskan(id, ""); err == nil {
				mu.Lock()
				berhasil++
				mu.Unlock()
			}
		}()
	}
	close(mulai) // menutup channel = membangunkan SEMUA penerima sekaligus
	wg.Wait()

	if berhasil != 1 {
		t.Fatalf("berhasil = %d, seharusnya tepat 1", berhasil)
	}
	r, _ := svc.db.AmbilRegu("RG-1")
	if r.Status != domain.ReguBertugas || r.TiketID == "" {
		t.Fatalf("regu = %+v", r)
	}
}

func TestAlurLengkapMelepasDanMemindahkanRegu(t *testing.T) {
	svc, jam, _ := siapkan(t, reguUji()...)
	in := tiketUji(domain.KategoriKabelPutus)
	in.Lat, in.Lng = -6.95, 107.65
	tk, _ := svc.BuatTiket(in)
	if _, err := svc.Tugaskan(tk.ID, "RG-DEKAT"); err != nil {
		t.Fatal(err)
	}

	for _, ke := range []domain.StatusTiket{domain.StatusPerjalanan, domain.StatusPenanganan, domain.StatusSelesai} {
		jam.Maju(10 * time.Minute)
		if _, err := svc.UbahStatus(tk.ID, ke, ""); err != nil {
			t.Fatalf("%s: %v", ke, err)
		}
	}

	akhir, _ := svc.AmbilTiket(tk.ID)
	if akhir.SLA.Tiba.Status != domain.SLATerpenuhi || akhir.SLA.Tiba.BerjalanMenit != 20 {
		t.Errorf("SLA tiba = %+v", akhir.SLA.Tiba)
	}
	r, _ := svc.db.AmbilRegu("RG-DEKAT")
	if r.Status != domain.ReguSiaga || r.TiketID != "" {
		t.Errorf("regu belum dilepas: %+v", r)
	}
	if r.Lokasi != (domain.Titik{Lat: -6.95, Lng: 107.65}) {
		t.Errorf("lokasi regu seharusnya pindah ke lokasi tiket, didapat %+v", r.Lokasi)
	}
}

func TestUbahStatusKeDitugaskanHarusLewatTugaskan(t *testing.T) {
	svc, _, _ := siapkan(t, reguUji()...)
	tk, _ := svc.BuatTiket(tiketUji(domain.KategoriLainnya))
	if _, err := svc.UbahStatus(tk.ID, domain.StatusDitugaskan, ""); !errors.Is(err, domain.ErrValidasi) {
		t.Errorf("seharusnya ErrValidasi, didapat %v", err)
	}
}

func TestBatalkanMelepasRegu(t *testing.T) {
	svc, _, _ := siapkan(t, reguUji()...)
	tk, _ := svc.BuatTiket(tiketUji(domain.KategoriLainnya))
	_, _ = svc.Tugaskan(tk.ID, "RG-JAUH")
	if _, err := svc.UbahStatus(tk.ID, domain.StatusDibatalkan, "laporan ganda"); err != nil {
		t.Fatal(err)
	}
	r, _ := svc.db.AmbilRegu("RG-JAUH")
	if r.Status != domain.ReguSiaga {
		t.Errorf("regu = %s, seharusnya SIAGA", r.Status)
	}
	// Posisi regu TIDAK pindah karena tiket batal, bukan selesai.
	if r.Lokasi != reguUji()[0].Lokasi {
		t.Errorf("lokasi regu berubah padahal tiket batal")
	}
}

func TestDaftarTiketUrutanAntrean(t *testing.T) {
	svc, jam, _ := siapkan(t, reguUji()...)
	rendah, _ := svc.BuatTiket(tiketUji(domain.KategoriLainnya)) // RENDAH, paling lama
	jam.Maju(time.Minute)
	tinggi1, _ := svc.BuatTiket(tiketUji(domain.KategoriKabelPutus)) // TINGGI
	jam.Maju(time.Minute)
	tinggi2, _ := svc.BuatTiket(tiketUji(domain.KategoriPadamSatuArea)) // TINGGI, lebih baru
	jam.Maju(time.Minute)
	batal, _ := svc.BuatTiket(tiketUji(domain.KategoriKabelPutus))
	_, _ = svc.UbahStatus(batal.ID, domain.StatusDibatalkan, "")

	daftar, _ := svc.DaftarTiket(Filter{})
	var urut []string
	for _, d := range daftar {
		urut = append(urut, d.ID)
	}
	harapan := []string{tinggi1.ID, tinggi2.ID, rendah.ID, batal.ID}
	for i := range harapan {
		if urut[i] != harapan[i] {
			t.Fatalf("urutan = %v, seharusnya %v", urut, harapan)
		}
	}

	aktif, _ := svc.DaftarTiket(Filter{HanyaAktif: true})
	if len(aktif) != 3 {
		t.Errorf("tiket aktif = %d, seharusnya 3", len(aktif))
	}
	tinggi, _ := svc.DaftarTiket(Filter{Prioritas: domain.PrioritasTinggi})
	if len(tinggi) != 3 {
		t.Errorf("tiket TINGGI = %d, seharusnya 3", len(tinggi))
	}
}

func TestPeriksaSLAMencatatSekali(t *testing.T) {
	svc, jam, pub := siapkan(t, reguUji()...)
	tk, _ := svc.BuatTiket(tiketUji(domain.KategoriKabelPutus)) // target tiba 30 menit

	jam.Maju(29 * time.Minute)
	if n, _ := svc.PeriksaSLA(); n != 0 {
		t.Fatalf("belum lewat target, tetapi ada %d peringatan", n)
	}

	jam.Maju(2 * time.Minute)
	if n, _ := svc.PeriksaSLA(); n != 1 {
		t.Fatalf("seharusnya 1 peringatan, didapat %d", n)
	}
	// Pemeriksaan kedua tidak boleh mencatat ulang.
	if n, _ := svc.PeriksaSLA(); n != 0 {
		t.Fatalf("peringatan tercatat dua kali")
	}

	akhir, _ := svc.AmbilTiket(tk.ID)
	terakhir := akhir.Riwayat[len(akhir.Riwayat)-1]
	if terakhir.Catatan != "PERINGATAN: target tiba 30 menit terlampaui" {
		t.Errorf("catatan = %q", terakhir.Catatan)
	}

	ada := false
	for _, j := range pub.jenis {
		if j == events.SLATerlampaui {
			ada = true
		}
	}
	if !ada {
		t.Error("peristiwa sla.terlampaui tidak diterbitkan")
	}
}

func TestJalankanPengawasSLABerhentiSaatContextBatal(t *testing.T) {
	svc, _, _ := siapkan(t)
	ctx, batal := context.WithCancel(context.Background())
	selesai := make(chan struct{})
	go func() {
		svc.JalankanPengawasSLA(ctx, time.Millisecond)
		close(selesai)
	}()
	time.Sleep(5 * time.Millisecond)
	batal()

	select {
	case <-selesai:
	case <-time.After(time.Second):
		t.Fatal("pengawas SLA tidak berhenti setelah context dibatalkan")
	}
}

func TestRingkasan(t *testing.T) {
	svc, jam, _ := siapkan(t, reguUji()...)
	a, _ := svc.BuatTiket(tiketUji(domain.KategoriKabelPutus)) // TINGGI: tiba 30, pulih 120
	_, _ = svc.BuatTiket(tiketUji(domain.KategoriLainnya))     // RENDAH, tetap BARU

	_, _ = svc.Tugaskan(a.ID, "")
	_, _ = svc.UbahStatus(a.ID, domain.StatusPerjalanan, "")
	jam.Maju(20 * time.Minute)
	_, _ = svc.UbahStatus(a.ID, domain.StatusPenanganan, "")
	jam.Maju(30 * time.Minute)
	_, _ = svc.UbahStatus(a.ID, domain.StatusSelesai, "")

	r, err := svc.Ringkasan()
	if err != nil {
		t.Fatal(err)
	}
	if r.TiketAktif != 1 || r.TiketPerStatus[domain.StatusSelesai] != 1 || r.TiketPerStatus[domain.StatusBaru] != 1 {
		t.Errorf("hitungan status salah: %+v", r.TiketPerStatus)
	}
	if r.RataRataTibaMenit != 20 || r.PersenTibaTepat != 100 {
		t.Errorf("tiba = %v menit, %v%%", r.RataRataTibaMenit, r.PersenTibaTepat)
	}
	if r.RataRataPulihMenit != 50 || r.PersenPulihTepat != 100 {
		t.Errorf("pulih = %v menit, %v%%", r.RataRataPulihMenit, r.PersenPulihTepat)
	}
	if r.ReguPerStatus[domain.ReguSiaga] != 2 || r.ReguPerStatus[domain.ReguIstirahat] != 1 {
		t.Errorf("regu = %+v", r.ReguPerStatus)
	}
	// Tiket RENDAH sudah 50 menit dari target 120: masih aman.
	if r.AktifWaspada != 0 || r.AktifTerlampaui != 0 {
		t.Errorf("waspada=%d terlampaui=%d", r.AktifWaspada, r.AktifTerlampaui)
	}
}

func TestIsiDataDemoKonsisten(t *testing.T) {
	svc, _, _ := siapkan(t)
	if err := svc.IsiDataDemo(); err != nil {
		t.Fatal(err)
	}
	tiket, _ := svc.db.DaftarTiket()
	regu, _ := svc.db.DaftarRegu()
	if len(tiket) != 7 || len(regu) != 6 {
		t.Fatalf("tiket=%d regu=%d", len(tiket), len(regu))
	}
	// Setiap regu BERTUGAS harus menunjuk tiket aktif yang menunjuk balik ke regu itu.
	for _, r := range regu {
		if r.Status != domain.ReguBertugas {
			continue
		}
		tk, err := svc.db.AmbilTiket(r.TiketID)
		if err != nil || !tk.Status.Aktif() || tk.ReguID != r.ID {
			t.Errorf("regu %s tidak konsisten dengan tiket %s", r.ID, r.TiketID)
		}
	}
	// Tiket baru setelah data demo tidak boleh bentrok ID.
	baru, err := svc.BuatTiket(tiketUji(domain.KategoriLainnya))
	if err != nil {
		t.Fatal(err)
	}
	if baru.ID != "TKT-20261125-0008" {
		t.Errorf("ID tiket baru = %s, seharusnya melanjutkan nomor demo", baru.ID)
	}
}
