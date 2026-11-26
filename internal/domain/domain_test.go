package domain

// CATATAN BELAJAR GO: TEST
// - Berkas test berakhiran _test.go dan hanya dikompilasi saat "go test".
// - Fungsi test berawalan Test dan menerima (t *testing.T).
// - t.Errorf mencatat kegagalan lalu lanjut; t.Fatalf mencatat lalu berhenti.
// - Pola TABLE-DRIVEN TEST: siapkan tabel kasus uji (slice of struct), lalu
//   jalankan semuanya dalam satu perulangan dengan t.Run agar tiap kasus
//   punya nama sendiri di laporan.
// Jalankan:  go test ./internal/domain -v

import (
	"errors"
	"math"
	"testing"
	"time"
)

func TestTransisiStatus(t *testing.T) {
	kasus := []struct {
		dari, ke StatusTiket
		boleh    bool
	}{
		{StatusBaru, StatusDitugaskan, true},
		{StatusBaru, StatusDibatalkan, true},
		{StatusBaru, StatusSelesai, false}, // tidak boleh melompat
		{StatusBaru, StatusPenanganan, false},
		{StatusDitugaskan, StatusPerjalanan, true},
		{StatusDitugaskan, StatusBaru, true}, // regu dilepas
		{StatusPerjalanan, StatusPenanganan, true},
		{StatusPerjalanan, StatusBaru, true},
		{StatusPenanganan, StatusSelesai, true},
		{StatusPenanganan, StatusDibatalkan, false}, // sudah di lokasi, harus diselesaikan
		{StatusSelesai, StatusBaru, false},          // status akhir
		{StatusDibatalkan, StatusBaru, false},
	}
	for _, k := range kasus {
		t.Run(string(k.dari)+"_ke_"+string(k.ke), func(t *testing.T) {
			if got := k.dari.BolehKe(k.ke); got != k.boleh {
				t.Errorf("BolehKe = %v, seharusnya %v", got, k.boleh)
			}
		})
	}
}

func TestUbahStatusMengisiWaktuDanRiwayat(t *testing.T) {
	t0 := time.Date(2026, 11, 25, 8, 0, 0, 0, time.UTC)
	tk := Tiket{ID: "T1", Status: StatusBaru, DibuatPada: t0, ReguID: "RG-01"}

	langkah := []StatusTiket{StatusDitugaskan, StatusPerjalanan, StatusPenanganan, StatusSelesai}
	for i, s := range langkah {
		if err := tk.UbahStatus(s, t0.Add(time.Duration(i+1)*time.Minute), ""); err != nil {
			t.Fatalf("UbahStatus(%s): %v", s, err)
		}
	}
	if tk.DitugaskanPada == nil || tk.TibaPada == nil || tk.SelesaiPada == nil {
		t.Fatal("cap waktu belum terisi semua")
	}
	if !tk.TibaPada.Equal(t0.Add(3 * time.Minute)) {
		t.Errorf("TibaPada = %v", tk.TibaPada)
	}
	if len(tk.Riwayat) != 4 {
		t.Errorf("riwayat = %d baris, seharusnya 4", len(tk.Riwayat))
	}
}

func TestUbahStatusDitolak(t *testing.T) {
	tk := Tiket{Status: StatusBaru}
	err := tk.UbahStatus(StatusSelesai, time.Now(), "")
	if !errors.Is(err, ErrTransisiTidakValid) {
		t.Fatalf("seharusnya ErrTransisiTidakValid, didapat %v", err)
	}
	if tk.Status != StatusBaru {
		t.Error("status tidak boleh berubah bila transisi ditolak")
	}

	err = tk.UbahStatus("NGAWUR", time.Now(), "")
	if !errors.Is(err, ErrValidasi) {
		t.Fatalf("status tidak dikenal seharusnya ErrValidasi, didapat %v", err)
	}
}

func TestKembaliKeBaruMelepasRegu(t *testing.T) {
	now := time.Now()
	tk := Tiket{Status: StatusBaru}
	tk.ReguID, tk.JarakKM = "RG-01", 2.5
	_ = tk.UbahStatus(StatusDitugaskan, now, "")
	if err := tk.UbahStatus(StatusBaru, now, "kendaraan mogok"); err != nil {
		t.Fatal(err)
	}
	if tk.ReguID != "" || tk.JarakKM != 0 || tk.DitugaskanPada != nil {
		t.Errorf("regu belum dilepas: %+v", tk)
	}
}

