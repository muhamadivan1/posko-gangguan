// Package web menyimpan berkas antarmuka (HTML, CSS, JavaScript).
//
// CATATAN BELAJAR GO: EMBED
// Baris "//go:embed static" (tanpa spasi setelah //) adalah DIREKTIF untuk
// compiler. Isi folder static/ ikut dimasukkan ke dalam berkas binary saat
// "go build". Hasilnya satu berkas program yang bisa langsung dijalankan
// tanpa perlu menyalin folder HTML ke server.
package web

import (
	"embed"
	"io/fs"
)

//go:embed static
var berkas embed.FS

// Statis mengembalikan isi folder static/ sebagai sistem berkas, dengan
// "static/" dibuang dari depan path agar index.html tersedia di "/".
func Statis() fs.FS {
	sub, err := fs.Sub(berkas, "static")
	if err != nil {
		// Hanya mungkin gagal bila nama folder salah ketik saat menulis kode.
		panic(err)
	}
	return sub
}
