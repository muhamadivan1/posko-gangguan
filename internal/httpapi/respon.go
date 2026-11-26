package httpapi

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"

	"github.com/muhamadivan1/posko-gangguan/internal/domain"
)

// batasBody membatasi ukuran body request (64 KB) agar server tidak bisa
// dibanjiri request raksasa.
const batasBody = 64 << 10 // << adalah geser bit: 64 * 2^10 = 65536

// tulisJSON mengirim data sebagai JSON dengan kode status tertentu.
func tulisJSON(w http.ResponseWriter, status int, data any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	// Encoder menulis langsung ke w tanpa membuat string perantara.
	// Error di sini biasanya berarti klien sudah memutus koneksi, jadi
	// tidak ada yang bisa kita lakukan selain mengabaikannya.
	_ = json.NewEncoder(w).Encode(data)
}

// galatAPI adalah bentuk error yang dikirim ke klien.
type galatAPI struct {
	Kode  string `json:"kode"`
	Pesan string `json:"pesan"`
}

// tulisGalat menulis respons error dengan format seragam:
//
//	{"error": {"kode": "TIDAK_DITEMUKAN", "pesan": "..."}}
func tulisGalat(w http.ResponseWriter, status int, kode, pesan string) {
	tulisJSON(w, status, map[string]galatAPI{"error": {Kode: kode, Pesan: pesan}})
}

// petakanGalat menerjemahkan error dari service/domain menjadi respons HTTP.
// errors.Is menelusuri error yang dibungkus dengan %w sampai ketemu
// sentinel error yang dicari.
func (s *Server) petakanGalat(w http.ResponseWriter, r *http.Request, err error) {
	switch {
	case errors.Is(err, domain.ErrTidakDitemukan):
		tulisGalat(w, http.StatusNotFound, "TIDAK_DITEMUKAN", err.Error())
	case errors.Is(err, domain.ErrValidasi):
		tulisGalat(w, http.StatusUnprocessableEntity, "VALIDASI", err.Error())
	case errors.Is(err, domain.ErrTransisiTidakValid):
		tulisGalat(w, http.StatusConflict, "TRANSISI_TIDAK_VALID", err.Error())
	case errors.Is(err, domain.ErrReguTidakTersedia):
		tulisGalat(w, http.StatusConflict, "REGU_TIDAK_TERSEDIA", err.Error())
	default:
		// Error tak terduga: catat detailnya di log server, tetapi jangan
		// bocorkan detail internal ke klien.
		s.log.Error("galat internal", "metode", r.Method, "path", r.URL.Path, "err", err)
		tulisGalat(w, http.StatusInternalServerError, "INTERNAL", "terjadi kesalahan pada server")
	}
}

// bacaJSON membaca body request ke dalam variabel tujuan (harus pointer).
// Mengembalikan false bila gagal, dan respons error sudah ditulis.
func bacaJSON(w http.ResponseWriter, r *http.Request, tujuan any) bool {
	r.Body = http.MaxBytesReader(w, r.Body, batasBody)
	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields() // tolak field yang salah ketik, misal "kategory"

	if err := dec.Decode(tujuan); err != nil {
		var terlaluBesar *http.MaxBytesError
		// errors.As mencari error dengan TIPE tertentu di dalam rantai error.
		if errors.As(err, &terlaluBesar) {
			tulisGalat(w, http.StatusRequestEntityTooLarge, "BODY_TERLALU_BESAR",
				fmt.Sprintf("body maksimal %d byte", terlaluBesar.Limit))
			return false
		}
		if errors.Is(err, io.EOF) {
			tulisGalat(w, http.StatusBadRequest, "JSON_TIDAK_VALID", "body request kosong")
			return false
		}
		tulisGalat(w, http.StatusBadRequest, "JSON_TIDAK_VALID", err.Error())
		return false
	}
	// Pastikan tidak ada data lain setelah objek JSON pertama.
	if dec.More() {
		tulisGalat(w, http.StatusBadRequest, "JSON_TIDAK_VALID", "body harus berisi satu objek JSON")
		return false
	}
	return true
}
