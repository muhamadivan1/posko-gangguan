package httpapi

// Test HTTP memakai paket net/http/httptest:
//   - httptest.NewRecorder() : ResponseWriter palsu untuk memeriksa respons
//   - httptest.NewServer()   : server HTTP sungguhan di port acak (untuk SSE)

import (
	"bufio"
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"testing/fstest"
	"time"

	"github.com/muhamadivan1/posko-gangguan/internal/events"
	"github.com/muhamadivan1/posko-gangguan/internal/service"
	"github.com/muhamadivan1/posko-gangguan/internal/store"
)

func siapkanServer(t *testing.T, cfg Konfigurasi) (http.Handler, *events.Broker) {
	t.Helper()
	db, _, err := store.BaruMemori("")
	if err != nil {
		t.Fatal(err)
	}
	broker := events.BaruBroker(16)
	log := slog.New(slog.NewTextHandler(io.Discard, nil))
	jam := func() time.Time { return time.Date(2026, 11, 25, 1, 0, 0, 0, time.UTC) }
	svc := service.Baru(db, service.Opsi{Penerbit: broker, Log: log, Jam: jam})
	if err := svc.IsiDataDemo(); err != nil {
		t.Fatal(err)
	}
	return Baru(svc, broker, cfg, log).Handler(), broker
}

// kirim adalah fungsi bantu untuk membuat request dan membaca respons JSON.
func kirim(t *testing.T, h http.Handler, metode, path, body string, header ...string) (int, map[string]any) {
	t.Helper()
	var r io.Reader
	if body != "" {
		r = strings.NewReader(body)
	}
	req := httptest.NewRequest(metode, path, r)
	if body != "" {
		req.Header.Set("Content-Type", "application/json")
	}
	for i := 0; i+1 < len(header); i += 2 {
		req.Header.Set(header[i], header[i+1])
	}
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)

	var hasil map[string]any
	if strings.HasPrefix(rec.Header().Get("Content-Type"), "application/json") {
		if err := json.Unmarshal(rec.Body.Bytes(), &hasil); err != nil {
			t.Fatalf("respons bukan JSON: %s", rec.Body.String())
		}
	}
	return rec.Code, hasil
}

// kodeGalat mengambil error.kode dari respons.
// x.(T) adalah TYPE ASSERTION: memastikan nilai bertipe any berisi tipe T.
func kodeGalat(h map[string]any) string {
	e, _ := h["error"].(map[string]any)
	k, _ := e["kode"].(string)
	return k
}

const tiketBaru = `{"pelapor":"Uji","alamat":"Jl. Uji","lat":-6.90,"lng":107.61,"kategori":"KABEL_PUTUS"}`

func TestAlurLengkapLewatHTTP(t *testing.T) {
	h, _ := siapkanServer(t, Konfigurasi{})

	kode, tk := kirim(t, h, "POST", "/api/v1/tiket", tiketBaru)
	if kode != http.StatusCreated {
		t.Fatalf("buat tiket: %d %v", kode, tk)
	}
	id := tk["id"].(string)
	if tk["prioritas"] != "TINGGI" || tk["status"] != "BARU" {
		t.Errorf("tiket = %v", tk)
	}

	kode, kand := kirim(t, h, "GET", "/api/v1/tiket/"+id+"/kandidat?maks=2", "")
	if kode != 200 || kand["jumlah"].(float64) != 2 {
		t.Fatalf("kandidat: %d %v", kode, kand)
	}

	kode, hasil := kirim(t, h, "POST", "/api/v1/tiket/"+id+"/tugaskan", "")
	if kode != 200 || hasil["status"] != "DITUGASKAN" || hasil["regu_id"] == "" {
		t.Fatalf("tugaskan: %d %v", kode, hasil)
	}

	for _, s := range []string{"PERJALANAN", "PENANGANAN", "SELESAI"} {
		kode, hasil = kirim(t, h, "POST", "/api/v1/tiket/"+id+"/status", `{"status":"`+s+`"}`)
		if kode != 200 || hasil["status"] != s {
			t.Fatalf("status %s: %d %v", s, kode, hasil)
		}
	}

	kode, rk := kirim(t, h, "GET", "/api/v1/ringkasan", "")
	if kode != 200 || rk["tiket_per_status"].(map[string]any)["SELESAI"].(float64) != 3 {
		t.Errorf("ringkasan: %v", rk["tiket_per_status"])
	}
}

