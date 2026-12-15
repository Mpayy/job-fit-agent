# AGENTS.md

## Tentang Proyek
Aplikasi backend pribadi untuk membantu mencari kerja. Aplikasi membaca email notifikasi lowongan LinkedIn di Gmail, menyaring lowongan, lalu merangkum JD dengan AI sebagai bahan menyesuaikan CV (ATS). Dipakai sendiri. Antarmuka MVP adalah REST API yang dipanggil lewat Postman.

Dokumen sumber: `spec.md` (masalah, aturan bisnis BR-xx, edge case EC-xx) dan `design.md` (skema DB, kontrak API, auth, batas transaksi). Baca keduanya sebelum mengerjakan fitur yang dibahas di sana. Jika ada yang bertentangan dengan dokumen ini, tanya dulu.

### Lingkup MVP
1. `POST /jobs/fetch`: baca email belum dibaca dari pengirim "LinkedIn", dan "Pemberitahuan Pekerjaan LinkedIn", email tersebut sudah di beri label "job-alerts". pecah jadi lowongan satuan, saring, simpan, kembalikan lowongan baru, lalu tandai email sudah dibaca.
2. `GET /jobs` dan `GET /jobs/:id`: lihat lowongan tersimpan.
3. `POST /jobs/:id/extraction`: terima teks JD yang ditempel pengguna, panggil AI, simpan hasilnya.
4. `GET /jobs/:id/extraction`: lihat hasil ekstraksi terbaru.

Kontrak lengkap (request, response, kode error) ada di `design.md`.

### Di Luar Lingkup (jangan dikerjakan kecuali diminta)
Redis, RabbitMQ, MongoDB, bot Telegram, cron job, pencatat lamaran, frontend, login/JWT, scraping halaman lowongan dari link, dan pengirim email selain "LinkedIn dan Pemberitahuan Pekerjaan LinkedIn".

### Aturan Bisnis Kritis (ringkasan, rujukan lengkap di `spec.md`)
- Judul yang mengandung kata utuh "senior", "sr", dan "lead" disaring dengan aturan teks biasa (tanpa AI). Lowongan yang disaring tetap disimpan beserta `filtered_reason` (BR-04, BR-05).
- ID LinkedIn adalah identitas lowongan dan kunci unik. Yang sudah ada tidak dimunculkan lagi (BR-02, BR-06).
- Email ditandai sudah dibaca hanya setelah lowongannya tersimpan. Email yang gagal diparse dibiarkan belum dibaca (BR-07, BR-08).
- Ekstraksi: pengalaman dalam bulan, informasi yang tidak ada di JD adalah `null` (bukan 0), dan AI tidak boleh menebak (BR-10, BR-11).
- Output AI harus JSON dengan skema tetap dan divalidasi di Go sebelum disimpan. Jika AI gagal, tidak ada yang tersimpan.
- Keputusan melamar tetap manual: tidak ada skor atau rekomendasi (BR-13).

## Tech Stack
- Language: Go 1.26.4 (samakan dengan `go.mod`)
- Router: `github.com/gin-gonic/gin`
- Database: PostgreSQL lewat `gorm.io/gorm` + `gorm.io/driver/postgres`
- Logger: `log/slog`
- Config: `github.com/spf13/viper`
- Gmail: `google.golang.org/api/gmail/v1` + `golang.org/x/oauth2/google` (scope `gmail.modify`)
- Parsing email: `github.com/PuerkitoBio/goquery`
- Migrasi database: `golang-migrate`
- Testing: `testify` + `mockery`
- Kontainer: Docker + Docker Compose
- Auth API: API key tunggal lewat header `X-API-Key`, dibandingkan dengan `crypto/subtle`
- AI: penyedia belum diputuskan. Akses hanya lewat interface di `internal/platform/ai`. Jangan menambah SDK tanpa konfirmasi.

## Struktur Folder
```
cmd/
  api/
    main.go              # rakit dependensi manual (tanpa Wire)
  gmailauth/
    main.go              # CLI otorisasi Gmail sekali jalan
internal/
  config/                # Viper
  jobs/                  # modul lowongan
    handler.go
    service.go
    repository.go
    model.go
    errors.go            # sentinel error modul
    filter.go            # aturan "senior"
    parser/
      linkedin_alerts.go
      testdata/          # contoh email (data pribadi dibersihkan)
  extraction/            # modul ekstraksi JD
    handler.go
    service.go
    repository.go
    model.go
    errors.go
    prompt.go            # prompt + skema JSON
  platform/              # adaptor eksternal dan utilitas lintas modul
    database/            # koneksi Postgres
    gmail/               # OAuth, baca, tandai dibaca, token yang ditulis balik
    ai/                  # klien penyedia AI
    middleware/          # auth API key
    httpx/               # format respons sukses dan error bersama
  mocks/                 # hasil generate Mockery
migrations/
.dockerignore
.gitignore
.mockery.yml
Dockerfile
docker-compose.yml
.env.example
AGENTS.md
spec.md
design.md
```

## Konvensi Kode
1. **Arsitektur:** modular monolith, dipecah per fitur. Alur wajib `Handler -> Service -> Repository`.
   - Handler tipis: bind dan validasi input, panggil Service, petakan error. Tanpa logika bisnis. Dilarang memanggil Repository langsung.
   - Service dilarang meng-import `gin`, `gorm`, atau SDK Gmail/AI. Akses lewat interface.
   - Antar-modul hanya lewat interface kecil. Dilarang membaca tabel milik modul lain.
