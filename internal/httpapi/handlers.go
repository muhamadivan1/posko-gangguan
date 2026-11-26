package httpapi

import (
	"net/http"
	"strconv"
	"time"

	"github.com/muhamadivan1/posko-gangguan/internal/domain"
	"github.com/muhamadivan1/posko-gangguan/internal/service"
)

// Semua handler memiliki bentuk yang sama:
//
//	func (s *Server) nama(w http.ResponseWriter, r *http.Request)
//
// w dipakai untuk MENULIS respons, r berisi semua data REQUEST
// (metode, path, header, query, body).

// kesehatan dipakai oleh Render atau load balancer untuk mengecek server hidup.
func (s *Server) kesehatan(w http.ResponseWriter, r *http.Request) {
	tulisJSON(w, http.StatusOK, map[string]any{
		"status":        "ok",
		"versi":         s.cfg.Versi,
		"waktu":         time.Now().UTC(),
		"pelanggan_sse": s.broker.JumlahPelanggan(),
	})
}

// info memberi UI data referensi: daftar kategori, target SLA, dan apakah
// kunci API dibutuhkan.
func (s *Server) info(w http.ResponseWriter, r *http.Request) {
	type target struct {
		Prioritas  domain.Prioritas `json:"prioritas"`
		TibaMenit  float64          `json:"tiba_menit"`
		PulihMenit float64          `json:"pulih_menit"`
	}
	kebijakan := domain.KebijakanBawaan()
	var sla []target
	for _, p := range []domain.Prioritas{domain.PrioritasTinggi, domain.PrioritasSedang, domain.PrioritasRendah} {
		sla = append(sla, target{p, kebijakan[p].Tiba.Minutes(), kebijakan[p].Pulih.Minutes()})
	}

	type kategori struct {
		Kode      domain.Kategori  `json:"kode"`
		Prioritas domain.Prioritas `json:"prioritas_bawaan"`
	}
	var kat []kategori
	for _, k := range domain.SemuaKategori {
		kat = append(kat, kategori{k, domain.PrioritasBawaan(k)})
	}

	tulisJSON(w, http.StatusOK, map[string]any{
		"nama":          "Posko Gangguan",
		"versi":         s.cfg.Versi,
		"perlu_kunci":   s.cfg.KunciAPI != "",
		"mode_demo":     s.cfg.ModeDemo,
		"kategori":      kat,
		"target_sla":    sla,
		"kecepatan_kmj": domain.KecepatanRataRataKMJ,
		"catatan":       "Data fiktif. Target SLA adalah asumsi demo, bukan standar resmi.",
	})
}

func (s *Server) ringkasan(w http.ResponseWriter, r *http.Request) {
	hasil, err := s.svc.Ringkasan()
	if err != nil {
		s.petakanGalat(w, r, err)
		return
	}
	tulisJSON(w, http.StatusOK, hasil)
}

// daftarTiket mendukung query: ?status=BARU&prioritas=TINGGI&aktif=true
func (s *Server) daftarTiket(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	f := service.Filter{
		Status:     domain.StatusTiket(q.Get("status")),
		Prioritas:  domain.Prioritas(q.Get("prioritas")),
		HanyaAktif: q.Get("aktif") == "true",
	}
	if f.Status != "" && !f.Status.Valid() {
		tulisGalat(w, http.StatusBadRequest, "QUERY_TIDAK_VALID", "status tidak dikenal")
		return
	}
	if f.Prioritas != "" && !f.Prioritas.Valid() {
		tulisGalat(w, http.StatusBadRequest, "QUERY_TIDAK_VALID", "prioritas tidak dikenal")
		return
	}

	hasil, err := s.svc.DaftarTiket(f)
	if err != nil {
		s.petakanGalat(w, r, err)
		return
	}
	tulisJSON(w, http.StatusOK, map[string]any{"data": hasil, "jumlah": len(hasil)})
}

func (s *Server) buatTiket(w http.ResponseWriter, r *http.Request) {
	var in domain.TiketBaru
	if !bacaJSON(w, r, &in) { // &in = kirim alamat agar bacaJSON bisa mengisi in
		return
	}
	hasil, err := s.svc.BuatTiket(in)
	if err != nil {
		s.petakanGalat(w, r, err)
		return
	}
	// 201 Created + header Location adalah kebiasaan REST untuk data baru.
	w.Header().Set("Location", "/api/v1/tiket/"+hasil.ID)
	tulisJSON(w, http.StatusCreated, hasil)
}

