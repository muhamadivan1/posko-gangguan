package store

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"sync"

	"github.com/muhamadivan1/posko-gangguan/internal/domain"
)

// Memori menyimpan data di memori (map) dan, bila Path diisi, menyalinnya
// ke berkas JSON setiap kali ada perubahan. Saat aplikasi dinyalakan ulang,
// data dibaca kembali dari berkas tersebut.
//
// Untuk skala demo dan portofolio, cara ini cukup. Untuk produksi, ganti
// dengan database (PostgreSQL) dengan membuat tipe baru yang memenuhi
// interface Penyimpanan.
type Memori struct {
	// sync.RWMutex adalah KUNCI untuk mengamankan data yang diakses banyak
	// goroutine sekaligus. Server HTTP Go menjalankan setiap request di
	// goroutine terpisah, jadi map ini bisa dibaca dan ditulis bersamaan.
	//   - RLock/RUnlock : banyak pembaca boleh masuk bersamaan.
	//   - Lock/Unlock   : hanya satu penulis, pembaca lain menunggu.
	// Tanpa kunci, map di Go bisa membuat program panic
	// ("concurrent map writes").
	mu sync.RWMutex

	tiket map[string]domain.Tiket
	regu  map[string]domain.Regu
	nomor map[string]int

	path string // lokasi berkas JSON, kosong = tidak disimpan ke disk
}

// Pastikan pada waktu kompilasi bahwa *Memori memenuhi interface Penyimpanan.
// Bila ada method yang kurang, program gagal di-compile dengan pesan jelas.
var _ Penyimpanan = (*Memori)(nil)

// snapshotTiket menyimpan juga field yang disembunyikan dari JSON API
// (penanda peringatan SLA), supaya tidak hilang saat aplikasi restart.
//
// Menulis "domain.Tiket" tanpa nama field disebut EMBEDDING. Semua field
// Tiket ikut "naik" ke snapshotTiket, termasuk saat diubah ke JSON.
type snapshotTiket struct {
	domain.Tiket
	PeringatanTiba  bool `json:"peringatan_tiba"`
	PeringatanPulih bool `json:"peringatan_pulih"`
}

// berkas adalah format sesungguhnya yang ditulis ke disk.
type berkas struct {
	Versi int             `json:"versi"`
	Tiket []snapshotTiket `json:"tiket"`
	Regu  []domain.Regu   `json:"regu"`
	Nomor map[string]int  `json:"nomor"`
}

// BaruMemori membuat penyimpanan baru. Nilai kembalian kedua (terisi)
// bernilai true bila data lama berhasil dibaca dari berkas, sehingga pemanggil
// tahu apakah perlu mengisi data contoh (seed).
//
// Konvensi Go: fungsi pembuat biasanya bernama New... atau Baru...
// dan mengembalikan pointer (*Memori) agar semua pemakai berbagi satu objek.
func BaruMemori(path string) (m *Memori, terisi bool, err error) {
	m = &Memori{
		tiket: make(map[string]domain.Tiket), // make() membuat map kosong siap pakai
		regu:  make(map[string]domain.Regu),
		nomor: make(map[string]int),
		path:  path,
	}
	if path == "" {
		return m, false, nil
	}

	data, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		return m, false, nil // berkas belum ada: wajar saat pertama kali jalan
	}
	if err != nil {
		return nil, false, fmt.Errorf("membaca %s: %w", path, err)
	}

	var b berkas
	if err := json.Unmarshal(data, &b); err != nil {
		return nil, false, fmt.Errorf("berkas %s rusak: %w", path, err)
	}
	for _, st := range b.Tiket {
		t := st.Tiket
		t.PeringatanTibaTercatat = st.PeringatanTiba
		t.PeringatanPulihTercatat = st.PeringatanPulih
		m.tiket[t.ID] = t
	}
	for _, r := range b.Regu {
		m.regu[r.ID] = r
	}
	for k, v := range b.Nomor {
		m.nomor[k] = v
	}
	return m, len(m.regu) > 0, nil
}

// AmbilTiket mengembalikan satu tiket berdasarkan ID.
func (m *Memori) AmbilTiket(id string) (domain.Tiket, error) {
	m.mu.RLock()
	// "defer" menjadwalkan pemanggilan fungsi saat fungsi ini selesai,
	// apa pun jalur keluarnya. Ini cara aman agar kunci selalu dilepas.
	defer m.mu.RUnlock()

	t, ok := m.tiket[id]
	if !ok {
		return domain.Tiket{}, fmt.Errorf("tiket %s: %w", id, domain.ErrTidakDitemukan)
	}
	return salinTiket(t), nil
}

// DaftarTiket mengembalikan semua tiket, diurutkan berdasarkan ID.
func (m *Memori) DaftarTiket() ([]domain.Tiket, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()

	// make([]T, 0, n) membuat slice kosong dengan kapasitas n agar append
	// tidak perlu berkali-kali mengalokasi memori baru.
	hasil := make([]domain.Tiket, 0, len(m.tiket))
	for _, t := range m.tiket {
		hasil = append(hasil, salinTiket(t))
	}
	// Urutan iterasi map di Go SENGAJA diacak. Karena itu kita urutkan
	// supaya hasil API selalu konsisten.
	sort.Slice(hasil, func(i, j int) bool { return hasil[i].ID < hasil[j].ID })
	return hasil, nil
}

