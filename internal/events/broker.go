// Package events adalah "papan pengumuman" sederhana (pola publish/subscribe).
// Service menerbitkan peristiwa (tiket dibuat, status berubah, SLA lewat),
// lalu setiap browser yang terhubung lewat Server-Sent Events menerimanya.
//
// CATATAN BELAJAR GO: CHANNEL
// Channel adalah "pipa" untuk mengirim data antar-goroutine dengan aman.
//
//	ch := make(chan int, 8)  // channel ber-buffer, muat 8 nilai
//	ch <- 5                  // kirim
//	x := <-ch                // terima
//	close(ch)                // tutup, penerima tahu tidak ada data lagi
//
// Pepatah Go: "Jangan berkomunikasi dengan berbagi memori, tetapi berbagilah
// memori dengan berkomunikasi."
package events

import (
	"sync"
	"time"
)

// Jenis-jenis peristiwa. Dipakai juga oleh JavaScript di web/static/app.js.
const (
	TiketDibuat     = "tiket.dibuat"
	TiketDiperbarui = "tiket.diperbarui"
	ReguDiperbarui  = "regu.diperbarui"
	SLATerlampaui   = "sla.terlampaui"
	DataDireset     = "data.direset"
)

// Peristiwa adalah satu pesan yang diterbitkan.
// Tipe "any" (alias dari interface{}) berarti Data boleh berisi tipe apa pun.
type Peristiwa struct {
	Jenis string    `json:"jenis"`
	Waktu time.Time `json:"waktu"`
	Data  any       `json:"data,omitempty"`
}

// Broker menyimpan daftar pelanggan (subscriber).
type Broker struct {
	mu        sync.Mutex
	pelanggan map[chan Peristiwa]struct{} // struct{} = nilai kosong, 0 byte
	buffer    int
	terbuang  int // jumlah pesan yang dibuang karena pelanggan terlalu lambat
}

// BaruBroker membuat broker. buffer adalah kapasitas antrean per pelanggan.
func BaruBroker(buffer int) *Broker {
	if buffer < 1 {
		buffer = 1
	}
	return &Broker{pelanggan: make(map[chan Peristiwa]struct{}), buffer: buffer}
}

// Langganan mendaftarkan pelanggan baru. Fungsi ini mengembalikan:
//   - channel hanya-baca (<-chan) tempat peristiwa akan datang
//   - fungsi berhenti() yang WAJIB dipanggil saat pelanggan pergi
//
// Mengembalikan fungsi dari fungsi lain disebut CLOSURE. Fungsi berhenti
// "mengingat" variabel ch walaupun Langganan sudah selesai dijalankan.
func (b *Broker) Langganan() (<-chan Peristiwa, func()) {
	ch := make(chan Peristiwa, b.buffer)

	b.mu.Lock()
	b.pelanggan[ch] = struct{}{}
	b.mu.Unlock()

	var sekali sync.Once // menjamin isi fungsi hanya jalan satu kali
	berhenti := func() {
		sekali.Do(func() {
			b.mu.Lock()
			delete(b.pelanggan, ch)
			b.mu.Unlock()
			close(ch)
		})
	}
	return ch, berhenti
}

// Terbitkan mengirim peristiwa ke semua pelanggan TANPA MENUNGGU.
//
// Bila antrean seorang pelanggan penuh (browsernya lambat), pesan untuk
// pelanggan itu dibuang. Dengan begitu satu browser lambat tidak bisa
// membuat seluruh server macet. Browser akan memuat ulang data lengkap
// saat menerima pesan berikutnya, jadi pesan yang hilang tidak fatal.
func (b *Broker) Terbitkan(jenis string, data any) {
	p := Peristiwa{Jenis: jenis, Waktu: time.Now().UTC(), Data: data}

	b.mu.Lock()
	defer b.mu.Unlock()
	for ch := range b.pelanggan {
		// "select" dengan "default" = kirim bila bisa, kalau tidak bisa
		// langsung lanjut. Tanpa default, pengiriman akan menunggu (blocking).
		select {
		case ch <- p:
		default:
			b.terbuang++
		}
	}
}

// JumlahPelanggan dipakai untuk halaman status dan test.
func (b *Broker) JumlahPelanggan() int {
	b.mu.Lock()
	defer b.mu.Unlock()
	return len(b.pelanggan)
}

// Terbuang mengembalikan jumlah pesan yang dibuang.
func (b *Broker) Terbuang() int {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.terbuang
}
