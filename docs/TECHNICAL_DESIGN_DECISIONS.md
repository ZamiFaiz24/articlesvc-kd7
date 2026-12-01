# Technical Design Decisions

**Project:** Article Service\
**Build ID:** `kd7`\
**Module name:** `articlesvc-kd7`\
**Document status:** Draft --- initial design decisions\
**Last updated:** 1 December 2026

------------------------------------------------------------------------

## 1. Purpose

Dokumen ini mencatat keputusan teknis untuk pengerjaan Backend Engineer
Assessment. Tujuannya adalah menjelaskan pilihan desain, alasan
pemilihan, konsekuensi, serta hal-hal yang masih perlu divalidasi
melalui implementasi dan pengujian.

Keputusan dalam dokumen ini merupakan rancangan awal. Pilihan dapat
dievaluasi dan diubah apabila hasil implementasi, pengujian, atau query
plan menunjukkan bahwa pendekatan tersebut belum memenuhi kebutuhan.

### Prinsip pengerjaan

1.  **Start simple:** mulai dari pendekatan standar dan hindari
    kompleksitas yang belum terbukti diperlukan.
2.  **Understand before implementing:** pahami fungsi dan konsekuensi
    komponen sebelum mengimplementasikannya.
3.  **Measure before optimizing:** gunakan hasil pengujian dan
    pengukuran sebagai dasar optimasi.
4.  **Evaluate iteratively:** evaluasi desain setelah implementasi dan
    pengujian.
5.  **Document changes:** catat perubahan keputusan beserta alasan dan
    dampaknya.

------------------------------------------------------------------------

## 2. Assessment Scope and Requirements

Layanan yang dibuat adalah Article Service dengan endpoint utama:

  Method   Endpoint      Tujuan
  -------- ------------- --------------------------
  `POST`   `/articles`   Membuat artikel
  `GET`    `/articles`   Mengambil daftar artikel

Fitur pada `GET /articles`: - Mengurutkan artikel dari yang terbaru. -
Mendukung pencarian keyword pada `title` dan `body`. - Mendukung filter
berdasarkan nama author.

Kondisi data dan beban yang perlu diperhatikan: - Target skala sekitar
50 juta artikel. - Pertumbuhan sekitar 200 ribu artikel per hari. - Satu
akun sindikasi memiliki sekitar 30% artikel. - Banyak author memiliki
jumlah artikel yang relatif sedikit. - Nama author tidak unik. - Konten
artikel dapat menggunakan bahasa Indonesia maupun Inggris. - Sistem
bersifat read-heavy, dengan rasio baca:tulis sekitar 100:1. - Trafik
dapat mengalami lonjakan.

------------------------------------------------------------------------

## 3. Technology and API Design

### 3.1 Database and Search Engine

**Decision:** PostgreSQL digunakan sebagai database utama sekaligus
teknologi pencarian teks. Search engine eksternal tidak digunakan pada
implementasi awal.

**Rationale:** - Penyimpanan data dan pencarian berada dalam satu
sistem. - Tidak perlu mengelola sinkronisasi antara database utama dan
search engine eksternal. - Mengurangi jumlah komponen infrastruktur yang
harus disiapkan dan dipantau.

**Consequences and validation:** - Pencarian multilingual perlu
dirancang dan diuji secara khusus. - Performa query harus divalidasi
menggunakan data berskala besar dan query plan. - Kebutuhan search
engine eksternal dapat dievaluasi kembali jika PostgreSQL tidak memenuhi
kebutuhan setelah optimasi.

### 3.2 API Protocol

**Decision:** REST API dengan JSON.

Endpoint utama: - `POST /articles` - `GET /articles`

**Rationale:** - Sesuai dengan kebutuhan layanan pada assessment. -
Mudah diuji menggunakan HTTP client dan integration test. - Sederhana
untuk diintegrasikan dengan berbagai client.

------------------------------------------------------------------------

## 4. Database Schema

### 4.1 Initial Schema

**Decision:** menggunakan dua tabel yang saling berelasi melalui
`author_id`.

