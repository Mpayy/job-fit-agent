# Design: Job Hunter (MVP)

Dokumen ini mengikuti `spec.md` dan `AGENTS.md`. Kalau ada yang bertentangan, tanya dulu sebelum mengubah.

## 1. Skema Database (PostgreSQL)
Semua waktu bertipe `TIMESTAMPTZ` dan disimpan dalam UTC. Skema hanya berubah lewat migration.

### Tabel `jobs`
| Kolom | Tipe | Aturan |
|-------|------|--------|
| `id` | BIGINT identity | PK |
| `linkedin_job_id` | TEXT | NOT NULL, UNIQUE |
| `title` | TEXT | NOT NULL |
| `company` | TEXT | NOT NULL |
| `location` | TEXT | NULL |
| `url` | TEXT | NOT NULL, bentuk kanonik `https://www.linkedin.com/jobs/view/<linkedin_job_id>` |
| `source_email_id` | TEXT | NOT NULL, ID pesan Gmail |
| `email_received_at` | TIMESTAMPTZ | NOT NULL |
| `filtered_reason` | TEXT | NULL, CHECK IN (`'senior'`). NULL berarti ditampilkan dan filtered_reason senior juga dipakai sebagai kategori untuk kata senior, sr, dan lead.|
| `created_at` | TIMESTAMPTZ | NOT NULL, DEFAULT now() |

Index: UNIQUE `linkedin_job_id` (otomatis), dan `created_at DESC` untuk daftar.

Catatan:
- Lowongan yang disaring tetap disimpan agar tidak dievaluasi ulang (BR-05, BR-06).
- `linkedin_job_id` bertipe TEXT agar tidak bergantung pada format angkanya.
- `url` dibentuk ulang dari ID, parameter pelacakan dari email tidak disimpan (BR-03).

### Tabel `jd_extractions`
| Kolom | Tipe | Aturan |
|-------|------|--------|
| `id` | BIGINT identity | PK |
| `job_id` | BIGINT | NOT NULL, FK `jobs(id)` ON DELETE CASCADE |
| `jd_text` | TEXT | NOT NULL, teks JD asli |
| `min_experience_months` | INTEGER | NULL, CHECK >= 0. NULL berarti tidak disebut |
| `primary_language` | TEXT | NULL |
| `min_education` | TEXT | NULL, CHECK IN (`'sma_smk'`,`'d1'`,`'d2'`,`'d3'`,`'d4'`,`'s1'`,`'s2'`,`'s3'`) |
| `requires_active_student` | BOOLEAN | NOT NULL, DEFAULT false |
| `summary` | TEXT | NOT NULL, rangkuman utuh untuk edit CV/ATS |
| `model` | TEXT | NOT NULL, nama model AI yang dipakai |
| `created_at` | TIMESTAMPTZ | NOT NULL, DEFAULT now() |

Index: `(job_id, created_at DESC)`.

Catatan:
- Satu lowongan boleh punya banyak ekstraksi. Yang terbaru dipakai `GET` (BR-12).
- Pengalaman disimpan dalam bulan supaya "kurang dari 1 tahun" bisa dibedakan.

### Skema keluaran AI (kontrak internal di `extraction/prompt.go`)
AI wajib mengembalikan satu objek JSON: `min_experience_months` (integer atau null), `primary_language` (string atau null), `min_education` (salah satu nilai enum di atas atau null), `requires_active_student` (boolean), `summary` (string tidak kosong, memuat juga daftar kata kunci penting untuk ATS). Aplikasi memvalidasi tipe dan enum sebelum menyimpan. Informasi yang tidak ada di JD harus null (BR-11).

### Pasca-MVP
Tabel `applications` (FK ke `jobs`) dan riwayat statusnya ditambahkan tanpa mengubah dua tabel di atas.

## 2. Kontrak API

### Konvensi
- JSON, UTF-8. Waktu format RFC 3339 (UTC). ID numerik.
- Semua endpoint wajib header `X-API-Key`.
- Sukses: `{"data": ...}`, ditambah `meta` untuk daftar.
- Error: `{"error": {"code": "KODE", "message": "pesan"}}`. Logika klien bergantung pada `code`, bukan `message`.
- Ukuran body maksimal 64 KB.

### `POST /jobs/fetch`
Tarik email baru, pecah, saring, simpan, lalu tandai dibaca.

Request (body opsional):
```json
{ "max_emails": 20 }
```
`max_emails`: default 20, rentang 1-50.

Response `200`:
```json
{
  "data": {
    "new_jobs": [
      {
        "id": 12,
        "linkedin_job_id": "4123456789",
        "title": "Software Engineer Intern",
        "company": "Contoh Corp",
        "location": "Jakarta Selatan",
        "url": "https://www.linkedin.com/jobs/view/4123456789",
        "email_received_at": "2026-12-09T03:12:00Z"
      }
    ],
    "summary": {
      "emails_processed": 4,
      "emails_skipped": 1,
      "jobs_found": 31,
      "jobs_new": 6,
      "jobs_filtered": 3,
      "jobs_duplicate": 22
    },
    "skipped_emails": [{ "message_id": "18c2...", "reason": "PARSE_FAILED" }],
    "warnings": [{ "message_id": "18c3...", "code": "MARK_READ_FAILED" }],
    "has_more": false
  }
}
```
Definisi hitungan: `jobs_found` = semua lowongan yang berhasil diparse. `jobs_new` = baru tersimpan dan tidak disaring (isi `new_jobs`). `jobs_filtered` = baru tersimpan tetapi disaring. `jobs_duplicate` = `jobs_found` dikurangi yang baru tersimpan.

