#!/usr/bin/env bash
# Demo singkat API Posko Gangguan memakai curl.
# Pastikan aplikasi sudah jalan:  go run ./cmd/posko
# Pemakaian:  bash scripts/demo.sh [alamat]   (bawaan http://localhost:8080)

set -euo pipefail
B="${1:-http://localhost:8080}/api/v1"
KUNCI=(-H "X-API-Key: ${API_KEY:-}")

judul() { printf '\n\033[1;33m== %s ==\033[0m\n' "$1"; }
ambil_id() { sed -n 's/.*"id":"\(TKT-[0-9]*-[0-9]*\)".*/\1/p' | head -1; }

judul "1. Ringkasan awal"
curl -s "$B/ringkasan"; echo

judul "2. Buat tiket kabel putus"
ID=$(curl -s -X POST "$B/tiket" "${KUNCI[@]}" -H "Content-Type: application/json" \
  -d '{"pelapor":"Skrip Demo","alamat":"Jl. Demo Skrip No. 1","lat":-6.915,"lng":107.62,"kategori":"KABEL_PUTUS","penyulang":"PYL-03"}' | ambil_id)
echo "Tiket baru: $ID"

judul "3. Regu siaga terdekat"
curl -s "$B/tiket/$ID/kandidat?maks=3"; echo

judul "4. Tugaskan regu terdekat"
curl -s -X POST "$B/tiket/$ID/tugaskan" "${KUNCI[@]}" | head -c 300; echo " ..."

judul "5. Coba lompat ke SELESAI (harus ditolak 409)"
curl -s -w "\nHTTP %{http_code}\n" -X POST "$B/tiket/$ID/status" "${KUNCI[@]}" -d '{"status":"SELESAI"}'

for S in PERJALANAN PENANGANAN SELESAI; do
  judul "6. Status -> $S"
  curl -s -o /dev/null -w "HTTP %{http_code}\n" -X POST "$B/tiket/$ID/status" "${KUNCI[@]}" -d "{\"status\":\"$S\",\"catatan\":\"dari skrip demo\"}"
done

judul "7. Riwayat tiket"
curl -s "$B/tiket/$ID" | sed 's/.*"riwayat":\(\[.*\]\),"sla".*/\1/'; echo

judul "8. Ringkasan akhir"
curl -s "$B/ringkasan"; echo