Nama tabel artikel mengikuti ketentuan assessment, yaitu `articles_kd7`.

#### `authors`

  Column   Initial type   Description
  -------- -------------- -------------------------------------
  `id`     `TEXT`         Primary key
  `name`   `TEXT`         Nama author; tidak diasumsikan unik

#### `articles_kd7`

  Column         Initial type   Description
  -------------- -------------- -----------------------------
  `id`           `TEXT`         Primary key
  `author_id`    `TEXT`         Foreign key ke `authors.id`
  `title`        `TEXT`         Judul artikel
  `body`         `TEXT`         Isi artikel
  `created_at`   `TIMESTAMP`    Waktu pembuatan artikel

Relasi: satu author dapat memiliki banyak artikel (*one-to-many*).

**Validation notes:** - Tipe dan constraint final akan ditetapkan dalam
migration. - `created_at` diperlakukan sebagai waktu pembuatan yang
immutable. - Ketentuan nama tabel `articles_kd7` harus dipertahankan.

### 4.2 Indexing Strategy

**Decision:** mulai dengan index standar B-tree. Partisi tabel belum
digunakan pada rancangan awal.

Kandidat index yang akan dievaluasi: - `authors(name)` untuk pencarian
author berdasarkan nama. - `articles_kd7(author_id)` untuk filter
artikel berdasarkan author. - Index yang mendukung urutan
`created_at DESC` dan tie-breaker `id DESC`. - Index gabungan untuk pola
filter author dan urutan artikel, jika query plan menunjukkan manfaat.

Index final tidak ditetapkan hanya berdasarkan perkiraan. Pilihan akan
diverifikasi menggunakan query yang benar-benar digunakan dan
`EXPLAIN (ANALYZE, BUFFERS)`.

**Trade-offs:** - Index dapat mempercepat pembacaan, tetapi menggunakan
ruang penyimpanan. - Index menambah biaya saat insert dan update. -
Distribusi data yang timpang, khususnya author dengan sekitar 30%
artikel, tetap harus diuji. - Partisi dapat dipertimbangkan kembali jika
hasil pengukuran menunjukkan kebutuhan.

------------------------------------------------------------------------

## 5. Author Filtering

**Decision:** pencarian berdasarkan nama author harus mendukung lebih
dari satu `author_id` untuk nama yang sama.

**Rationale:** nama author tidak unik. Memilih satu ID saja dapat
menyebabkan artikel milik author lain dengan nama identik tidak ikut
ditampilkan.

Alur: 1. API menerima parameter `author`. 2. Database mencari semua
`authors.id` yang cocok dengan nama tersebut. 3. Artikel diambil untuk
seluruh ID yang ditemukan.

Contoh query konseptual:

``` sql
SELECT a.*
FROM articles_kd7 AS a
WHERE a.author_id IN (
    SELECT au.id
    FROM authors AS au
    WHERE au.name = $1
);
```

Query final dapat disesuaikan setelah pola pagination dan query plan
ditetapkan.

**Ops Brief consideration:** pendekatan `LIMIT 1` pada pencarian author
tidak dipilih karena tidak memenuhi kebutuhan nama author yang tidak
unik.

------------------------------------------------------------------------

## 6. Multilingual Keyword Search

**Decision:** mempertahankan kebutuhan pencarian variasi kata dalam
bahasa Indonesia dan Inggris menggunakan PostgreSQL Full-Text Search
(FTS).

Contoh perilaku yang diharapkan: - Pencarian kata Indonesia dapat
menemukan bentuk kata terkait sesuai kemampuan konfigurasi pemrosesan
bahasa Indonesia. - Pencarian kata Inggris dapat menemukan variasi
gramatikal, misalnya `develop`, `develops`, `developed`, dan
`developing`.

