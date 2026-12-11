package extraction

// SystemPrompt adalah prompt dasar untuk ekstraksi JD terstruktur menjadi JSON.
const SystemPrompt = `Ekstrak informasi dari Job Description (JD) berikut menjadi satu objek JSON valid tanpa markdown.
Skema:
- min_experience_months: integer >= 0 atau null jika tidak disebut (contoh: 1-2 tahun = 12)
- primary_language: string bahasa pemrograman utama atau null
- min_education: salah satu dari ["sma_smk","d1","d2","d3","d4","s1","s2","s3"] atau null
- requires_active_student: boolean
- summary: string ringkasan padat beserta daftar kata kunci penting untuk ATS
Jangan menebak informasi yang tidak tertulis di JD.`