func TestKodeGalat(t *testing.T) {
	h, _ := siapkanServer(t, Konfigurasi{})
	kasus := []struct {
		nama, metode, path, body string
		status                   int
		kode                     string
	}{
		{"tiket tidak ada", "GET", "/api/v1/tiket/TIDAK-ADA", "", 404, "TIDAK_DITEMUKAN"},
		{"json rusak", "POST", "/api/v1/tiket", `{"pelapor":`, 400, "JSON_TIDAK_VALID"},
		{"body kosong", "POST", "/api/v1/tiket", "", 400, "JSON_TIDAK_VALID"},
		{"field salah ketik", "POST", "/api/v1/tiket", `{"pelapr":"x"}`, 400, "JSON_TIDAK_VALID"},
		{"validasi gagal", "POST", "/api/v1/tiket", `{"pelapor":"","kategori":"GEMPA"}`, 422, "VALIDASI"},
		{"transisi lompat", "POST", "/api/v1/tiket/TKT-20261125-0005/status", `{"status":"SELESAI"}`, 409, "TRANSISI_TIDAK_VALID"},
		{"regu sibuk", "POST", "/api/v1/tiket/TKT-20261125-0005/tugaskan", `{"regu_id":"RG-02"}`, 409, "REGU_TIDAK_TERSEDIA"},
		{"regu bertugas istirahat", "POST", "/api/v1/regu/RG-02/status", `{"status":"ISTIRAHAT"}`, 409, "REGU_TIDAK_TERSEDIA"},
		{"query salah", "GET", "/api/v1/tiket?status=NGAWUR", "", 400, "QUERY_TIDAK_VALID"},
		{"rute tidak ada", "GET", "/api/v1/tidak-ada", "", 404, "RUTE_TIDAK_ADA"},
		{"reset saat demo mati", "POST", "/api/v1/demo/reset", "", 403, "DEMO_NONAKTIF"},
	}
	for _, k := range kasus {
		t.Run(k.nama, func(t *testing.T) {
			status, hasil := kirim(t, h, k.metode, k.path, k.body)
			if status != k.status || kodeGalat(hasil) != k.kode {
				t.Errorf("didapat %d %q, seharusnya %d %q (%v)", status, kodeGalat(hasil), k.status, k.kode, hasil)
			}
		})
	}
}

func TestBodyTerlaluBesar(t *testing.T) {
	h, _ := siapkanServer(t, Konfigurasi{})
	besar := `{"pelapor":"` + strings.Repeat("a", batasBody) + `"}`
	status, hasil := kirim(t, h, "POST", "/api/v1/tiket", besar)
	if status != http.StatusRequestEntityTooLarge || kodeGalat(hasil) != "BODY_TERLALU_BESAR" {
		t.Errorf("didapat %d %v", status, kodeGalat(hasil))
	}
}

func TestKunciAPI(t *testing.T) {
	h, _ := siapkanServer(t, Konfigurasi{KunciAPI: "rahasia"})

	// GET tetap terbuka.
	if status, _ := kirim(t, h, "GET", "/api/v1/tiket", ""); status != 200 {
		t.Errorf("GET seharusnya tidak butuh kunci, didapat %d", status)
	}
	// POST tanpa kunci ditolak.
	if status, hasil := kirim(t, h, "POST", "/api/v1/tiket", tiketBaru); status != 401 || kodeGalat(hasil) != "KUNCI_SALAH" {
		t.Errorf("tanpa kunci: %d", status)
	}
	// POST dengan kunci salah ditolak.
	if status, _ := kirim(t, h, "POST", "/api/v1/tiket", tiketBaru, "X-API-Key", "salah"); status != 401 {
		t.Errorf("kunci salah: %d", status)
	}
	// POST dengan kunci benar diterima.
	if status, _ := kirim(t, h, "POST", "/api/v1/tiket", tiketBaru, "X-API-Key", "rahasia"); status != 201 {
		t.Errorf("kunci benar: %d", status)
	}
}