**Rationale:** - `LIKE` atau `ILIKE` dapat mencari substring, tetapi
tidak otomatis melakukan stemming atau memahami variasi kata. - FTS
menyediakan mekanisme tokenisasi, normalisasi, dan pencarian berbasis
lexeme. - Kebutuhan pencarian yang dipilih adalah variasi kata dalam
masing-masing bahasa, bukan penerjemahan atau pencarian sinonim lintas
bahasa.

**Implementation considerations:** - PostgreSQL menyediakan konfigurasi
FTS bahasa Inggris. Dukungan stemming bahasa Indonesia perlu disediakan
melalui konfigurasi atau dictionary yang sesuai dan diverifikasi pada
environment implementasi. - Strategi pemrosesan teks Indonesia dan
Inggris harus ditentukan sebelum migration dan indexing dibuat. - Search
vector harus mencakup `title` dan `body`. - Indeks pencarian, misalnya
GIN, akan dievaluasi untuk mendukung query FTS. - Pengujian harus
menggunakan contoh teks Indonesia dan Inggris, termasuk variasi kata
yang memang didukung konfigurasi.

**Trade-offs and validation:** - Implementasi lebih kompleks daripada
`LIKE`. - Stemming tidak menjamin semua bentuk kata atau sinonim akan
cocok; hasilnya bergantung pada dictionary dan konfigurasi. - Pencarian
typo dan sinonim lintas bahasa tidak termasuk kebutuhan yang diputuskan
saat ini. - Akurasi dan performa harus diuji menggunakan dataset
campuran.

**Ops Brief consideration:** rekomendasi `LIKE '%q%'` dengan konfigurasi
English-only tidak dipilih karena tidak memenuhi kebutuhan variasi kata
Indonesia--Inggris yang dipertahankan.

------------------------------------------------------------------------

## 7. Pagination

**Decision:** menggunakan cursor-based pagination (keyset pagination),
bukan `LIMIT/OFFSET`.

Contoh bentuk request:

``` http
GET /articles?limit=20
GET /articles?limit=20&cursor=<opaque-cursor>
```

Urutan artikel:

``` sql
ORDER BY created_at DESC, id DESC
```

`id` digunakan sebagai tie-breaker ketika beberapa artikel memiliki
nilai `created_at` yang sama.

**Rationale:** - Lebih sesuai untuk navigasi berurutan pada dataset
besar. - Tidak perlu melewati sejumlah besar baris seperti pada OFFSET
untuk halaman yang jauh.

**Trade-offs and validation:** - Tidak mendukung lompatan langsung ke
nomor halaman dengan cara yang sama seperti offset pagination. - Cursor
harus divalidasi dan di-encode/decode secara konsisten. - Query
berikutnya harus menggunakan kondisi keyset yang sesuai dengan urutan
`created_at` dan `id`. - Perilaku ketika artikel baru masuk selama
pagination perlu diuji.

**Ops Brief consideration:** cursor pagination dipilih secara eksplisit,
sehingga rekomendasi `LIMIT/OFFSET` tidak digunakan.

------------------------------------------------------------------------

## 8. Article Updates and Search Consistency

**Decision:** jika artikel diperbarui, data artikel dan search vector
harus diperbarui secara synchronous dalam transaksi database yang sama.

Alur konseptual: 1. Mulai transaksi. 2. Perbarui kolom artikel. 3.
Perbarui atau hasilkan ulang search vector berdasarkan `title` dan
`body`. 4. Commit transaksi jika seluruh proses berhasil; rollback jika
terjadi kegagalan.

**Rationale:** - Menghindari kondisi ketika artikel sudah berubah tetapi
search vector masih berisi konten lama. - Tidak memerlukan background
worker khusus untuk sinkronisasi search index.

**Implementation options to evaluate:** - Generated column, jika
ekspresi dan konfigurasi FTS yang dibutuhkan kompatibel. - Database
trigger. - Pembaruan eksplisit melalui query aplikasi dalam transaksi.

Pilihan implementasi final ditetapkan setelah strategi multilingual FTS
dipastikan.

