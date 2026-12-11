Tujuan: mengambil dan meyediakan token Oauth2, untuk melakukan komunikasi dengan Gmail API

Konteks:
- baca AGENTS.md untuk mengetahui lib yang di gunakan di project ini, serta aturan kerjanya
- baca design.md untuk mengetahui hak akses apa saja yang di butuhkan dan sifat tokennya

Batasan:
- jangan tambah dependency lain yang tidak ada di dalam tech stack
- ikuti setiap aturan pembuatan contruktornya dari konvensi code

Kriteria Selesai:
- `cmd/gmailauth` menggunakan server HTTP lokal sementara untuk menangkap OAuth2 callback (`access_type=offline` & `prompt=consent` + validasi `state`), tanpa memerlukan `API_KEY` atau `DATABASE_URL`
- mendapatkan token dari oauth2 dan di tulis di `token.json` dengan izin `0600`
- wrapper `oauth2.TokenSource` di `internal/platform/gmail` otomatis memperbarui `token.json` jika token mendekati atau sudah kadaluwarsa, dan memetakan token tidak berlaku ke `ErrAuthRequired`

Output: rencana sudah disetujui; lanjutkan implementasi dan verifikasi (`go build`, `go vet`, `go test -race`).