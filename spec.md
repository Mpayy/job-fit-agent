# Spec: Job Hunter (MVP)

## 1. Masalah
- Email LinkedIn masuk sekitar 4-5 per hari dan bercampur: lowongan baru, "pekerjaan serupa", koneksi, iklan. Satu email lowongan bisa memuat hingga sekitar 10 lowongan.
- Judul lowongan tidak mewakili syarat sebenarnya. Ada lowongan tanpa kata "senior" di judul yang tetap meminta pengalaman lebih dari 3 tahun.
- Membaca JD satu per satu melelahkan, dan lowongan yang sama muncul berulang di email berbeda.
- Pengguna kadang lupa sudah melamar ke mana, dan saat dipanggil interview tidak punya catatan syarat perusahaan tersebut.
- JD perlu diubah jadi bahan untuk menyesuaikan CV agar cocok dengan sistem ATS.

## 2. Pengguna
Satu pengguna: pemilik aplikasi, pencari kerja/magang backend (Go). Pada MVP aplikasi diakses lewat Postman. Tidak ada multi-user, registrasi, atau peran.

## 3. Fitur MVP
| ID | Fitur | Hasil |
|----|-------|-------|
| F1 | Ambil lowongan baru dari Gmail | Daftar lowongan baru, tanpa duplikat dan tanpa "senior"; email ditandai sudah dibaca |
| F2 | Lihat lowongan tersimpan | Daftar (dengan filter) dan detail lowongan |
| F3 | Ekstrak JD | Pengguna menempelkan teks JD, AI menghasilkan data terstruktur + rangkuman, disimpan |
| F4 | Lihat hasil ekstraksi | Hasil ekstraksi terbaru untuk satu lowongan |

**Kriteria berhasil MVP**
- Satu kali memanggil F1 menghasilkan daftar lowongan yang bersih dari duplikat.
- Dari hasil F3, pengguna bisa memutuskan melamar atau skip tanpa membaca ulang JD penuh.
- Lowongan dan hasil ekstraksinya bisa dibuka lagi kapan saja, misalnya saat ada panggilan interview.

## 4. Yang Sengaja Tidak Dibuat
| Item | Alasan singkat |
|------|----------------|
| Skor atau rekomendasi otomatis (auto-skip berdasarkan JD) | Keputusan melamar tetap manual, aturan pengguna masih berubah |
| Pencatat lamaran, status, riwayat, pengingat | Pasca-MVP |
| Bot Telegram dan cron job | Pasca-MVP, setelah aplikasi stabil dan dideploy |
| Mengambil JD dari link (scraping) | Melanggar ketentuan LinkedIn dan rapuh. JD ditempel manual |
| Pengirim email selain alert LinkedIn | Menambah aturan penyaring, ditunda |
| Multi-user, login, frontend | Pengguna tunggal, antarmuka Postman |
| Redis, RabbitMQ, MongoDB | Belum ada kebutuhan nyata di MVP |
| Training atau fine-tuning model | Cukup prompt dengan keluaran JSON |
| Menyimpan isi email mentah | Berisi data pribadi, dan tidak dibutuhkan |
| Pencocokan CV otomatis dengan JD | Di luar lingkup, CV belum menjadi data aplikasi |

## 5. Entitas Data
**Job (lowongan):** satu baris per lowongan, diidentifikasi oleh ID LinkedIn.
Atribut: ID LinkedIn, judul, perusahaan, lokasi (opsional), link kanonik, referensi email sumber, waktu email diterima, alasan disaring (opsional).

**JDExtraction (hasil ekstraksi):** hasil AI atas satu teks JD untuk satu Job. Satu Job boleh punya banyak ekstraksi (riwayat).
Atribut: teks JD asli, pengalaman minimal dalam bulan (opsional), bahasa utama (opsional), pendidikan minimal (opsional), syarat mahasiswa aktif, rangkuman, nama model, waktu dibuat.

**Relasi:** Job 1 - N JDExtraction.

**Bukan entitas:** email (hanya direferensikan lewat ID pesan) dan pengguna (tunggal, tanpa tabel).

**Pasca-MVP:** Application (lamaran) menempel ke Job tanpa mengubah dua entitas di atas.

