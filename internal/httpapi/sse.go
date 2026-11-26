package httpapi

import (
	"encoding/json"
	"fmt"
	"net/http"
	"time"
)

// peristiwa membuka koneksi Server-Sent Events (SSE).
//
// SSE adalah koneksi HTTP yang dibiarkan terbuka. Server menulis pesan
// teks dengan format:
//
//	event: tiket.dibuat
//	data: {"jenis":"tiket.dibuat", ...}
//	(baris kosong)
//
// Di browser, cukup: new EventSource("/api/v1/peristiwa").
// SSE lebih sederhana daripada WebSocket karena hanya satu arah
// (server ke browser), dan itu sudah cukup untuk dasbor.
func (s *Server) peristiwa(w http.ResponseWriter, r *http.Request) {
	rc := http.NewResponseController(w)

	// Server punya WriteTimeout (lihat main.go). Untuk SSE, batas waktu itu
	// harus dihapus khusus koneksi ini, kalau tidak koneksi diputus paksa.
	// time.Time{} (nilai nol) berarti "tanpa batas waktu".
	_ = rc.SetWriteDeadline(time.Time{})

	h := w.Header()
	h.Set("Content-Type", "text/event-stream")
	h.Set("Cache-Control", "no-cache")
	h.Set("Connection", "keep-alive")
	h.Set("X-Accel-Buffering", "no") // minta proxy (nginx) tidak menahan data
	w.WriteHeader(http.StatusOK)

	ch, berhenti := s.broker.Langganan()
	defer berhenti() // wajib: lepas langganan saat browser menutup halaman

	// Kirim komentar awal agar browser tahu koneksi sudah tersambung.
	fmt.Fprint(w, ": tersambung\n\n")
	if err := rc.Flush(); err != nil {
		return
	}

	// Ping berkala agar proxy tidak menganggap koneksi menganggur.
	ping := time.NewTicker(25 * time.Second)
	defer ping.Stop()

	for {
		select {
		case <-r.Context().Done():
			// Context request batal saat browser menutup koneksi.
			return

		case p, terbuka := <-ch:
			if !terbuka {
				return // channel ditutup oleh broker
			}
			data, err := json.Marshal(p)
			if err != nil {
				s.log.Error("gagal encode peristiwa", "err", err)
				continue
			}
			fmt.Fprintf(w, "event: %s\ndata: %s\n\n", p.Jenis, data)
			if err := rc.Flush(); err != nil {
				return
			}

		case <-ping.C:
			fmt.Fprint(w, ": ping\n\n")
			if err := rc.Flush(); err != nil {
				return
			}
		}
	}
}
