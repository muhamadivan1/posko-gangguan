package httpapi

import (
	"crypto/subtle"
	"net/http"
	"runtime/debug"
	"strings"
	"time"
)

// CATATAN BELAJAR GO: MIDDLEWARE
// Middleware adalah fungsi yang MEMBUNGKUS handler lain:
//
//	func contoh(berikut http.Handler) http.Handler {
//	    return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
//	        // ... sebelum handler ...
//	        berikut.ServeHTTP(w, r)
//	        // ... sesudah handler ...
//	    })
//	}
//
// Beberapa middleware bisa ditumpuk seperti lapisan bawang.

// perekamStatus membungkus ResponseWriter untuk mencatat kode status,
// karena http.ResponseWriter bawaan tidak menyediakan cara membacanya.
type perekamStatus struct {
	http.ResponseWriter // embedding: semua method asli tetap tersedia
	status              int
}

func (p *perekamStatus) WriteHeader(kode int) {
	p.status = kode
	p.ResponseWriter.WriteHeader(kode)
}

// Unwrap memberi akses ke ResponseWriter asli. http.ResponseController
// (dipakai di sse.go untuk Flush) membutuhkan method ini.
func (p *perekamStatus) Unwrap() http.ResponseWriter {
	return p.ResponseWriter
}

// catatRequest menulis satu baris log untuk setiap request.
func (s *Server) catatRequest(berikut http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mulai := time.Now()
		p := &perekamStatus{ResponseWriter: w, status: http.StatusOK}
		berikut.ServeHTTP(p, r)

		// Jangan memenuhi log dengan aset statis dan health check.
		if strings.HasPrefix(r.URL.Path, "/api/") {
			s.log.Info("http", "metode", r.Method, "path", r.URL.Path,
				"status", p.status, "durasi", time.Since(mulai).Round(time.Microsecond))
		}
	})
}

// pulihkanPanic menangkap panic di handler agar server tidak ikut mati.
func (s *Server) pulihkanPanic(berikut http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// recover() hanya berfungsi di dalam fungsi yang di-defer.
		defer func() {
			if v := recover(); v != nil {
				s.log.Error("panic", "nilai", v, "stack", string(debug.Stack()))
				tulisGalat(w, http.StatusInternalServerError, "INTERNAL", "terjadi kesalahan pada server")
			}
		}()
		berikut.ServeHTTP(w, r)
	})
}

// cors mengizinkan frontend dari domain lain (misalnya GitHub Pages)
// memanggil API ini. Bila CORSOrigin kosong, header CORS tidak dikirim.
func (s *Server) cors(berikut http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if s.cfg.CORSOrigin != "" {
			h := w.Header()
			h.Set("Access-Control-Allow-Origin", s.cfg.CORSOrigin)
			h.Set("Access-Control-Allow-Methods", "GET, POST, OPTIONS")
			h.Set("Access-Control-Allow-Headers", "Content-Type, X-API-Key")
			h.Add("Vary", "Origin")
			if r.Method == http.MethodOptions {
				w.WriteHeader(http.StatusNoContent) // jawab preflight lalu berhenti
				return
			}
		}
		berikut.ServeHTTP(w, r)
	})
}

// wajibKunci memeriksa header X-API-Key untuk request yang MENGUBAH data
// (selain GET/HEAD/OPTIONS). Bila KunciAPI kosong, pemeriksaan dilewati.
func (s *Server) wajibKunci(berikut http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		bacaSaja := r.Method == http.MethodGet || r.Method == http.MethodHead || r.Method == http.MethodOptions
		if s.cfg.KunciAPI == "" || bacaSaja || !strings.HasPrefix(r.URL.Path, "/api/") {
			berikut.ServeHTTP(w, r)
			return
		}
		diberikan := r.Header.Get("X-API-Key")
		// ConstantTimeCompare membandingkan dengan waktu yang sama panjang
		// untuk semua input. Ini mencegah "timing attack", yaitu menebak
		// kunci huruf demi huruf dari lama waktu respons.
		if subtle.ConstantTimeCompare([]byte(diberikan), []byte(s.cfg.KunciAPI)) != 1 {
			tulisGalat(w, http.StatusUnauthorized, "KUNCI_SALAH", "header X-API-Key tidak ada atau salah")
			return
		}
		berikut.ServeHTTP(w, r)
	})
}
