package domain

import (
	"fmt"
	"strings"
	"time"
)

// ---------------------------------------------------------------------------
// TIPE BENTUKAN (named type)
// ---------------------------------------------------------------------------
//
// "type Kategori string" membuat tipe baru yang isinya string, tetapi bagi
// compiler Go tipe ini BERBEDA dari string biasa. Manfaatnya: fungsi yang
// meminta Kategori tidak bisa tidak sengaja diberi Prioritas. Kita juga bisa
// menempelkan method (fungsi milik tipe) seperti Valid() di bawah.

// Kategori adalah jenis gangguan yang dilaporkan pelanggan.
type Kategori string

// Blok "const ( ... )" mendefinisikan beberapa konstanta sekaligus.
// Go tidak punya kata kunci "enum", jadi pola konstanta bertipe seperti ini
// adalah cara umum untuk membuat daftar nilai yang diizinkan.
const (
	KategoriPadamSatuRumah      Kategori = "PADAM_SATU_RUMAH"
	KategoriPadamSatuArea       Kategori = "PADAM_SATU_AREA"
	KategoriKabelPutus          Kategori = "KABEL_PUTUS"
	KategoriTiangMiring         Kategori = "TIANG_MIRING"
	KategoriTeganganTidakNormal Kategori = "TEGANGAN_TIDAK_NORMAL"
	KategoriLainnya             Kategori = "LAINNYA"
)

// SemuaKategori dipakai untuk validasi dan untuk mengisi pilihan di UI.
// "[]Kategori{...}" adalah slice literal: daftar yang panjangnya bisa berubah.
var SemuaKategori = []Kategori{
	KategoriPadamSatuRumah,
	KategoriPadamSatuArea,
	KategoriKabelPutus,
	KategoriTiangMiring,
	KategoriTeganganTidakNormal,
	KategoriLainnya,
}

// Valid adalah METHOD milik tipe Kategori.
// Bagian "(k Kategori)" sebelum nama fungsi disebut "receiver". Di dalam
// method, k berperan seperti "this" atau "self" di bahasa lain.
func (k Kategori) Valid() bool {
	// "for _, x := range slice" adalah cara mengulang isi slice.
	// Tanda _ (blank identifier) berarti "indeks tidak dipakai".
	for _, ada := range SemuaKategori {
		if k == ada {
			return true
		}
	}
	return false
}

// Prioritas menentukan seberapa cepat tiket harus ditangani.
type Prioritas string

const (
	PrioritasTinggi Prioritas = "TINGGI"
	PrioritasSedang Prioritas = "SEDANG"
	PrioritasRendah Prioritas = "RENDAH"
)

// Valid memeriksa apakah nilai prioritas dikenal.
func (p Prioritas) Valid() bool {
	// "switch" di Go tidak perlu "break". Satu case bisa berisi beberapa nilai.
	switch p {
	case PrioritasTinggi, PrioritasSedang, PrioritasRendah:
		return true
	}
	return false
}

// bobot dipakai untuk mengurutkan antrean: angka kecil = lebih mendesak.
// Huruf kecil di awal nama berarti method ini PRIVATE (hanya bisa dipakai
// di dalam package domain). Huruf besar di awal berarti PUBLIC (exported).
func (p Prioritas) bobot() int {
	switch p {
	case PrioritasTinggi:
		return 0
	case PrioritasSedang:
		return 1
	default:
		return 2
	}
}

// LebihMendesak mengembalikan true bila p lebih mendesak daripada lain.
func (p Prioritas) LebihMendesak(lain Prioritas) bool {
	return p.bobot() < lain.bobot()
}

// PrioritasBawaan menentukan prioritas otomatis dari kategori.
//
// ATURAN INI ADALAH ASUMSI DEMO, bukan aturan resmi PLN. Logikanya:
// kabel putus membahayakan keselamatan warga dan padam satu area berdampak
// ke banyak pelanggan, jadi keduanya TINGGI.
func PrioritasBawaan(k Kategori) Prioritas {
	switch k {
	case KategoriKabelPutus, KategoriPadamSatuArea:
		return PrioritasTinggi
	case KategoriTiangMiring, KategoriTeganganTidakNormal:
		return PrioritasSedang
	default:
		return PrioritasRendah
	}
}

// ---------------------------------------------------------------------------
// STATUS TIKET DAN MESIN STATUS (state machine)
// ---------------------------------------------------------------------------

// StatusTiket adalah posisi tiket dalam alur penanganan.
type StatusTiket string