func TestCORSPreflight(t *testing.T) {
	h, _ := siapkanServer(t, Konfigurasi{CORSOrigin: "https://contoh.github.io"})
	req := httptest.NewRequest("OPTIONS", "/api/v1/tiket", nil)
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusNoContent || rec.Header().Get("Access-Control-Allow-Origin") != "https://contoh.github.io" {
		t.Errorf("preflight: %d %v", rec.Code, rec.Header())
	}
}

func TestResetDemo(t *testing.T) {
	h, _ := siapkanServer(t, Konfigurasi{ModeDemo: true})
	kirim(t, h, "POST", "/api/v1/tiket", tiketBaru)
	if status, _ := kirim(t, h, "POST", "/api/v1/demo/reset", ""); status != 200 {
		t.Fatalf("reset: %d", status)
	}
	_, daftar := kirim(t, h, "GET", "/api/v1/tiket", "")
	if daftar["jumlah"].(float64) != 7 {
		t.Errorf("setelah reset ada %v tiket, seharusnya 7", daftar["jumlah"])
	}
}

func TestBerkasStatisDanHealthz(t *testing.T) {
	statis := fstest.MapFS{"index.html": {Data: []byte("<h1>Posko</h1>")}}
	h, _ := siapkanServer(t, Konfigurasi{Statis: statis, Versi: "uji"})

	req := httptest.NewRequest("GET", "/", nil)
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != 200 || !strings.Contains(rec.Body.String(), "Posko") {
		t.Errorf("index: %d %s", rec.Code, rec.Body.String())
	}

	status, hasil := kirim(t, h, "GET", "/healthz", "")
	if status != 200 || hasil["status"] != "ok" || hasil["versi"] != "uji" {
		t.Errorf("healthz: %d %v", status, hasil)
	}
}

// TestSSEMenerimaPeristiwa membuka koneksi SSE sungguhan, lalu membuat
// tiket, dan memastikan peristiwa tiket.dibuat sampai ke klien.
func TestSSEMenerimaPeristiwa(t *testing.T) {
	h, broker := siapkanServer(t, Konfigurasi{})
	srv := httptest.NewServer(h)
	defer srv.Close()

	resp, err := http.Get(srv.URL + "/api/v1/peristiwa")
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	if ct := resp.Header.Get("Content-Type"); ct != "text/event-stream" {
		t.Fatalf("Content-Type = %s", ct)
	}

	// Tunggu sampai server benar-benar mendaftarkan pelanggan.
	for i := 0; i < 100 && broker.JumlahPelanggan() == 0; i++ {
		time.Sleep(5 * time.Millisecond)
	}

	go func() {
		r, _ := http.Post(srv.URL+"/api/v1/tiket", "application/json", strings.NewReader(tiketBaru))
		if r != nil {
			r.Body.Close()
		}
	}()

	baris := make(chan string)
	go func() {
		sc := bufio.NewScanner(resp.Body)
		for sc.Scan() {
			baris <- sc.Text()
		}
		close(baris)
	}()

	batas := time.After(3 * time.Second)
	for {
		select {
		case b, ok := <-baris:
			if !ok {
				t.Fatal("koneksi SSE tertutup sebelum peristiwa diterima")
			}
			if b == "event: "+events.TiketDibuat {
				return // berhasil
			}
		case <-batas:
			t.Fatal("peristiwa tiket.dibuat tidak diterima dalam 3 detik")
		}
	}
}
