# CHANGELOG

Format mengikuti [Keep a Changelog](https://keepachangelog.com/id-ID/1.1.0/) dan [Semantic Versioning](https://semver.org/lang/id/).

## [1.0.0] - 2026-11-25

### Ditambahkan
- Tiket gangguan dengan 6 kategori dan prioritas otomatis.
- Mesin status tiket: BARU, DITUGASKAN, PERJALANAN, PENANGANAN, SELESAI, DIBATALKAN, serta lepas regu.
- Pemilihan regu siaga terdekat dengan rumus haversine dan perkiraan waktu tempuh.
- Pencegahan dobel penugasan dengan mutex, diuji 100 goroutine bersamaan.
- Evaluasi SLA tiba dan pulih (AMAN, WASPADA, TERLAMPAUI, TERPENUHI, TIDAK_BERLAKU).
- Goroutine pengawas SLA yang mencatat peringatan sekali per tiket.
- Ringkasan dasbor: hitungan status, rata-rata waktu, persen tepat SLA.
- REST API dengan format galat seragam, batas body 64 KB, kunci API opsional, CORS.
- Server-Sent Events untuk pembaruan langsung.
- Penyimpanan memori dengan berkas JSON atomik dan rollback.
- Dasbor web dengan peta Leaflet, tertanam di binary lewat go:embed.
- Data demo fiktif (6 regu, 7 tiket) dan endpoint reset demo.
- Graceful shutdown yang ikut menutup koneksi SSE.
- 39 fungsi test (79 dengan sub-test), lolos race detector.
- Dokumen: PRD, arsitektur, UML (Mermaid + PNG), BPMN (.bpmn + .png), API, model data, rencana uji, panduan belajar Go, panduan menjalankan, GitHub, hosting, catatan wawancara.
- GitHub Actions (gofmt, vet, test -race, build), Dockerfile, render.yaml.
