// Package seed menyediakan DATA FIKTIF untuk demo.
//
// Semua nama orang, nomor pelanggan, alamat, posko, dan penyulang di sini
// adalah karangan. Koordinat sengaja diletakkan di sekitar Kota Bandung agar
// peta terlihat wajar, tetapi tidak mewakili aset PLN mana pun.
package seed

import (
	"fmt"
	"time"

	"github.com/muhamadivan1/posko-gangguan/internal/domain"
)

// Posisi posko fiktif.
var (
	poskoUtara  = domain.Titik{Lat: -6.8735, Lng: 107.6050}
	poskoTengah = domain.Titik{Lat: -6.9175, Lng: 107.6191}
	poskoTimur  = domain.Titik{Lat: -6.9330, Lng: 107.6890}
)

// Regu mengembalikan enam regu fiktif dalam keadaan awal.
func Regu() []domain.Regu {
	return []domain.Regu{
		{ID: "RG-01", Nama: "Regu Alfa", Posko: "Posko Demo Utara", Anggota: []string{"Petugas A1", "Petugas A2"}, Lokasi: poskoUtara, Status: domain.ReguSiaga},
		{ID: "RG-02", Nama: "Regu Bravo", Posko: "Posko Demo Utara", Anggota: []string{"Petugas B1", "Petugas B2"}, Lokasi: poskoUtara, Status: domain.ReguSiaga},
		{ID: "RG-03", Nama: "Regu Charlie", Posko: "Posko Demo Tengah", Anggota: []string{"Petugas C1", "Petugas C2", "Petugas C3"}, Lokasi: poskoTengah, Status: domain.ReguSiaga},
		{ID: "RG-04", Nama: "Regu Delta", Posko: "Posko Demo Tengah", Anggota: []string{"Petugas D1", "Petugas D2"}, Lokasi: poskoTengah, Status: domain.ReguSiaga},
		{ID: "RG-05", Nama: "Regu Echo", Posko: "Posko Demo Timur", Anggota: []string{"Petugas E1", "Petugas E2"}, Lokasi: poskoTimur, Status: domain.ReguSiaga},
		{ID: "RG-06", Nama: "Regu Foxtrot", Posko: "Posko Demo Timur", Anggota: []string{"Petugas F1", "Petugas F2"}, Lokasi: poskoTimur, Status: domain.ReguIstirahat},
	}
}

// langkah adalah satu perubahan status pada waktu tertentu (relatif
// terhadap waktu tiket dibuat).
type langkah struct {
	setelah time.Duration
	ke      domain.StatusTiket
	catatan string
}