func (s *Server) ambilTiket(w http.ResponseWriter, r *http.Request) {
	// r.PathValue("id") membaca bagian {id} dari pola rute (Go 1.22+).
	hasil, err := s.svc.AmbilTiket(r.PathValue("id"))
	if err != nil {
		s.petakanGalat(w, r, err)
		return
	}
	tulisJSON(w, http.StatusOK, hasil)
}

// kandidat mendukung query ?maks=3
func (s *Server) kandidat(w http.ResponseWriter, r *http.Request) {
	maks := 0
	if v := r.URL.Query().Get("maks"); v != "" {
		n, err := strconv.Atoi(v) // Atoi = ASCII to integer
		if err != nil || n < 0 {
			tulisGalat(w, http.StatusBadRequest, "QUERY_TIDAK_VALID", "maks harus bilangan bulat >= 0")
			return
		}
		maks = n
	}
	hasil, err := s.svc.KandidatRegu(r.PathValue("id"), maks)
	if err != nil {
		s.petakanGalat(w, r, err)
		return
	}
	tulisJSON(w, http.StatusOK, map[string]any{"data": hasil, "jumlah": len(hasil)})
}

// tugaskan menerima body opsional {"regu_id": "RG-03"}.
// Body kosong atau regu_id kosong = pilih regu terdekat otomatis.
func (s *Server) tugaskan(w http.ResponseWriter, r *http.Request) {
	var in struct { // struct anonim: cukup untuk dipakai di satu tempat
		ReguID string `json:"regu_id"`
	}
	if r.ContentLength != 0 {
		if !bacaJSON(w, r, &in) {
			return
		}
	}
	hasil, err := s.svc.Tugaskan(r.PathValue("id"), in.ReguID)
	if err != nil {
		s.petakanGalat(w, r, err)
		return
	}
	tulisJSON(w, http.StatusOK, hasil)
}

// ubahStatus menerima {"status": "PERJALANAN", "catatan": "..."}.
func (s *Server) ubahStatus(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Status  domain.StatusTiket `json:"status"`
		Catatan string             `json:"catatan"`
	}
	if !bacaJSON(w, r, &in) {
		return
	}
	if len(in.Catatan) > 300 {
		tulisGalat(w, http.StatusUnprocessableEntity, "VALIDASI", "catatan maksimal 300 karakter")
		return
	}
	hasil, err := s.svc.UbahStatus(r.PathValue("id"), in.Status, in.Catatan)
	if err != nil {
		s.petakanGalat(w, r, err)
		return
	}
	tulisJSON(w, http.StatusOK, hasil)
}

func (s *Server) daftarRegu(w http.ResponseWriter, r *http.Request) {
	hasil, err := s.svc.DaftarRegu()
	if err != nil {
		s.petakanGalat(w, r, err)
		return
	}
	tulisJSON(w, http.StatusOK, map[string]any{"data": hasil, "jumlah": len(hasil)})
}

// aturStatusRegu menerima {"status": "ISTIRAHAT"} atau {"status": "SIAGA"}.
func (s *Server) aturStatusRegu(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Status domain.StatusRegu `json:"status"`
	}
	if !bacaJSON(w, r, &in) {
		return
	}
	hasil, err := s.svc.AturStatusRegu(r.PathValue("id"), in.Status)
	if err != nil {
		s.petakanGalat(w, r, err)
		return
	}
	tulisJSON(w, http.StatusOK, hasil)
}

func (s *Server) resetDemo(w http.ResponseWriter, r *http.Request) {
	if !s.cfg.ModeDemo {
		tulisGalat(w, http.StatusForbidden, "DEMO_NONAKTIF", "reset hanya tersedia saat DEMO_MODE=true")
		return
	}
	if err := s.svc.IsiDataDemo(); err != nil {
		s.petakanGalat(w, r, err)
		return
	}
	tulisJSON(w, http.StatusOK, map[string]string{"pesan": "data demo dimuat ulang"})
}