// AmbilRegu mengembalikan satu regu berdasarkan ID.
func (m *Memori) AmbilRegu(id string) (domain.Regu, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()

	r, ok := m.regu[id]
	if !ok {
		return domain.Regu{}, fmt.Errorf("regu %s: %w", id, domain.ErrTidakDitemukan)
	}
	return salinRegu(r), nil
}

// DaftarRegu mengembalikan semua regu, diurutkan berdasarkan ID.
func (m *Memori) DaftarRegu() ([]domain.Regu, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()

	hasil := make([]domain.Regu, 0, len(m.regu))
	for _, r := range m.regu {
		hasil = append(hasil, salinRegu(r))
	}
	sort.Slice(hasil, func(i, j int) bool { return hasil[i].ID < hasil[j].ID })
	return hasil, nil
}

// Simpan menyimpan semua perubahan lalu menulis berkas satu kali.
// Bila penulisan berkas gagal, data di memori dikembalikan seperti semula
// (rollback) agar memori dan disk tetap sama.
func (m *Memori) Simpan(p Perubahan) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	// Simpan nilai lama untuk rollback.
	lamaTiket := make(map[string]*domain.Tiket)
	lamaRegu := make(map[string]*domain.Regu)
	for _, t := range p.Tiket {
		if v, ok := m.tiket[t.ID]; ok {
			lamaTiket[t.ID] = &v
		} else {
			lamaTiket[t.ID] = nil // nil = sebelumnya belum ada
		}
		m.tiket[t.ID] = salinTiket(t)
	}
	for _, r := range p.Regu {
		if v, ok := m.regu[r.ID]; ok {
			lamaRegu[r.ID] = &v
		} else {
			lamaRegu[r.ID] = nil
		}
		m.regu[r.ID] = salinRegu(r)
	}

	if err := m.tulisBerkas(); err != nil {
		for id, v := range lamaTiket {
			if v == nil {
				delete(m.tiket, id)
			} else {
				m.tiket[id] = *v
			}
		}
		for id, v := range lamaRegu {
			if v == nil {
				delete(m.regu, id)
			} else {
				m.regu[id] = *v
			}
		}
		return err
	}
	return nil
}

// NomorBerikutnya menaikkan dan mengembalikan nomor urut untuk sebuah kunci.
func (m *Memori) NomorBerikutnya(kunci string) (int, error) {
	m.mu.Lock()
	defer m.mu.Unlock()

	m.nomor[kunci]++ // map int yang belum ada kuncinya bernilai 0
	n := m.nomor[kunci]
	if err := m.tulisBerkas(); err != nil {
		m.nomor[kunci]--
		return 0, err
	}
	return n, nil
}

// Reset mengganti semua isi penyimpanan.
func (m *Memori) Reset(tiket []domain.Tiket, regu []domain.Regu, nomor map[string]int) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	m.tiket = make(map[string]domain.Tiket)
	m.regu = make(map[string]domain.Regu)
	m.nomor = make(map[string]int)
	for _, t := range tiket {
		m.tiket[t.ID] = salinTiket(t)
	}
	for _, r := range regu {
		m.regu[r.ID] = salinRegu(r)
	}
	for k, v := range nomor {
		m.nomor[k] = v
	}
	return m.tulisBerkas()
}

// tulisBerkas menulis seluruh data ke disk secara ATOMIK.
// Pemanggil WAJIB sudah memegang m.mu.Lock().
//
// Teknik atomik: tulis ke berkas sementara, paksa ke disk (Sync), lalu
// ganti nama (Rename) ke nama aslinya. Rename di sistem berkas yang sama
// bersifat atomik, jadi berkas tidak akan pernah setengah tertulis walau
// listrik mati di tengah proses.
func (m *Memori) tulisBerkas() error {
	if m.path == "" {
		return nil
	}

	b := berkas{Versi: 1, Nomor: m.nomor}
	for _, t := range m.tiket {
		b.Tiket = append(b.Tiket, snapshotTiket{
			Tiket:           t,
			PeringatanTiba:  t.PeringatanTibaTercatat,
			PeringatanPulih: t.PeringatanPulihTercatat,
		})
	}
	for _, r := range m.regu {
		b.Regu = append(b.Regu, r)
	}
	sort.Slice(b.Tiket, func(i, j int) bool { return b.Tiket[i].ID < b.Tiket[j].ID })
	sort.Slice(b.Regu, func(i, j int) bool { return b.Regu[i].ID < b.Regu[j].ID })

	data, err := json.MarshalIndent(b, "", "  ")
	if err != nil {
		return fmt.Errorf("mengubah data ke JSON: %w", err)
	}

	dir := filepath.Dir(m.path)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return fmt.Errorf("membuat folder %s: %w", dir, err)
	}

	tmp, err := os.CreateTemp(dir, ".posko-*.tmp")
	if err != nil {
		return fmt.Errorf("membuat berkas sementara: %w", err)
	}
	// Bila terjadi error di tengah jalan, hapus berkas sementara.
	// Setelah Rename berhasil, os.Remove ini gagal diam-diam (tidak masalah).
	defer os.Remove(tmp.Name())

	if _, err := tmp.Write(data); err != nil {
		tmp.Close()
		return fmt.Errorf("menulis berkas sementara: %w", err)
	}
	if err := tmp.Sync(); err != nil {
		tmp.Close()
		return fmt.Errorf("sync berkas: %w", err)
	}
	if err := tmp.Close(); err != nil {
		return fmt.Errorf("menutup berkas: %w", err)
	}
	if err := os.Rename(tmp.Name(), m.path); err != nil {
		return fmt.Errorf("mengganti berkas data: %w", err)
	}
	return nil
}
