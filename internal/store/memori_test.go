package store

import (
	"errors"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/muhamadivan1/posko-gangguan/internal/domain"
)

func TestSimpanDanBacaUlangDariBerkas(t *testing.T) {
	// t.TempDir() membuat folder sementara yang otomatis dihapus setelah test.
	path := filepath.Join(t.TempDir(), "data", "posko.json")

	m, terisi, err := BaruMemori(path)
	if err != nil || terisi {
		t.Fatalf("awal: terisi=%v err=%v", terisi, err)
	}

	now := time.Date(2026, 11, 25, 1, 0, 0, 0, time.UTC)
	tk := domain.Tiket{ID: "T1", Status: domain.StatusBaru, DibuatPada: now, PeringatanTibaTercatat: true}
	tk.Catat(now, "", domain.StatusBaru, "masuk")
	rg := domain.Regu{ID: "R1", Nama: "Satu", Status: domain.ReguSiaga, Anggota: []string{"A"}}

	if err := m.Simpan(Perubahan{Tiket: []domain.Tiket{tk}, Regu: []domain.Regu{rg}}); err != nil {
		t.Fatal(err)
	}
	if n, _ := m.NomorBerikutnya("TKT"); n != 1 {
		t.Fatalf("nomor = %d", n)
	}

	// Buka ulang dari berkas yang sama, seolah aplikasi di-restart.
	m2, terisi, err := BaruMemori(path)
	if err != nil || !terisi {
		t.Fatalf("buka ulang: terisi=%v err=%v", terisi, err)
	}
	got, err := m2.AmbilTiket("T1")
	if err != nil {
		t.Fatal(err)
	}
	if !got.DibuatPada.Equal(now) || len(got.Riwayat) != 1 {
		t.Errorf("tiket berubah setelah dibaca ulang: %+v", got)
	}
	if !got.PeringatanTibaTercatat {
		t.Error("penanda peringatan SLA hilang setelah restart")
	}
	if n, _ := m2.NomorBerikutnya("TKT"); n != 2 {
		t.Errorf("nomor setelah restart = %d, seharusnya 2", n)
	}

	// Tidak boleh ada berkas sementara yang tertinggal.
	sisa, _ := filepath.Glob(filepath.Join(filepath.Dir(path), ".posko-*.tmp"))
	if len(sisa) != 0 {
		t.Errorf("berkas sementara tertinggal: %v", sisa)
	}
}

func TestBerkasRusakDilaporkan(t *testing.T) {
	path := filepath.Join(t.TempDir(), "rusak.json")
	_ = os.WriteFile(path, []byte("{ini bukan json"), 0o644)
	if _, _, err := BaruMemori(path); err == nil {
		t.Fatal("berkas rusak seharusnya menghasilkan error")
	}
}

func TestTidakDitemukan(t *testing.T) {
	m, _, _ := BaruMemori("")
	if _, err := m.AmbilTiket("X"); !errors.Is(err, domain.ErrTidakDitemukan) {
		t.Errorf("tiket: %v", err)
	}
	if _, err := m.AmbilRegu("X"); !errors.Is(err, domain.ErrTidakDitemukan) {
		t.Errorf("regu: %v", err)
	}
}

// TestSalinanTerpisah memastikan data yang dikembalikan adalah salinan.
// Mengubah hasil AmbilTiket tidak boleh mengubah isi penyimpanan.
func TestSalinanTerpisah(t *testing.T) {
	m, _, _ := BaruMemori("")
	tk := domain.Tiket{ID: "T1"}
	tk.Catat(time.Now(), "", domain.StatusBaru, "asli")
	_ = m.Simpan(Perubahan{Tiket: []domain.Tiket{tk}})

	a, _ := m.AmbilTiket("T1")
	a.Riwayat[0].Catatan = "diubah dari luar"
	a.Status = domain.StatusSelesai

	b, _ := m.AmbilTiket("T1")
	if b.Riwayat[0].Catatan != "asli" || b.Status != "" {
		t.Errorf("isi penyimpanan ikut berubah: %+v", b)
	}
}

func TestGagalTulisDikembalikan(t *testing.T) {
	// Path menunjuk ke dalam sebuah BERKAS (bukan folder), jadi MkdirAll gagal.
	dir := t.TempDir()
	berkasBiasa := filepath.Join(dir, "bukan-folder")
	_ = os.WriteFile(berkasBiasa, []byte("x"), 0o644)
	m := &Memori{
		tiket: map[string]domain.Tiket{}, regu: map[string]domain.Regu{}, nomor: map[string]int{},
		path: filepath.Join(berkasBiasa, "posko.json"),
	}

	err := m.Simpan(Perubahan{Tiket: []domain.Tiket{{ID: "T1"}}})
	if err == nil {
		t.Fatal("seharusnya gagal menulis")
	}
	if _, err := m.AmbilTiket("T1"); !errors.Is(err, domain.ErrTidakDitemukan) {
		t.Error("data di memori seharusnya dikembalikan (rollback) setelah gagal tulis")
	}
}