**Scope note:** endpoint update artikel bukan salah satu dari dua
endpoint utama yang disebutkan pada ruang lingkup awal. Mekanisme ini
tetap perlu diperhatikan karena assessment menyatakan bahwa `title` dan
`body` dapat diedit. Dukungan endpoint update akan mengikuti kontrak
yang benar-benar diminta assessment.

------------------------------------------------------------------------

## 9. Caching

**Decision:** tidak menggunakan caching pada implementasi awal.

**Rationale:** - Menjaga arsitektur tetap sederhana. - Menghindari
kompleksitas invalidasi cache. - Memudahkan pengukuran performa
PostgreSQL secara langsung.

**Evaluation criteria:** - Ukur performa query dan beban database. -
Identifikasi query berulang atau bottleneck yang dapat memperoleh
manfaat dari cache. - Pertimbangkan Redis hanya jika hasil pengukuran
menunjukkan kebutuhan.

------------------------------------------------------------------------

## 10. POST Validation and Idempotency

**Decision:** menggunakan validasi request standar tanpa idempotency key
pada implementasi awal.

Validasi awal: - Request body harus berupa JSON yang valid. -
`author_id` wajib dan harus merujuk ke author yang tersedia. - `title`
wajib dan tidak boleh kosong. - `body` wajib dan tidak boleh kosong.

Respons HTTP akan mengikuti kontrak API yang ditetapkan. Rancangan
awal: - `201 Created` untuk artikel yang berhasil dibuat. -
`400 Bad Request` untuk JSON atau request yang tidak dapat diparse. -
`422 Unprocessable Entity` untuk data yang gagal validasi. -
`500 Internal Server Error` untuk kesalahan internal yang tidak terduga.

**Trade-off:** request POST yang dikirim ulang oleh client dapat membuat
artikel duplikat karena belum ada mekanisme idempotency key. Hal ini
diterima untuk implementasi awal dan dapat dievaluasi jika kebutuhan
retry aman muncul.

------------------------------------------------------------------------

## 11. Testing Strategy

**Decision:** menggunakan unit test dan integration test. Load testing
belum menjadi prioritas awal.

### Unit tests

Menguji logika secara terisolasi, misalnya: - Validasi input. -
Pembuatan dan parsing cursor. - Pemrosesan parameter query. - Logika
aplikasi yang tidak memerlukan database nyata.

### Integration tests

Menguji interaksi aplikasi dengan PostgreSQL, misalnya: - Membuat
artikel. - Mengambil daftar artikel. - Pencarian keyword Indonesia dan
Inggris. - Filter author dengan nama yang sama tetapi ID berbeda. -
Cursor pagination. - Konsistensi search vector ketika artikel diedit.

**Tools awal:** - Go standard library `testing`. - `net/http/httptest`
untuk pengujian HTTP. - PostgreSQL untuk integration test.

**Assessment requirement:** pengujian query plan dengan dataset minimal
1.000.000 artikel tetap wajib dan terpisah dari unit/integration test
biasa. Dataset perlu mencakup satu author dengan sekitar 30% artikel,
beberapa author dengan nama sama, serta konten Indonesia dan Inggris.

Raw query plan yang perlu disimpan: - Unfiltered article listing. -
Filter untuk author dengan jumlah artikel besar. - Filter untuk author
dengan jumlah artikel long-tail. - Keyword search.

Catat jumlah baris dan spesifikasi mesin yang digunakan ketika benchmark
dijalankan. Load test dapat ditambahkan kemudian jika waktu dan hasil
evaluasi memungkinkan.

------------------------------------------------------------------------

## 12. Observability and Deployment

**Decision:** menggunakan basic observability dan Docker Compose.

### Basic observability

-   Application logging.
-   Logging untuk error dan HTTP status.
-   Pencatatan durasi pemrosesan request.
-   Konfigurasi aplikasi melalui environment variables.

Prometheus, Grafana, dan distributed tracing belum digunakan pada tahap
awal.

### Deployment and local environment

Docker Compose digunakan untuk menjalankan komponen aplikasi dan
PostgreSQL dalam environment yang konsisten.