func TestValidasiTiketBaru(t *testing.T) {
	baik := func() TiketBaru {
		return TiketBaru{Pelapor: " Budi ", Alamat: "Jl. A", Lat: -6.9, Lng: 107.6, Kategori: KategoriKabelPutus, Penyulang: " pyl-01 "}
	}

	t.Run("input benar dirapikan dan prioritas otomatis", func(t *testing.T) {
		in := baik()
		if err := in.Validasi(); err != nil {
			t.Fatal(err)
		}
		if in.Pelapor != "Budi" || in.Penyulang != "PYL-01" {
			t.Errorf("input belum dirapikan: %+v", in)
		}
		if in.Prioritas != PrioritasTinggi {
			t.Errorf("prioritas = %s, seharusnya TINGGI untuk kabel putus", in.Prioritas)
		}
	})

	t.Run("prioritas manual dipertahankan", func(t *testing.T) {
		in := baik()
		in.Prioritas = PrioritasRendah
		_ = in.Validasi()
		if in.Prioritas != PrioritasRendah {
			t.Errorf("prioritas manual tertimpa: %s", in.Prioritas)
		}
	})

	salah := map[string]func(*TiketBaru){
		"pelapor kosong":      func(in *TiketBaru) { in.Pelapor = "  " },
		"alamat kosong":       func(in *TiketBaru) { in.Alamat = "" },
		"kategori ngawur":     func(in *TiketBaru) { in.Kategori = "GEMPA" },
		"prioritas ngawur":    func(in *TiketBaru) { in.Prioritas = "DARURAT" },
		"koordinat nol":       func(in *TiketBaru) { in.Lat, in.Lng = 0, 0 },
		"lat di luar rentang": func(in *TiketBaru) { in.Lat = 95 },
	}
	for nama, ubah := range salah {
		t.Run(nama, func(t *testing.T) {
			in := baik()
			ubah(&in)
			if err := in.Validasi(); !errors.Is(err, ErrValidasi) {
				t.Errorf("seharusnya ErrValidasi, didapat %v", err)
			}
		})
	}
}

func TestJarakKM(t *testing.T) {
	kasus := []struct {
		nama      string
		a, b      Titik
		harapan   float64
		toleransi float64
	}{
		// Satu derajat bujur di khatulistiwa kira-kira 111,19 km.
		{"satu derajat di khatulistiwa", Titik{0, 0}, Titik{0, 1}, 111.19, 0.05},
		{"titik yang sama", Titik{-6.9, 107.6}, Titik{-6.9, 107.6}, 0, 0.0001},
		// Satu derajat lintang juga kira-kira 111,19 km di mana pun.
		{"satu derajat lintang", Titik{-7, 107}, Titik{-6, 107}, 111.19, 0.05},
	}
	for _, k := range kasus {
		t.Run(k.nama, func(t *testing.T) {
			got := JarakKM(k.a, k.b)
			if math.Abs(got-k.harapan) > k.toleransi {
				t.Errorf("JarakKM = %.4f, seharusnya %.2f", got, k.harapan)
			}
		})
	}
}

func TestPerkiraanWaktuTempuh(t *testing.T) {
	// 15 km pada 30 km/jam = 30 menit.
	if got := PerkiraanWaktuTempuh(15); got != 30*time.Minute {
		t.Errorf("didapat %v, seharusnya 30m", got)
	}
}

func TestEvaluasiSLA(t *testing.T) {
	k := KebijakanBawaan() // TINGGI: tiba 30 menit, pulih 120 menit
	t0 := time.Date(2026, 11, 25, 8, 0, 0, 0, time.UTC)
	waktu := func(menit int) *time.Time { w := t0.Add(time.Duration(menit) * time.Minute); return &w }

	kasus := []struct {
		nama        string
		tiket       Tiket
		sekarang    int // menit setelah t0
		tiba, pulih StatusSLA
	}{
		{"baru masuk", Tiket{Status: StatusBaru}, 10, SLAAman, SLAAman},
		{"tepat 80 persen waspada", Tiket{Status: StatusBaru}, 24, SLAWaspada, SLAAman},
		{"lewat target tiba", Tiket{Status: StatusBaru}, 31, SLATerlampaui, SLAAman},
		{"tiba tepat waktu", Tiket{Status: StatusPenanganan, TibaPada: waktu(30)}, 100, SLATerpenuhi, SLAWaspada},
		{"selesai terlambat", Tiket{Status: StatusSelesai, TibaPada: waktu(20), SelesaiPada: waktu(150)}, 300, SLATerpenuhi, SLATerlampaui},
		{"dibatalkan", Tiket{Status: StatusDibatalkan}, 500, SLATidakBerlaku, SLATidakBerlaku},
	}
	for _, kc := range kasus {
		t.Run(kc.nama, func(t *testing.T) {
			kc.tiket.Prioritas = PrioritasTinggi
			kc.tiket.DibuatPada = t0
			ev := k.Evaluasi(kc.tiket, t0.Add(time.Duration(kc.sekarang)*time.Minute))
			if ev.Tiba.Status != kc.tiba {
				t.Errorf("tiba = %s, seharusnya %s", ev.Tiba.Status, kc.tiba)
			}
			if ev.Pulih.Status != kc.pulih {
				t.Errorf("pulih = %s, seharusnya %s", ev.Pulih.Status, kc.pulih)
			}
		})
	}
}

func TestReguAturStatusManual(t *testing.T) {
	r := Regu{ID: "RG-01", Status: ReguSiaga}
	if err := r.AturStatusManual(ReguIstirahat); err != nil || r.Status != ReguIstirahat {
		t.Fatalf("gagal istirahat: %v", err)
	}
	if err := r.AturStatusManual(ReguBertugas); !errors.Is(err, ErrValidasi) {
		t.Errorf("BERTUGAS manual seharusnya ditolak, didapat %v", err)
	}
	r = Regu{ID: "RG-02", Status: ReguBertugas, TiketID: "T1"}
	if err := r.AturStatusManual(ReguIstirahat); !errors.Is(err, ErrReguTidakTersedia) {
		t.Errorf("regu yang memegang tiket tidak boleh istirahat, didapat %v", err)
	}
}