// Data membuat tiket dan regu demo yang konsisten satu sama lain.
// Waktu dihitung mundur dari "sekarang" sehingga SLA terlihat hidup:
// ada yang aman, ada yang waspada, ada yang sudah terlampaui.
func Data(sekarang time.Time, zona *time.Location) ([]domain.Tiket, []domain.Regu, map[string]int) {
	regu := Regu()
	// Map dari ID ke INDEKS di slice, supaya kita bisa mengubah elemen slice
	// secara langsung (regu[i].Status = ...).
	indeksRegu := map[string]int{}
	for i, r := range regu {
		indeksRegu[r.ID] = i
	}

	awalan := "TKT-" + sekarang.In(zona).Format("20060102")
	nomor := 0
	var tiket []domain.Tiket

	// buat adalah closure yang menambah satu tiket ke slice "tiket" di atas.
	buat := func(in domain.TiketBaru, umur time.Duration, reguID string, jalan []langkah) {
		if err := in.Validasi(); err != nil {
			// panic hanya wajar dipakai untuk kesalahan PROGRAMMER (data seed
			// salah ketik), bukan untuk kesalahan pengguna.
			panic(fmt.Sprintf("data seed tidak valid: %v", err))
		}
		nomor++
		dibuat := sekarang.Add(-umur)
		t := domain.Tiket{
			ID: fmt.Sprintf("%s-%04d", awalan, nomor), Pelapor: in.Pelapor, IDPelanggan: in.IDPelanggan,
			Alamat: in.Alamat, Lokasi: domain.Titik{Lat: in.Lat, Lng: in.Lng}, Penyulang: in.Penyulang,
			Kategori: in.Kategori, Prioritas: in.Prioritas, Keterangan: in.Keterangan,
			Status: domain.StatusBaru, DibuatPada: dibuat,
		}
		t.Catat(dibuat, "", domain.StatusBaru, "laporan diterima, prioritas "+string(t.Prioritas))

		for _, l := range jalan {
			if l.ke == domain.StatusDitugaskan {
				// Jarak dihitung dengan fungsi yang sama dengan aplikasi,
				// jadi angka di data demo selalu cocok.
				r := regu[indeksRegu[reguID]]
				jarak := float64(int(domain.JarakKM(r.Lokasi, t.Lokasi)*100+0.5)) / 100
				t.ReguID, t.JarakKM = reguID, jarak
				l.catatan = fmt.Sprintf("ditugaskan ke %s (%.2f km, perkiraan tiba %.0f menit)",
					r.Nama, jarak, domain.PerkiraanWaktuTempuh(jarak).Minutes())
			}
			if err := t.UbahStatus(l.ke, dibuat.Add(l.setelah), l.catatan); err != nil {
				panic(fmt.Sprintf("alur seed %s tidak valid: %v", t.ID, err))
			}
		}

		// Regu yang masih memegang tiket aktif ditandai BERTUGAS.
		// Regu yang sudah menyelesaikan tiket berpindah ke lokasi tiket itu,
		// sama seperti perilaku Service.UbahStatus.
		if reguID != "" {
			i := indeksRegu[reguID]
			switch {
			case t.Status.Aktif() && t.ReguID != "":
				regu[i].Status = domain.ReguBertugas
				regu[i].TiketID = t.ID
			case t.Status == domain.StatusSelesai:
				regu[i].Lokasi = t.Lokasi
			}
		}

		// Catat peringatan SLA untuk tiket yang memang sudah terlambat,
		// supaya riwayatnya sama dengan yang akan dibuat pengawas SLA.
		ev := domain.KebijakanBawaan().Evaluasi(t, sekarang)
		if ev.Tiba.Status == domain.SLATerlampaui {
			t.PeringatanTibaTercatat = true
			t.Catat(t.DibuatPada.Add(time.Duration(ev.Tiba.TargetMenit)*time.Minute), "", "",
				fmt.Sprintf("PERINGATAN: target tiba %.0f menit terlampaui", ev.Tiba.TargetMenit))
		}
		tiket = append(tiket, t)
	}

	m := time.Minute

	// 1. Selesai tepat waktu.
	buat(domain.TiketBaru{Pelapor: "Ibu Sari (fiktif)", IDPelanggan: "DEMO-000101", Alamat: "Jl. Demo Tengah No. 12",
		Lat: -6.9102, Lng: 107.6255, Penyulang: "PYL-03", Kategori: domain.KategoriPadamSatuRumah,
		Keterangan: "MCB rumah turun terus"}, 5*time.Hour, "RG-03", []langkah{
		{10 * m, domain.StatusDitugaskan, ""},
		{15 * m, domain.StatusPerjalanan, "regu berangkat"},
		{40 * m, domain.StatusPenanganan, "regu tiba, pemeriksaan APP"},
		{70 * m, domain.StatusSelesai, "kabel SR longgar dikencangkan, listrik normal"},
	})

	// 2. Kabel putus, regu sedang menangani.
	buat(domain.TiketBaru{Pelapor: "Pak Dedi (fiktif)", IDPelanggan: "DEMO-000102", Alamat: "Jl. Demo Utara No. 3",
		Lat: -6.8810, Lng: 107.6120, Penyulang: "PYL-01", Kategori: domain.KategoriKabelPutus,
		Keterangan: "Kabel menjuntai ke jalan, warga sudah menjauh"}, 50*m, "RG-02", []langkah{
		{2 * m, domain.StatusDitugaskan, ""},
		{4 * m, domain.StatusPerjalanan, "regu berangkat"},
		{25 * m, domain.StatusPenanganan, "area diamankan, penyambungan kabel"},
	})

	// 3. Tiang miring, regu di perjalanan, SLA tiba mulai waspada.
	buat(domain.TiketBaru{Pelapor: "Ibu Rina (fiktif)", Alamat: "Gg. Demo Tengah II",
		Lat: -6.9290, Lng: 107.6030, Penyulang: "PYL-04", Kategori: domain.KategoriTiangMiring,
		Keterangan: "Tiang condong setelah hujan deras"}, 50*m, "RG-04", []langkah{
		{15 * m, domain.StatusDitugaskan, ""},
		{20 * m, domain.StatusPerjalanan, "regu berangkat, jalan macet"},
	})

	// 4. Padam satu area, belum ada regu, SLA tiba waspada.
	buat(domain.TiketBaru{Pelapor: "Ketua RW 05 Demo (fiktif)", Alamat: "Perumahan Demo Timur Blok C",
		Lat: -6.9405, Lng: 107.6700, Penyulang: "PYL-06", Kategori: domain.KategoriPadamSatuArea,
		Keterangan: "Satu blok padam sejak 20 menit lalu"}, 26*m, "", nil)

	// 5. Padam satu rumah, baru masuk.
	buat(domain.TiketBaru{Pelapor: "Pak Joko (fiktif)", IDPelanggan: "DEMO-000105", Alamat: "Jl. Demo Utara No. 41",
		Lat: -6.8690, Lng: 107.5960, Penyulang: "PYL-02", Kategori: domain.KategoriPadamSatuRumah}, 8*m, "", nil)

	// 6. Selesai, tetapi target tiba terlampaui.
	buat(domain.TiketBaru{Pelapor: "Ibu Wati (fiktif)", IDPelanggan: "DEMO-000106", Alamat: "Jl. Demo Timur No. 8",
		Lat: -6.9250, Lng: 107.6800, Penyulang: "PYL-05", Kategori: domain.KategoriTeganganTidakNormal,
		Keterangan: "Lampu redup dan alat elektronik mati sendiri"}, 7*time.Hour, "RG-05", []langkah{
		{20 * m, domain.StatusDitugaskan, ""},
		{30 * m, domain.StatusPerjalanan, "regu berangkat setelah tiket lain selesai"},
		{75 * m, domain.StatusPenanganan, "regu tiba, pengukuran tegangan"},
		{180 * m, domain.StatusSelesai, "sambungan netral diperbaiki"},
	})

	// 7. Dibatalkan karena laporan ganda.
	buat(domain.TiketBaru{Pelapor: "Pak Asep (fiktif)", Alamat: "Jl. Demo Utara No. 3",
		Lat: -6.8812, Lng: 107.6118, Penyulang: "PYL-01", Kategori: domain.KategoriKabelPutus}, 48*m, "", []langkah{
		{3 * m, domain.StatusDibatalkan, "laporan ganda dengan tiket nomor 2"},
	})

	return tiket, regu, map[string]int{awalan: nomor}
}