const (
	StatusBaru       StatusTiket = "BARU"       // laporan masuk, belum ada regu
	StatusDitugaskan StatusTiket = "DITUGASKAN" // regu sudah dipilih
	StatusPerjalanan StatusTiket = "PERJALANAN" // regu berangkat ke lokasi
	StatusPenanganan StatusTiket = "PENANGANAN" // regu tiba dan mulai bekerja
	StatusSelesai    StatusTiket = "SELESAI"    // listrik pulih / masalah beres
	StatusDibatalkan StatusTiket = "DIBATALKAN" // laporan ganda, salah lapor, dsb.
)

// transisiSah adalah peta (map) dari status asal ke daftar status tujuan
// yang diizinkan. map[K]V di Go mirip dictionary di Python.
//
// Dengan menaruh aturan di satu tempat, kita tidak perlu menyebar "if" di
// banyak fungsi. Gambar diagramnya ada di docs/UML.md (State Diagram).
var transisiSah = map[StatusTiket][]StatusTiket{
	StatusBaru:       {StatusDitugaskan, StatusDibatalkan},
	StatusDitugaskan: {StatusPerjalanan, StatusBaru, StatusDibatalkan},
	StatusPerjalanan: {StatusPenanganan, StatusBaru, StatusDibatalkan},
	StatusPenanganan: {StatusSelesai},
	StatusSelesai:    {}, // status akhir: tidak bisa ke mana-mana
	StatusDibatalkan: {}, // status akhir
}

// Valid memeriksa apakah status dikenal.
func (s StatusTiket) Valid() bool {
	// Membaca map memakai dua nilai: "nilai, ok := m[kunci]".
	// ok bernilai false bila kunci tidak ada di map.
	_, ok := transisiSah[s]
	return ok
}

// Aktif berarti tiket masih perlu dikerjakan (belum selesai/batal).
func (s StatusTiket) Aktif() bool {
	return s != StatusSelesai && s != StatusDibatalkan
}

// BolehKe memeriksa apakah perpindahan dari s ke tujuan diizinkan.
func (s StatusTiket) BolehKe(tujuan StatusTiket) bool {
	for _, t := range transisiSah[s] {
		if t == tujuan {
			return true
		}
	}
	return false
}

// TujuanBerikutnya mengembalikan daftar status yang boleh dituju dari s.
// UI memakainya untuk menampilkan tombol yang relevan saja.
func (s StatusTiket) TujuanBerikutnya() []StatusTiket {
	// Kita kembalikan SALINAN agar pemanggil tidak bisa mengubah isi map asli.
	// append(nil, x...) adalah idiom singkat untuk menyalin slice.
	return append([]StatusTiket(nil), transisiSah[s]...)
}

// ---------------------------------------------------------------------------
// STRUCT TIKET
// ---------------------------------------------------------------------------

// Kejadian adalah satu baris riwayat (audit trail) pada tiket.
//
// Tulisan `json:"waktu"` disebut STRUCT TAG. Paket encoding/json membacanya
// untuk menentukan nama field saat struct diubah ke JSON.
type Kejadian struct {
	Waktu   time.Time   `json:"waktu"`
	Dari    StatusTiket `json:"dari,omitempty"` // omitempty: field dilewati bila kosong
	Ke      StatusTiket `json:"ke,omitempty"`
	Catatan string      `json:"catatan"`
}

// Tiket adalah laporan gangguan dari pelanggan beserta progres penanganannya.
//
// Struct adalah kumpulan field (mirip class tanpa pewarisan). Go tidak
// punya inheritance. Perilaku ditambahkan lewat method.
type Tiket struct {
	ID          string    `json:"id"`
	Pelapor     string    `json:"pelapor"`
	IDPelanggan string    `json:"id_pelanggan,omitempty"`
	Alamat      string    `json:"alamat"`
	Lokasi      Titik     `json:"lokasi"`
	Penyulang   string    `json:"penyulang,omitempty"`
	Kategori    Kategori  `json:"kategori"`
	Prioritas   Prioritas `json:"prioritas"`
	Keterangan  string    `json:"keterangan,omitempty"`

	Status  StatusTiket `json:"status"`
	ReguID  string      `json:"regu_id,omitempty"`
	JarakKM float64     `json:"jarak_km,omitempty"` // jarak regu ke lokasi saat ditugaskan

	DibuatPada time.Time `json:"dibuat_pada"`
	// *time.Time adalah POINTER ke time.Time. Pointer bisa bernilai nil,
	// jadi cocok untuk waktu yang "belum terjadi". Di JSON, nil menjadi null.
	DitugaskanPada *time.Time `json:"ditugaskan_pada"`
	TibaPada       *time.Time `json:"tiba_pada"`
	SelesaiPada    *time.Time `json:"selesai_pada"`

	// Penanda agar peringatan SLA hanya dicatat sekali per tiket.
	PeringatanTibaTercatat  bool `json:"-"` // tag "-" = jangan tampil di JSON API
	PeringatanPulihTercatat bool `json:"-"`

	Riwayat []Kejadian `json:"riwayat"`
}

