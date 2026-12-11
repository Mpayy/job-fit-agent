Tujuan: setup project, buat struktur folder, instal stack yang di butuhkan lalu buat func construktornya.

Konteks: baca AGENTS.md bagian tech stack, struktur folder dan Konvensi Kode, untuk menlihat bagaimana struktur foldernya dan tech stack yang di gunakan serta aturan membuat construtornya

Batasan:
- jangan tambah dependency lain yang tidak ada di dalam tech stack
- ikuti setiap aturan pembuatan contruktornya dari konvensi code
- `internal/platform/ai` mendefinisikan DTO & interface `Client` (tanpa SDK AI), sedangkan `internal/extraction` mendefinisikan interface kebutuhannya sendiri yang memakai DTO dari `internal/platform/ai`
- `internal/jobs` dan `internal/extraction` pada tahap setup ini berupa skeleton (`model.go`, `errors.go`, `NewRepository`, `NewService`, `NewHandler`, serta wiring route di `cmd/api/main.go`)
- port default: API `8080`, PostgreSQL `5432`

kriteria selesai:
- semua lib inti terpasang, tanpa SDK AI, go mod tidy & go build ./... sukses
- Fungsi New... jelas & eksplisit, slog dipakai, DTO & interface di internal/platform/ai ada, X-API-Key pakai crypto/subtle, go test ./... lolos
- Dockerfile build sukses, docker compose up -d --build jalan stabil, DB terkoneksi & migrasi golang-migrate sukses

Output: tampilkan RENCANA dulu (file yang diubah, pendekatan, asumsi) serta alasannya, apakah itu di pengaruhi oleh file yang sudah kamu baca, biar nanti bisa saya revisi kalo ada kesalahan. dan tunggu persetujuan saya. Kalau ada yang ambigu, tanya maksimal 3 pertanyaan.