Error: `400 INVALID_REQUEST`, `401 UNAUTHORIZED`, `409 FETCH_IN_PROGRESS`, `502 GMAIL_AUTH_REQUIRED`, `502 GMAIL_UNAVAILABLE`.

### `GET /jobs`
Query: `limit` (default 20, maks 100), `offset` (default 0), `company` (cocok sebagian, tidak peka huruf besar/kecil), `has_extraction` (`true`/`false`), `include_filtered` (default `false`). Urutan tetap `created_at DESC`.

Response `200`:
```json
{
  "data": [
    {
      "id": 12,
      "linkedin_job_id": "4123456789",
      "title": "Software Engineer Intern",
      "company": "Contoh Corp",
      "location": "Jakarta Selatan",
      "url": "https://www.linkedin.com/jobs/view/4123456789",
      "email_received_at": "2026-12-09T03:12:00Z",
      "filtered_reason": null,
      "has_extraction": true
    }
  ],
  "meta": { "limit": 20, "offset": 0, "total": 57 }
}
```
Error: `400 INVALID_REQUEST`, `401 UNAUTHORIZED`.

### `GET /jobs/:id`
Response `200`: objek lowongan seperti di atas, ditambah `latest_extraction` (objek ekstraksi atau `null`).
Error: `400 INVALID_REQUEST` (ID bukan angka), `401 UNAUTHORIZED`, `404 JOB_NOT_FOUND`.

### `POST /jobs/:id/extraction`
Request:
```json
{ "jd_text": "Kami mencari Backend Engineer dengan pengalaman Go ..." }
```
`jd_text`: wajib, tidak kosong setelah di-trim, maksimal 20.000 karakter.

Response `201`:
```json
{
  "data": {
    "id": 5,
    "job_id": 12,
    "min_experience_months": null,
    "primary_language": "Go",
    "min_education": "s1",
    "requires_active_student": false,
    "summary": "Ringkasan JD beserta kata kunci ATS ...",
    "model": "nama-model",
    "created_at": "2026-12-09T04:05:00Z"
  }
}
```
Error: `400 INVALID_REQUEST`, `400 JD_TOO_LONG`, `401 UNAUTHORIZED`, `404 JOB_NOT_FOUND`, `413 PAYLOAD_TOO_LARGE`, `502 AI_UNAVAILABLE`, `502 AI_INVALID_OUTPUT`, `503 AI_RATE_LIMITED`, `504 AI_TIMEOUT`.

### `GET /jobs/:id/extraction`
Response `200`: objek ekstraksi terbaru (bentuk sama seperti response `POST`).
Error: `400 INVALID_REQUEST`, `401 UNAUTHORIZED`, `404 JOB_NOT_FOUND`, `404 EXTRACTION_NOT_FOUND`.

### Daftar kode error
| Code | HTTP | Kapan |
|------|------|-------|
| `INVALID_REQUEST` | 400 | Body, query, atau ID tidak valid |
| `JD_TOO_LONG` | 400 | `jd_text` lebih dari 20.000 karakter |
| `UNAUTHORIZED` | 401 | `X-API-Key` hilang atau salah |
| `JOB_NOT_FOUND` | 404 | Lowongan tidak ada |
| `EXTRACTION_NOT_FOUND` | 404 | Lowongan belum punya ekstraksi |
| `FETCH_IN_PROGRESS` | 409 | Ada proses fetch lain yang sedang berjalan |
| `PAYLOAD_TOO_LARGE` | 413 | Body lebih dari 64 KB |
| `INTERNAL_ERROR` | 500 | Kesalahan tak terduga (detail hanya di log) |
| `GMAIL_AUTH_REQUIRED` | 502 | Token Gmail tidak berlaku, jalankan ulang otorisasi |
| `GMAIL_UNAVAILABLE` | 502 | Gmail API gagal atau tidak terjangkau |
| `AI_UNAVAILABLE` | 502 | Layanan AI gagal atau tidak terjangkau |
| `AI_INVALID_OUTPUT` | 502 | Keluaran AI tidak sesuai skema setelah satu kali ulang |
| `AI_RATE_LIMITED` | 503 | Terkena batas pemakaian penyedia AI |
| `AI_TIMEOUT` | 504 | Panggilan AI melewati batas waktu |

## 3. Model Auth

