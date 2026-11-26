package domain

import (
	"fmt"
	"math"
	"time"
)

// Titik adalah koordinat lintang (Lat) dan bujur (Lng) dalam derajat desimal.
type Titik struct {
	Lat float64 `json:"lat"`
	Lng float64 `json:"lng"`
}

// Validasi memastikan koordinat berada dalam rentang yang masuk akal.
func (t Titik) Validasi() error {
	if t.Lat < -90 || t.Lat > 90 {
		return fmt.Errorf("lat %.5f di luar rentang -90 sampai 90", t.Lat)
	}
	if t.Lng < -180 || t.Lng > 180 {
		return fmt.Errorf("lng %.5f di luar rentang -180 sampai 180", t.Lng)
	}
	if t.Lat == 0 && t.Lng == 0 {
		// (0,0) ada di Samudra Atlantik. Biasanya tanda koordinat lupa diisi.
		return fmt.Errorf("koordinat belum diisi (lat dan lng bernilai 0)")
	}
	return nil
}

// jariJariBumiKM adalah jari-jari rata-rata Bumi yang lazim dipakai
// pada rumus haversine.
const jariJariBumiKM = 6371.0

// JarakKM menghitung jarak garis lurus (great-circle) antara dua titik
// memakai rumus haversine. Hasilnya dalam kilometer.
//
// Jarak jalan raya sebenarnya lebih panjang. Untuk aplikasi nyata, jarak
// ini bisa diganti layanan rute (misalnya OSRM). Untuk demo, haversine sudah
// cukup untuk memilih regu yang paling dekat.
func JarakKM(a, b Titik) float64 {
	// Fungsi bantu lokal: ubah derajat ke radian. Di Go, fungsi bisa
	// disimpan dalam variabel (fungsi adalah "first-class value").
	rad := func(derajat float64) float64 { return derajat * math.Pi / 180 }

	dLat := rad(b.Lat - a.Lat)
	dLng := rad(b.Lng - a.Lng)

	h := math.Sin(dLat/2)*math.Sin(dLat/2) +
		math.Cos(rad(a.Lat))*math.Cos(rad(b.Lat))*math.Sin(dLng/2)*math.Sin(dLng/2)

	return 2 * jariJariBumiKM * math.Asin(math.Sqrt(h))
}

// KecepatanRataRataKMJ adalah asumsi kecepatan kendaraan regu di dalam kota.
// Nilai ini asumsi demo, silakan disesuaikan.
const KecepatanRataRataKMJ = 30.0

// PerkiraanWaktuTempuh mengubah jarak menjadi perkiraan waktu tempuh.
func PerkiraanWaktuTempuh(jarakKM float64) time.Duration {
	jam := jarakKM / KecepatanRataRataKMJ
	// time.Duration pada dasarnya adalah int64 dalam satuan nanodetik.
	// Mengalikan dengan time.Hour mengubah "jam" menjadi Duration.
	return time.Duration(jam * float64(time.Hour)).Round(time.Minute)
}
