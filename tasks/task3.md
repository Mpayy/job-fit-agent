Tujuan: mengambil dan menampilkan list lowongan terbaru dari Gmail tanpa duplikat dan tanpa "senior"/"sr"/"lead", lalu menandai email yang berhasil diproses menjadi sudah dibaca.

Konteks:
- baca AGENTS.md dan batas transaksi pada design.md

Batasan & Keputusan Final:
- hanya buat fitur `POST /jobs/fetch`, jangan buat fitur lainnya di luar scope task ini
- label Gmail yang diambil adalah `job-alerts` dengan status belum dibaca (`is:unread`)
- pengirim email dikonfigurasi lewat `GMAIL_ALERT_SENDER` (mendukung beberapa alamat dipisahkan koma, contoh: `jobs-noreply@linkedin.com,jobalerts-noreply@linkedin.com`), query Gmail: `label:job-alerts is:unread (from:... OR from:...)`
- penyaringan judul menyaring kata utuh `senior`, `sr` (termasuk `sr.`), dan `lead` (tidak peka huruf besar/kecil); di database kolom `filtered_reason` tetap disimpan sebagai `'senior'` tanpa migrasi DB baru
- parser email LinkedIn memakai struktur `data-test-id="job-card"` (dengan fallback berbasis anchor link) dan melewati link header `"Pekerjaan yang serupa dengan ..."`
- logging memakai 4 level standar `slog` (`DEBUG`, `INFO`, `WARN`, `ERROR`) yang dapat diatur lewat `LOG_LEVEL`, tanpa mencatat isi email, token, atau kredensial
- ikuti setiap aturan dari konvensi kode untuk membuat method atau func-nya
- jangan sampai credential dan token terpublish (`.gitignore`, `.dockerignore`, bind mount di `docker-compose.yml`)

Kriteria Selesai:
- saat hit endpoint `POST /jobs/fetch`, berhasil menampilkan lowongan baru yang belum pernah tersimpan di DB (berdasarkan `linkedin_job_id`) dari semua pengirim `GMAIL_ALERT_SENDER` berlabel `job-alerts` yang belum dibaca, lalu menandai email yang sudah diproses menjadi sudah dibaca
- log terstruktur menampilkan email mana yang diproses (`message_id`, `from`), lowongan mana berasal dari email mana (`source_email_id`), serta status `new`/`filtered`/`duplicate`/`PARSE_FAILED`/`MARK_READ_FAILED`
- fixture test di `internal/jobs/parser/testdata/` sudah bersih dari header email, token URL, dan informasi pribadi
- `go build ./...`, `go vet ./...`, dan `go test -race ./...` lolos