2. **Interface:** didefinisikan di package pemakainya, bukan di package implementasi. Kecil (1-3 method). Jangan pakai prefix `I` (gunakan `JobRepo`, bukan `IJobRepo`).
3. **Context:** `ctx context.Context` wajib jadi parameter pertama di Service, Repository, dan semua klien eksternal (Gmail, AI). Handler memakai `c.Request.Context()`. Beri timeout pada panggilan AI dan Gmail (angkanya di `design.md`). Jangan simpan `ctx` di struct.
4. **Dependency Injection:** constructor `NewNamaStruct(...)`, terima interface, kembalikan pointer struct. Logger dan config di-inject lewat constructor. Semua dirakit di `main.go`.
5. **Error Handling:**
   - Wrap dengan konteks: `fmt.Errorf("gagal menyimpan lowongan: %w", err)`.
   - Sentinel error ada per modul di `errors.go` (contoh: `ErrJobNotFound`). Periksa dengan `errors.Is` / `errors.As`.
   - Repository mengubah `gorm.ErrRecordNotFound` menjadi sentinel error modulnya.
   - Mapping error ke HTTP status dan `code` hanya di Handler, lewat helper `httpx`, mengikuti tabel kode error di `design.md`. Pesan error internal jangan dikirim ke klien.
   - Tangani error sekali: di-log atau di-return, jangan keduanya.
6. **Database dan Transaksi:**
   - Skema hanya berubah lewat file migration `golang-migrate`.
   - Transaksi dibuka di dalam method Repository (satu method = satu unit atomik), bukan di Service atau Handler.
   - Tidak ada panggilan jaringan (Gmail, AI) di dalam transaksi. Di fetch, satu transaksi per email, dan email ditandai dibaca setelah commit.
   - Penulisan harus idempoten (`ON CONFLICT DO NOTHING` untuk lowongan).
7. **Auth dan Keamanan:**
   - Semua endpoint memakai middleware API key. Bandingkan dengan `crypto/subtle`, jangan `==`.
   - Rahasia (API key, token OAuth, client secret, kunci AI) hanya dari env atau file di luar git. Jangan pernah dicatat di log.
   - Token Gmail disimpan di file berizin `0600`. Token hasil refresh ditulis kembali.
8. **Logging:** `slog` terstruktur (key-value). Jangan pernah mencatat isi email, teks JD, token, atau kredensial.
9. **Penamaan:**
   - File: `snake_case.go` (contoh: `linkedin_alerts.go`).
   - Package: huruf kecil, singkat, tanpa underscore. Hindari `util` dan `common`.
   - Struct dan method: `PascalCase` untuk exported, `camelCase` untuk unexported.
10. **Testing:** table-driven test, diletakkan di samping kodenya (`xxx_test.go`). Test parser memakai fixture di `parser/testdata/`. Mock Gmail dan AI dengan Mockery (jangan edit file mock manual). Unit test tidak boleh memanggil jaringan.
11. **Bahasa:** identifier dalam bahasa Inggris. Komentar dan pesan error internal dalam Bahasa Indonesia.

## Perintah Penting
- Run dev: `go run ./cmd/api`
- Otorisasi Gmail (sekali, atau saat token tidak berlaku): `go run ./cmd/gmailauth`
- Build: `go build ./...`
- Vet: `go vet ./...`
- Run test: `go test -race ./...`
- Tidy modules: `go mod tidy`
- Jalankan stack lokal: `docker compose up -d`
- Migrasi naik: `migrate -path migrations -database "$DATABASE_URL" up`
- Buat migrasi baru: `migrate create -ext sql -dir migrations -seq nama_migrasi`
- Generate mock: `mockery`

## Larangan (Strict Rules)
- JANGAN gunakan `panic()` untuk error handling biasa. Boleh hanya untuk kegagalan startup di `main`.
- JANGAN gunakan `fmt.Println` atau paket `log` untuk logging; selalu gunakan `slog`.
- JANGAN menyimpan state atau koneksi DB dalam global variable.
- JANGAN menambah dependency pihak ketiga baru tanpa konfirmasi terlebih dahulu.
- JANGAN gunakan `AutoMigrate` dan JANGAN mengedit file migration yang sudah ada. Buat migration baru.
- JANGAN memanggil Gmail atau AI di dalam transaksi database.
- JANGAN commit rahasia (`.env`, `credentials.json`, token OAuth). Pastikan semuanya ada di `.gitignore`.
- JANGAN melakukan scraping halaman LinkedIn.
- JANGAN mengerjakan hal di luar lingkup MVP atau melakukan refactor besar tanpa diminta.

## Alur Kerja Agent
- Baca `spec.md` dan `design.md` sebelum mengerjakan fitur yang dibahas di sana, lalu baca file kode terkait. Kerjakan satu langkah kecil dalam satu waktu.
- Sebelum menyatakan selesai, `go build ./...`, `go vet ./...`, dan `go test -race ./...` harus lolos.
- Jika ada yang ambigu atau bertentangan dengan dokumen ini, `spec.md`, atau `design.md`, tanya dulu. Jangan menebak.
- Akhiri dengan ringkasan singkat: apa yang diubah dan kenapa.