**Trade-offs:** - Setup dan reproduksi environment lebih mudah. - Belum
tersedia dashboard metrics dan distributed tracing. - Observability
dapat ditingkatkan jika kebutuhan operasional dan hasil evaluasi
mengharuskannya.

------------------------------------------------------------------------

## 13. Initial Decision Summary

  -----------------------------------------------------------------------------
                           No. Area                       Initial decision
  ---------------------------- -------------------------- ---------------------
                             1 Database                   PostgreSQL

                             2 API protocol               REST API + JSON

                             3 Schema                     `authors` dan
                                                          `articles_kd7`

                             4 Indexing                   B-tree standar
                                                          terlebih dahulu;
                                                          final index
                                                          berdasarkan query
                                                          plan

                             5 Author filter              Multi-ID lookup

                             6 Keyword search             PostgreSQL FTS untuk
                                                          Indonesia dan Inggris

                             7 Pagination                 Cursor / keyset
                                                          pagination

                             8 Search consistency         Synchronous update
                                                          dalam transaksi

                             9 Caching                    Tidak menggunakan
                                                          cache pada tahap awal

                            10 POST validation            Validasi standar,
                                                          tanpa idempotency key

                            11 Testing                    Unit test +
                                                          integration test

                            12 Observability/deployment   Basic observability +
                                                          Docker Compose
  -----------------------------------------------------------------------------

------------------------------------------------------------------------

## 14. Open Items and Evaluation Checklist

Keputusan awal belum berarti implementasi telah terbukti memenuhi
target. Tinjau kembali hal-hal berikut setelah implementasi:

-   [ ] Verifikasi konfigurasi FTS untuk bahasa Indonesia dan Inggris.
-   [ ] Tentukan cara membentuk search vector dan GIN index.
-   [ ] Finalisasi B-tree index berdasarkan query yang digunakan.
-   [ ] Validasi query author multi-ID, termasuk author dengan data
    besar.
-   [ ] Validasi cursor pagination dengan urutan
    `created_at DESC, id DESC`.
-   [ ] Uji konsistensi search vector ketika `title` atau `body`
    berubah.
-   [ ] Jalankan unit test dan integration test.
-   [ ] Seed minimal 1.000.000 artikel dengan distribusi yang diminta.
-   [ ] Simpan raw query plan untuk empat skenario wajib.
-   [ ] Catat row count dan spesifikasi mesin untuk pengujian.
-   [ ] Evaluasi apakah caching, partisi, load testing, atau
    observability lanjutan diperlukan.

Setiap perubahan desain perlu dicatat dengan alasan, dampak, dan hasil
pengujian yang mendukungnya.

------------------------------------------------------------------------

## 15. Assessment and AI Usage Notes

-   **Source brief:** PDF parsed directly.
-   **Required module name:** `articlesvc-kd7`.
-   **Required article table name:** `articles_kd7`.
-   **Required README line:** `Build ID: kd7`.
-   Ketentuan penamaan tersebut harus dipenuhi dalam implementasi dan
    dokumentasi.

### Design decisions discussed

Keputusan desain dibahas satu per satu bersama assistant. Pilihan awal
yang dicatat dalam dokumen ini berasal dari keputusan kandidat dan masih
harus dipahami, diimplementasikan, serta divalidasi oleh kandidat.

### AI usage disclosure

AI digunakan untuk membantu memahami assessment, membandingkan
alternatif desain, dan menyusun catatan keputusan teknis.

Assessment meminta satu contoh kegagalan AI yang benar-benar terjadi,
disertai prompt, jawaban AI, bukti, dan tindakan koreksi. Bagian
tersebut **belum diisi** dalam dokumen ini. Jangan membuat contoh
hipotetis atau mengklaim kegagalan yang belum benar-benar terjadi. Catat
kejadian nyata beserta bukti ketika tersedia. Jika tidak ada kegagalan
AI yang dapat dibuktikan, jelaskan keadaan sebenarnya sesuai ketentuan
assessment.

Simpan tautan sesi AI yang relevan jika akan disertakan dalam
submission.
