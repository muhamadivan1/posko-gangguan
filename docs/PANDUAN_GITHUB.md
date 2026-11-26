# Panduan GitHub: dari Folder sampai Push

Semua perintah dijalankan di **Git Bash** dari dalam folder `posko-gangguan`. Setiap commit sudah diuji agar kode tetap bisa di-build pada titik itu.

## A. Persiapan (sekali per komputer)

```bash
git config --global user.name "Muhamad Ivan Fadilah"
git config --global user.email "muhammadivan174@gmail.com"
git config --global init.defaultBranch main
```

## B. Buat repository kosong di GitHub

1. Buka https://github.com/new
2. Repository name: `posko-gangguan`
3. Description: `Backend Go untuk penugasan regu gangguan distribusi dengan pemantauan SLA real-time (data fiktif, portofolio)`
4. Pilih **Public**.
5. **Jangan** centang "Add a README", ".gitignore", atau "license" (semuanya sudah ada di folder).
6. Klik **Create repository**.

## C. Cek dulu sebelum commit

```bash
cd ~/Documents/posko-gangguan
go test ./...
gofmt -l .        # harus tidak menampilkan apa-apa
git init
```

## D. Urutan commit

Salin blok per blok. Setiap blok = satu commit.

**Commit 1**

```bash
git add go.mod .gitignore .gitattributes LICENSE
git commit -m "chore: inisialisasi modul Go posko-gangguan"
```

**Commit 2**

```bash
git add internal/domain/errors.go internal/domain/tiket.go internal/domain/regu.go internal/domain/geo.go
git commit -m "feat(domain): tipe tiket, regu, koordinat, mesin status, dan galat"
```

**Commit 3**

```bash
git add internal/domain/sla.go internal/domain/domain_test.go
git commit -m "feat(domain): evaluasi SLA tiba dan pulih beserta test domain"
```

**Commit 4**

```bash
git add internal/store
git commit -m "feat(store): penyimpanan memori dengan berkas JSON atomik dan rollback"
```

**Commit 5**

```bash
git add internal/events
git commit -m "feat(events): broker publish/subscribe berbasis channel"
```

**Commit 6**

```bash
git add internal/seed
git commit -m "feat(seed): data demo fiktif enam regu dan tujuh tiket"
```

**Commit 7**

```bash
git add internal/service
git commit -m "feat(service): penugasan regu terdekat, status, ringkasan, dan pengawas SLA"
```

**Commit 8**

```bash
git add internal/httpapi
git commit -m "feat(httpapi): REST API, middleware, kunci API, dan Server-Sent Events"
```

**Commit 9**

```bash
git add web
git commit -m "feat(web): dasbor posko dengan peta Leaflet tertanam lewat go:embed"
```

**Commit 10**

```bash
git add cmd
git commit -m "feat(cmd): titik masuk aplikasi dengan graceful shutdown"
```

**Commit 11**

```bash
git add .github Dockerfile render.yaml Makefile
git commit -m "ci: GitHub Actions, Dockerfile, blueprint Render, dan Makefile"
```

**Commit 12**

```bash
git add docs/PRD.md docs/ARSITEKTUR.md docs/UML.md docs/uml docs/MODEL_DATA.md docs/API.md
git commit -m "docs: PRD, arsitektur, UML, model data, dan dokumentasi API"
```

**Commit 13**

```bash
git add docs/bpmn scripts/buat_bpmn.py
git commit -m "docs: BPMN proses penanganan gangguan (.bpmn dan .png)"
```

**Commit 14**

```bash
git add docs/RENCANA_UJI.md docs/BELAJAR_GO.md docs/PANDUAN_MENJALANKAN.md docs/PANDUAN_HOSTING.md docs/CATATAN_WAWANCARA.md scripts/demo.sh
git commit -m "docs: rencana uji, panduan belajar Go, menjalankan, hosting, dan catatan wawancara"
```

**Commit 15**

```bash
git add README.md CHANGELOG.md docs/PANDUAN_GITHUB.md
git commit -m "docs: README, CHANGELOG, dan panduan GitHub"
```

Pastikan tidak ada yang tertinggal:

```bash
git status
# harus: nothing to commit, working tree clean
```

Bila folder `data/` atau `posko.exe` muncul di `git status`, biarkan saja. Keduanya sudah diabaikan oleh `.gitignore` dan tidak akan ikut ter-push.

## E. Push ke GitHub

```bash
git remote add origin https://github.com/muhamadivan1/posko-gangguan.git
git push -u origin main
```

Saat diminta login, pilih **Sign in with your browser**.

Beri tanda versi:

```bash
git tag -a v1.0.0 -m "Posko Gangguan v1.0.0"
git push origin v1.0.0
```

## F. Setelah push

1. Buka tab **Actions**. Workflow **CI** harus hijau (gofmt, vet, test -race, build).
2. Di halaman repository, klik ikon gerigi di bagian **About**:
   - Website: alamat Render (setelah deploy)
   - Topics: `golang`, `rest-api`, `server-sent-events`, `concurrency`, `sla`, `dispatch`, `portfolio`
3. **Releases** → **Draft a new release** → pilih tag `v1.0.0` → judul "v1.0.0" → isi dengan bagian 1.0.0 dari CHANGELOG → **Publish release**.
4. Lanjut deploy: [PANDUAN_HOSTING.md](PANDUAN_HOSTING.md).

## G. Menambah tangkapan layar (opsional, disarankan)

Setelah aplikasi jalan di laptop (peta sudah tampil):

1. Ambil tangkapan layar dasbor, simpan sebagai `docs/img/dasbor.png`.
2. Tambahkan baris ini di README tepat di bawah judul:
   `![Dasbor Posko Gangguan](docs/img/dasbor.png)`
3. Commit:

```bash
git add docs/img/dasbor.png README.md
git commit -m "docs: tambah tangkapan layar dasbor"
git push
```

## H. Bila repository sudah terlanjur ada isinya

Bila saat membuat repository kamu sempat mencentang "Add a README", push pertama akan ditolak. Jalankan:

```bash
git pull origin main --allow-unrelated-histories
# bila terjadi konflik di README.md, pilih versi lokal:
git checkout --ours README.md
git add README.md
git commit -m "chore: gabungkan README awal GitHub"
git push -u origin main
```

## I. Kebiasaan commit berikutnya

Format pesan: `jenis(lingkup): ringkasan`

| Jenis | Dipakai untuk |
|---|---|
| `feat` | fitur baru |
| `fix` | perbaikan bug |
| `test` | menambah atau memperbaiki test |
| `docs` | dokumentasi |
| `refactor` | merapikan kode tanpa mengubah perilaku |
| `ci` | workflow, Docker, deploy |
| `chore` | hal kecil lain |

Contoh untuk latihan di BELAJAR_GO.md:

```bash
git add internal/domain/tiket.go internal/domain/domain_test.go
git commit -m "feat(domain): tambah kategori TRAFO_BERBUNYI"
git push
```