## 6. Aturan Bisnis
| ID | Aturan |
|----|--------|
| BR-01 | Sumber hanya email Gmail berlabel job-alerts, berstatus belum dibaca dari pengirim alert LinkedIn (alamat dikonfigurasi). Email lain tidak disentuh. |
| BR-02 | Satu email dipecah jadi lowongan satuan. Identitas lowongan adalah ID LinkedIn yang diambil dari link. |
| BR-03 | URL disimpan dalam bentuk kanonik yang dibentuk ulang dari ID. Parameter pelacakan dari email dibuang. |
| BR-04 | Judul yang mengandung kata utuh "senior" (tidak peka huruf besar/kecil) disaring. Ini aturan teks biasa tanpa AI. Kata lain seperti "sr" (termasuk "sr.") dan "lead" ikut disaring (disimpan sebagai 'senior'). |
| BR-05 | Lowongan yang disaring tetap disimpan beserta alasannya, supaya tidak dievaluasi ulang dan bisa diaudit. |
| BR-06 | Lowongan yang ID-nya sudah ada tidak dimunculkan lagi, apa pun statusnya. |
| BR-07 | Email ditandai sudah dibaca hanya setelah lowongannya tersimpan di database. |
| BR-08 | Email yang tidak bisa diparse tidak ditandai sudah dibaca dan dilaporkan di respons. |
| BR-09 | JD hanya diterima sebagai teks tempelan pengguna. Aplikasi tidak mengambil halaman lowongan. |
| BR-10 | Hasil ekstraksi berisi: `min_experience_months`, `primary_language`, `min_education`, `requires_active_student`, `summary`. Konversi pengalaman: "6 bulan" = 6, "minimal 3 tahun" = 36, "1-2 tahun" = 12 (batas bawah). |
| BR-11 | AI tidak boleh menebak. Informasi yang tidak ada di JD menjadi `null` (atau `false` untuk `requires_active_student`), bukan 0. |
| BR-12 | Ekstraksi boleh diulang untuk lowongan yang sama. Setiap hasil disimpan, dan `GET` mengembalikan yang terbaru. |
| BR-13 | Keputusan melamar sepenuhnya manual. Aplikasi tidak memberi skor atau rekomendasi. |
| BR-14 | Semua endpoint hanya untuk pemilik dan butuh API key. |

## 7. Edge Case
| ID | Situasi | Perilaku |
|----|---------|----------|
| EC-01 | Format email LinkedIn berubah, parser tidak menemukan lowongan | Email dibiarkan belum dibaca, dilaporkan di `skipped_emails` (`PARSE_FAILED`) |
| EC-02 | Sebagian item di satu email gagal diparse (judul atau ID kosong) | Item itu dilewati, item lain tetap diproses |
| EC-03 | Lowongan yang sama muncul di beberapa email, atau dua kali dalam satu email | Hanya satu baris tersimpan, sisanya dihitung duplikat |
| EC-04 | Antrean belum dibaca sangat banyak (misalnya run pertama) | Dibatasi `max_emails`, respons memberi `has_more: true` |
| EC-05 | Token Gmail kedaluwarsa atau dicabut | Error `GMAIL_AUTH_REQUIRED`, tidak ada data berubah |
| EC-06 | Gagal menandai email dibaca setelah data tersimpan | `warnings` berisi `MARK_READ_FAILED`. Aman: email diproses ulang pada run berikutnya dan duplikat diabaikan |
| EC-07 | Dua `POST /jobs/fetch` bersamaan | Yang kedua ditolak `409 FETCH_IN_PROGRESS` |
| EC-08 | Server mati di tengah fetch | Email yang belum ditandai dibaca diproses ulang dengan aman |
| EC-09 | Teks JD kosong atau lebih dari 20.000 karakter | `400 INVALID_REQUEST` atau `400 JD_TOO_LONG` |
| EC-10 | Keluaran AI bukan JSON atau melanggar skema | Diulang sekali, lalu `502 AI_INVALID_OUTPUT`. Tidak ada yang tersimpan |
| EC-11 | AI timeout atau terkena batas pemakaian | `504 AI_TIMEOUT` atau `503 AI_RATE_LIMITED`. Tidak ada yang tersimpan |
| EC-12 | JD tidak menyebut pengalaman atau pendidikan | Nilainya `null`, bukan 0 |
| EC-13 | Ekstraksi diminta untuk ID lowongan yang tidak ada | `404 JOB_NOT_FOUND` |
| EC-14 | Lowongan "senior" yang sebenarnya cocok | Tetap bisa dilihat lewat `GET /jobs?include_filtered=true` |
| EC-15 | Lowongan sudah kedaluwarsa di LinkedIn | Tidak berpengaruh, data dan teks JD sudah tersimpan lokal |

## 8. Hal yang Belum Diketahui
- Alamat email pengirim persis untuk "Pemberitahuan Pekerjaan LinkedIn". Cek dari email asli, lalu isi di konfigurasi.
- Penyedia AI dan batas harian tier gratisnya.
- Struktur HTML email asli. Siapkan 2-3 contoh email nyata (data pribadi dibersihkan) sebagai fixture test parser.