// Program posko adalah titik masuk aplikasi Posko Gangguan.
//
// CATATAN BELAJAR GO
//   - Program yang bisa dijalankan wajib berada di "package main" dan punya
//     fungsi main(). Folder cmd/<nama> adalah konvensi untuk program.
//   - Kode di folder internal/ hanya boleh diimpor oleh modul ini sendiri.
//     Compiler Go menolak bila modul lain mencoba mengimpornya.
//
// Menjalankan:   go run ./cmd/posko
// Membangun:     go build -o posko ./cmd/posko
package main

import (
	"context"
	"errors"
	"log/slog"
	"net"
	"net/http"
	"os"
	"os/signal"
	"strconv"
	"syscall"
	"time"

	"github.com/muhamadivan1/posko-gangguan/internal/events"
	"github.com/muhamadivan1/posko-gangguan/internal/httpapi"
	"github.com/muhamadivan1/posko-gangguan/internal/service"
	"github.com/muhamadivan1/posko-gangguan/internal/store"
	"github.com/muhamadivan1/posko-gangguan/web"
)

// versi bisa diganti saat build:
//
//	go build -ldflags "-X main.versi=1.0.1" ./cmd/posko
var versi = "1.0.0"

// konfigurasi dibaca dari environment variable (pola "12-factor app").
// Render, Docker, dan hampir semua platform hosting memakai cara ini.
type konfigurasi struct {
	Port        string
	BerkasData  string
	KunciAPI    string
	CORSOrigin  string
	ModeDemo    bool
	IntervalSLA time.Duration
	LogJSON     bool
}

func bacaKonfigurasi() konfigurasi {
	return konfigurasi{
		Port:        env("PORT", "8080"),
		BerkasData:  env("DATA_FILE", "data/posko.json"),
		KunciAPI:    os.Getenv("API_KEY"),
		CORSOrigin:  os.Getenv("CORS_ORIGIN"),
		ModeDemo:    envBool("DEMO_MODE", true),
		IntervalSLA: envDurasi("SLA_INTERVAL", 30*time.Second),
		LogJSON:     os.Getenv("LOG_FORMAT") == "json",
	}
}

func main() {
	// Pola umum: main() hanya memanggil jalankan() dan menangani error-nya.
	// Dengan begitu jalankan() bisa memakai "return err" seperti fungsi biasa
	// dan semua defer di dalamnya tetap berjalan.
	if err := jalankan(); err != nil {
		slog.Error("aplikasi berhenti karena error", "err", err)
		os.Exit(1)
	}
}

func jalankan() error {
	cfg := bacaKonfigurasi()

	// slog adalah logger terstruktur bawaan Go (sejak 1.21).
	var handler slog.Handler = slog.NewTextHandler(os.Stdout, nil)
	if cfg.LogJSON {
		handler = slog.NewJSONHandler(os.Stdout, nil)
	}
	log := slog.New(handler)

	// 1. Penyimpanan.
	path := cfg.BerkasData
	if path == "memori" {
		path = "" // tidak menulis ke disk sama sekali
	}
	db, terisi, err := store.BaruMemori(path)
	if err != nil {
		return err
	}

	// 2. Broker peristiwa dan service.
	broker := events.BaruBroker(32)
	svc := service.Baru(db, service.Opsi{Penerbit: broker, Log: log})

	// 3. Isi data demo bila penyimpanan masih kosong.
	if !terisi {
		if err := svc.IsiDataDemo(); err != nil {
			return err
		}
	}

	// 4. Context yang otomatis BATAL saat menerima Ctrl+C (SIGINT) atau
	//    SIGTERM (sinyal yang dikirim Render/Docker saat mematikan aplikasi).
	ctx, batal := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer batal()

	// 5. Goroutine pengawas SLA. Kata kunci "go" menjalankan fungsi secara
	//    bersamaan (concurrent) tanpa menunggu fungsi itu selesai.
	go svc.JalankanPengawasSLA(ctx, cfg.IntervalSLA)

	// 6. Server HTTP dengan batas waktu. Tanpa batas waktu, klien nakal bisa
	//    menahan koneksi selamanya (serangan "slowloris").
	api := httpapi.Baru(svc, broker, httpapi.Konfigurasi{
		Versi:      versi,
		KunciAPI:   cfg.KunciAPI,
		CORSOrigin: cfg.CORSOrigin,
		ModeDemo:   cfg.ModeDemo,
		Statis:     web.Statis(),
	}, log)

	srv := &http.Server{
		Addr:              ":" + cfg.Port,
		Handler:           api.Handler(),
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       15 * time.Second,
		WriteTimeout:      30 * time.Second, // SSE menghapus batas ini untuk dirinya sendiri
		IdleTimeout:       120 * time.Second,
		// BaseContext membuat context setiap request berasal dari ctx.
		// Saat Ctrl+C, koneksi SSE yang terbuka ikut menerima sinyal batal
		// sehingga Shutdown tidak perlu menunggu sampai batas waktunya habis.
		BaseContext: func(net.Listener) context.Context { return ctx },
	}

	// ListenAndServe bersifat BLOCKING (tidak kembali sampai server mati),
	// jadi kita jalankan di goroutine dan kirim error-nya lewat channel.
	galatServer := make(chan error, 1)
	go func() {
		log.Info("Posko Gangguan berjalan",
			"alamat", "http://localhost:"+cfg.Port, "versi", versi,
			"data", cfg.BerkasData, "demo", cfg.ModeDemo, "kunci_api", cfg.KunciAPI != "")
		galatServer <- srv.ListenAndServe()
	}()

	// Tunggu salah satu: server error, atau sinyal berhenti.
	select {
	case err := <-galatServer:
		if !errors.Is(err, http.ErrServerClosed) {
			return err
		}
	case <-ctx.Done():
		log.Info("sinyal berhenti diterima, mematikan server dengan rapi")
	}

	// 7. GRACEFUL SHUTDOWN: berhenti menerima koneksi baru, beri waktu
	//    maksimal 10 detik untuk request yang sedang berjalan.
	ctxMati, batalMati := context.WithTimeout(context.Background(), 10*time.Second)
	defer batalMati()
	if err := srv.Shutdown(ctxMati); err != nil {
		return err
	}
	log.Info("server berhenti")
	return nil
}

// env membaca environment variable dengan nilai bawaan.
func env(kunci, bawaan string) string {
	if v := os.Getenv(kunci); v != "" {
		return v
	}
	return bawaan
}

func envBool(kunci string, bawaan bool) bool {
	v, err := strconv.ParseBool(os.Getenv(kunci))
	if err != nil {
		return bawaan
	}
	return v
}

func envDurasi(kunci string, bawaan time.Duration) time.Duration {
	// time.ParseDuration mengerti format seperti "30s", "2m", "1h30m".
	v, err := time.ParseDuration(os.Getenv(kunci))
	if err != nil || v <= 0 {
		return bawaan
	}
	return v
}