### Akses API: API key tunggal
- Header `X-API-Key`. Nilai dari env `API_KEY`, minimal 32 karakter acak. Aplikasi menolak start jika kosong atau lebih pendek.
- Dibandingkan dengan perbandingan waktu-konstan (`crypto/subtle`). Salah atau hilang menghasilkan `401 UNAUTHORIZED`. Key tidak pernah ditulis di log.
- Dev: server bind ke `127.0.0.1`. Setelah deploy: wajib HTTPS lewat reverse proxy, key tidak boleh lewat HTTP biasa.
- Tidak ada tabel user, login, atau JWT.

### Akses Gmail: OAuth2
- Scope hanya `https://www.googleapis.com/auth/gmail.modify` (perlu untuk menandai dibaca).
- Otorisasi dilakukan sekali lewat CLI terpisah `cmd/gmailauth`, bukan endpoint API.
- Token disimpan di file `GMAIL_TOKEN_PATH` dengan izin `0600`. Client secret di `GMAIL_CREDENTIALS_PATH`. Keduanya di luar git, dan di Docker lewat volume.
- Refresh otomatis oleh `oauth2` token source. Token hasil refresh ditulis kembali ke file.
- Token tidak berlaku (`invalid_grant`, dicabut, kedaluwarsa) menghasilkan `GMAIL_AUTH_REQUIRED`. Tidak ada data yang berubah. Pengguna menjalankan ulang CLI.
- Catatan operasional: jika OAuth consent screen berstatus "Testing" untuk pengguna External, refresh token kedaluwarsa setiap 7 hari. Ubah ke "In production" (akan muncul peringatan aplikasi belum diverifikasi, wajar untuk pemakaian pribadi), lalu otorisasi ulang agar token baru terbit.

### Variabel lingkungan
| Variabel | Fungsi |
|----------|--------|
| `API_KEY` | Kunci akses API |
| `LOG_LEVEL` | level log yang ingin di tampilkan |
| `DATABASE_URL` | Koneksi Postgres |
| `GMAIL_CREDENTIALS_PATH` | Lokasi client secret OAuth |
| `GMAIL_TOKEN_PATH` | Lokasi file token |
| `GMAIL_ALERT_SENDER` | Alamat email pengirim alert LinkedIn, dan mendukung beberapa alamat di pisahkan dengan koma |
| `AI_PROVIDER`, `AI_API_KEY`, `AI_MODEL` | Konfigurasi penyedia AI (belum diputuskan) |

## 4. Batas Transaksi
Prinsip:
1. Tidak ada panggilan jaringan (Gmail, AI) di dalam transaksi database.
2. Satuan transaksi di fetch adalah satu email.
3. Efek samping eksternal (menandai dibaca) hanya setelah commit berhasil.
4. Semua penulisan idempoten, jadi mengulang proses aman.

### Alur `POST /jobs/fetch`
1. Ambil lock proses dengan `TryLock`. Gagal berarti `409 FETCH_IN_PROGRESS`.
2. Gmail: daftar pesan `label:job-alerts is:unread (from:... OR from:...)` dari `GMAIL_ALERT_SENDER`, maksimal `max_emails`. Jika masih ada sisa, `has_more: true`.
3. Untuk tiap email, berurutan:
   1. Ambil isi dan parse jadi daftar lowongan (tanpa DB). Gagal atau nol lowongan: masukkan ke `skipped_emails`, biarkan belum dibaca, lanjut ke email berikutnya.
   2. Terapkan filter "senior", "sr", dan "lead" di memori dan hilangkan ID ganda dalam email yang sama.
   3. **Transaksi:** `INSERT ... ON CONFLICT (linkedin_job_id) DO NOTHING RETURNING` untuk semua lowongan email itu, lalu `COMMIT`. Baris yang dikembalikan adalah yang benar-benar baru. Error database menghentikan run dengan `500 INTERNAL_ERROR`. Email yang sudah selesai sebelumnya tetap aman.
   4. Setelah commit: tandai email sudah dibaca. Gagal berarti tambahkan ke `warnings` dan lanjut.
4. Lepas lock dan kembalikan respons.

### Alur `POST /jobs/:id/extraction`
1. Validasi ID dan body, lalu cek lowongan ada. Ini hanya pembacaan, tanpa transaksi panjang.
2. Panggil AI (timeout 60 detik), tanpa transaksi terbuka. Keluaran tidak valid: ulang sekali.
3. Validasi keluaran terhadap skema.
4. Satu `INSERT` ke `jd_extractions` (satu statement, atomik). Jika AI gagal, tidak ada yang tersimpan. Teks JD ikut tersimpan hanya bersama hasil yang valid.

### Operasi baca
`GET` bersifat read-only dan tidak memakai transaksi eksplisit.

### Konkurensi dan batas waktu
- Lock proses untuk fetch cukup untuk satu instance. Constraint UNIQUE adalah pengaman terakhir. Jika kelak berjalan multi-instance, ganti dengan advisory lock Postgres.
- Ekstraksi paralel diperbolehkan, karena hanya menambah baris.
- Timeout: Gmail 30 detik per panggilan, AI 60 detik, total fetch 120 detik. `WriteTimeout` server HTTP harus lebih besar dari 120 detik.