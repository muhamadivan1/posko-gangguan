// Package httpapi menerjemahkan request HTTP menjadi pemanggilan service,
// lalu mengubah hasilnya kembali menjadi JSON.
//
// Router memakai http.ServeMux bawaan Go. Sejak Go 1.22, ServeMux mengerti
// metode dan parameter path, misalnya "POST /api/v1/tiket/{id}/status".
// Karena itu proyek ini tidak butuh framework seperti Gin atau Echo.
package httpapi

import (
	"io/fs"
	"log/slog"
	"net/http"

	"github.com/muhamadivan1/posko-gangguan/internal/events"
	"github.com/muhamadivan1/posko-gangguan/internal/service"
)

// Konfigurasi untuk lapisan HTTP.
type Konfigurasi struct {
	Versi      string
	KunciAPI   string // kosong = semua request boleh mengubah data
	CORSOrigin string // contoh: https://muhamadivan1.github.io
	ModeDemo   bool   // true = endpoint reset demo aktif
	Statis     fs.FS  // berkas UI (index.html, app.js, style.css)
}

// Server menyatukan service, broker, dan konfigurasi.
type Server struct {
	svc    *service.Service
	broker *events.Broker
	cfg    Konfigurasi
	log    *slog.Logger
}

// Baru membuat Server.
func Baru(svc *service.Service, broker *events.Broker, cfg Konfigurasi, log *slog.Logger) *Server {
	return &Server{svc: svc, broker: broker, cfg: cfg, log: log}
}

// Handler mengembalikan http.Handler lengkap dengan semua rute dan middleware.
func (s *Server) Handler() http.Handler {
	mux := http.NewServeMux()

	// Kesehatan dan informasi.
	mux.HandleFunc("GET /healthz", s.kesehatan)
	mux.HandleFunc("GET /api/v1/info", s.info)
	mux.HandleFunc("GET /api/v1/ringkasan", s.ringkasan)

	// Tiket.
	mux.HandleFunc("GET /api/v1/tiket", s.daftarTiket)
	mux.HandleFunc("POST /api/v1/tiket", s.buatTiket)
	mux.HandleFunc("GET /api/v1/tiket/{id}", s.ambilTiket)
	mux.HandleFunc("GET /api/v1/tiket/{id}/kandidat", s.kandidat)
	mux.HandleFunc("POST /api/v1/tiket/{id}/tugaskan", s.tugaskan)
	mux.HandleFunc("POST /api/v1/tiket/{id}/status", s.ubahStatus)

	// Regu.
	mux.HandleFunc("GET /api/v1/regu", s.daftarRegu)
	mux.HandleFunc("POST /api/v1/regu/{id}/status", s.aturStatusRegu)

	// Peristiwa langsung (Server-Sent Events).
	mux.HandleFunc("GET /api/v1/peristiwa", s.peristiwa)

	// Demo.
	mux.HandleFunc("POST /api/v1/demo/reset", s.resetDemo)

	// Rute API yang tidak dikenal dijawab JSON, bukan halaman HTML.
	mux.HandleFunc("/api/", func(w http.ResponseWriter, r *http.Request) {
		tulisGalat(w, http.StatusNotFound, "RUTE_TIDAK_ADA", "rute "+r.Method+" "+r.URL.Path+" tidak ada")
	})

	// UI statis. Pola "/" menangkap semua path yang tidak cocok di atas.
	// Catatan: pola ini sengaja TANPA metode. Bila ditulis "GET /", Go akan
	// panic karena bentrok dengan "/api/" (yang satu lebih spesifik di
	// metode, yang lain lebih spesifik di path, sehingga tidak ada pemenang).
	if s.cfg.Statis != nil {
		mux.Handle("/", http.FileServerFS(s.cfg.Statis))
	}

	// Urutan pembungkusan: yang paling luar dijalankan paling dulu.
	// pulihkanPanic -> catatRequest -> cors -> wajibKunci -> mux
	var h http.Handler = mux
	h = s.wajibKunci(h)
	h = s.cors(h)
	h = s.catatRequest(h)
	h = s.pulihkanPanic(h)
	return h
}