// TiketBaru adalah data masukan untuk membuat tiket (dari form atau API).
// Memisahkan "data masukan" dari "entitas" adalah kebiasaan baik: pengguna
// tidak bisa mengisi sendiri field seperti Status atau DibuatPada.
type TiketBaru struct {
	Pelapor     string    `json:"pelapor"`
	IDPelanggan string    `json:"id_pelanggan"`
	Alamat      string    `json:"alamat"`
	Lat         float64   `json:"lat"`
	Lng         float64   `json:"lng"`
	Penyulang   string    `json:"penyulang"`
	Kategori    Kategori  `json:"kategori"`
	Prioritas   Prioritas `json:"prioritas"` // boleh kosong, nanti diisi otomatis
	Keterangan  string    `json:"keterangan"`
}

// Validasi memeriksa input dan mengumpulkan SEMUA kesalahan sekaligus,
// supaya pengguna tidak perlu bolak-balik memperbaiki satu per satu.
//
// Receiver di sini berupa pointer (*TiketBaru) karena method ini juga
// MERAPIKAN isi field (TrimSpace, mengisi prioritas). Receiver pointer
// memungkinkan method mengubah struct aslinya. Receiver nilai (tanpa *)
// hanya bekerja pada salinan.
func (in *TiketBaru) Validasi() error {
	in.Pelapor = strings.TrimSpace(in.Pelapor)
	in.Alamat = strings.TrimSpace(in.Alamat)
	in.Penyulang = strings.ToUpper(strings.TrimSpace(in.Penyulang))
	in.Keterangan = strings.TrimSpace(in.Keterangan)

	var salah []string // slice kosong (nil) yang akan diisi dengan append

	if in.Pelapor == "" {
		salah = append(salah, "pelapor wajib diisi")
	}
	if in.Alamat == "" {
		salah = append(salah, "alamat wajib diisi")
	}
	if !in.Kategori.Valid() {
		salah = append(salah, fmt.Sprintf("kategori %q tidak dikenal", in.Kategori))
	}
	if in.Prioritas != "" && !in.Prioritas.Valid() {
		salah = append(salah, fmt.Sprintf("prioritas %q tidak dikenal", in.Prioritas))
	}
	if err := (Titik{Lat: in.Lat, Lng: in.Lng}).Validasi(); err != nil {
		salah = append(salah, err.Error())
	}
	if len(in.Keterangan) > 500 {
		salah = append(salah, "keterangan maksimal 500 karakter")
	}

	if len(salah) > 0 {
		// %w "membungkus" ErrValidasi di dalam pesan baru. Pemanggil tetap bisa
		// mengenalinya dengan errors.Is(err, ErrValidasi).
		return fmt.Errorf("%w: %s", ErrValidasi, strings.Join(salah, "; "))
	}

	if in.Prioritas == "" {
		in.Prioritas = PrioritasBawaan(in.Kategori)
	}
	return nil
}

// Catat menambah satu baris riwayat. Method ini exported (huruf besar)
// karena package service juga perlu menambah catatan, misalnya peringatan SLA.
func (t *Tiket) Catat(waktu time.Time, dari, ke StatusTiket, catatan string) {
	t.Riwayat = append(t.Riwayat, Kejadian{Waktu: waktu, Dari: dari, Ke: ke, Catatan: catatan})
}

// UbahStatus memindahkan tiket ke status baru bila aturan mengizinkan,
// sekaligus mengisi cap waktu yang sesuai dan mencatat riwayat.
func (t *Tiket) UbahStatus(ke StatusTiket, waktu time.Time, catatan string) error {
	if !ke.Valid() {
		return fmt.Errorf("%w: status %q tidak dikenal", ErrValidasi, ke)
	}
	if !t.Status.BolehKe(ke) {
		return fmt.Errorf("%w: dari %s ke %s", ErrTransisiTidakValid, t.Status, ke)
	}

	dari := t.Status
	t.Status = ke

	// Isi cap waktu sesuai status tujuan.
	// &waktu mengambil ALAMAT variabel waktu (menjadi pointer *time.Time).
	switch ke {
	case StatusDitugaskan:
		t.DitugaskanPada = &waktu
	case StatusPenanganan:
		t.TibaPada = &waktu
	case StatusSelesai:
		t.SelesaiPada = &waktu
	case StatusBaru:
		// Regu dilepas (misalnya kendaraan mogok). Tiket kembali ke antrean.
		t.ReguID = ""
		t.JarakKM = 0
		t.DitugaskanPada = nil
	}

	if catatan == "" {
		catatan = "status diubah"
	}
	t.Catat(waktu, dari, ke, catatan)
	return nil
}
