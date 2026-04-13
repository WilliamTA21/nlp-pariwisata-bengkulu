# Penjelasan Sistem Backend Wisata Bengkulu

## 1. Gambaran Umum Sistem

Backend Wisata Bengkulu merupakan layanan backend berbasis bahasa pemrograman Go yang dikembangkan untuk mendukung fitur informasi pariwisata pada super apps Diskominfotik Bengkulu. Sistem ini berfungsi sebagai penyedia data destinasi wisata yang disimpan pada database MySQL, kemudian mengolah data tersebut agar dapat ditampilkan kepada pengguna dalam bentuk daftar destinasi, rekomendasi destinasi terdekat, detail destinasi, serta ulasan pengguna.

Pengembangan backend ini dilakukan dengan pendekatan yang sederhana dan modular. Pendekatan tersebut dipilih agar struktur program lebih rapi, mudah dipelajari, mudah dikembangkan, dan mudah dijelaskan dalam laporan kerja praktek. Dengan demikian, sistem tetap memiliki pemisahan tanggung jawab antarbagian kode tanpa menggunakan arsitektur yang terlalu kompleks.

## 2. Tujuan Pengembangan Backend

Tujuan dari pengembangan backend ini adalah untuk menyediakan layanan yang mampu:

- menyajikan daftar destinasi wisata dari database
- menampilkan rekomendasi destinasi terdekat berdasarkan koordinat lokasi pengguna
- mendukung filter sederhana berdasarkan rating, harga tiket, dan jarak maksimum
- menampilkan detail destinasi beserta daftar ulasan
- menerima input ulasan pengguna dalam bentuk rating dan komentar
- memperbarui nilai rating rata-rata destinasi berdasarkan data ulasan

## 3. Teknologi yang Digunakan

Teknologi yang digunakan dalam pengembangan backend ini terdiri atas:

- Go sebagai bahasa pemrograman utama backend
- Fiber sebagai framework HTTP untuk menangani request dan response
- GORM sebagai ORM untuk mempermudah interaksi dengan database MySQL
- MySQL sebagai sistem manajemen basis data
- godotenv sebagai library untuk membaca konfigurasi dari file `.env`

Pemilihan teknologi tersebut didasarkan pada kebutuhan project yang mengutamakan kesederhanaan implementasi, performa yang cukup baik, serta kemudahan pemahaman bagi mahasiswa.

## 4. Struktur Sistem

Setelah proses refactor, struktur project dibagi ke dalam beberapa folder utama sesuai tanggung jawab masing-masing. Pembagian ini dilakukan agar kode program lebih terorganisasi dan tidak menumpuk dalam satu file.

### 4.1 `main.go`

File `main.go` berfungsi sebagai titik awal aplikasi. Pada file ini dilakukan proses pembacaan file `.env`, inisialisasi koneksi database, pembuatan aplikasi Fiber, pendaftaran route, dan menjalankan server. Dengan pendekatan ini, file utama hanya berisi proses bootstrap aplikasi dan tidak lagi memuat logic bisnis.

### 4.2 `config/db.go`

File ini bertanggung jawab untuk melakukan koneksi ke database MySQL. Nilai host, port, username, password, dan nama database dibaca dari environment variable sehingga konfigurasi database tidak ditulis secara langsung di dalam kode program.

### 4.3 `models/destinasi.go`

File ini berisi model data destinasi yang merepresentasikan tabel `destinasi` pada database. Model ini digunakan untuk proses pengambilan data destinasi dari database dan pengiriman data tersebut ke response API.

### 4.4 `models/ulasan.go`

File ini berisi model data ulasan yang merepresentasikan tabel `ulasan`. Model ini digunakan untuk membaca data ulasan yang sudah ada serta menyimpan ulasan baru dari pengguna.

### 4.5 `handlers/destinasi.go`

File ini berisi logic utama dari endpoint API. Seluruh proses seperti validasi input, pengambilan data dari database, pengolahan data, penghitungan jarak, pengurutan data, serta pembentukan response JSON dilakukan pada bagian handler.

### 4.6 `utils/distance.go`

File ini berisi fungsi utilitas untuk menghitung jarak antara lokasi pengguna dan lokasi destinasi menggunakan rumus Haversine. Pemisahan fungsi ini bertujuan agar perhitungan jarak tidak bercampur dengan handler.

### 4.7 `routes/routes.go`

File ini digunakan untuk mendaftarkan seluruh endpoint API yang tersedia pada backend. Dengan pemisahan route, struktur kode menjadi lebih rapi dan lebih mudah ditelusuri.

## 5. Alur Kerja Backend

Alur kerja backend secara umum dapat dijelaskan sebagai berikut:

1. aplikasi dijalankan melalui file `main.go`
2. sistem membaca konfigurasi dari file `.env`
3. sistem membuat koneksi ke database MySQL
4. route API didaftarkan ke aplikasi Fiber
5. frontend mengirim request ke endpoint yang sesuai
6. handler memproses request, melakukan validasi, mengambil atau mengolah data, lalu mengirim response JSON

Alur tersebut menunjukkan bahwa backend berperan sebagai penghubung antara frontend dan database, sekaligus melakukan pengolahan data yang diperlukan sebelum data dikirimkan kepada pengguna.

## 6. Penjelasan Fitur Utama

### 6.1 Menampilkan Daftar Destinasi

Fitur ini diakses melalui endpoint `GET /api/destinasi`. Fungsi utama endpoint ini adalah menampilkan daftar destinasi wisata yang tersimpan di database. Endpoint ini dapat digunakan sebagai list default ketika pengguna tidak memberikan akses lokasi.

Selain itu, endpoint ini juga mendukung filter dan pengurutan sederhana, yaitu:

- `min_rating`
- `max_harga`
- `sort_by`
- `order`

Apabila parameter pengurutan tidak diberikan, sistem akan menampilkan data berdasarkan rating tertinggi sehingga dapat mewakili daftar destinasi populer atau default.

### 6.2 Menampilkan Destinasi Terdekat

Fitur ini diakses melalui endpoint `GET /api/terdekat`. Endpoint ini digunakan untuk menampilkan destinasi wisata yang paling dekat dengan lokasi pengguna.

Tahapan proses pada fitur ini adalah:

1. backend menerima parameter query `lat` dan `lng`
2. backend memvalidasi format angka dan rentang nilai koordinat
3. backend mengambil data destinasi dari database
4. backend menghitung jarak antara lokasi pengguna dan setiap destinasi menggunakan rumus Haversine
5. hasil jarak dibulatkan hingga dua angka di belakang koma
6. data diurutkan dari jarak yang paling dekat ke yang paling jauh
7. response dikirim dalam format JSON

Endpoint ini juga mendukung filter tambahan berupa `min_rating`, `max_harga`, dan `max_jarak`.

### 6.3 Menampilkan Detail Destinasi

Fitur ini diakses melalui endpoint `GET /api/destinasi/:id`. Endpoint ini digunakan untuk mengambil informasi detail satu destinasi berdasarkan ID. Data yang ditampilkan mencakup nama wisata, deskripsi, alamat, koordinat, harga tiket, jam buka, rating, foto, serta daftar ulasan yang terkait dengan destinasi tersebut.

### 6.4 Menambahkan Ulasan Destinasi

Fitur ini diakses melalui endpoint `POST /api/destinasi/:id/ulasan`. Endpoint ini digunakan untuk menyimpan ulasan pengguna dalam bentuk rating, komentar, atau keduanya.

Setelah ulasan berhasil disimpan, sistem akan menghitung ulang nilai rata-rata rating pada tabel destinasi. Dengan demikian, rating yang tampil pada detail destinasi dan daftar destinasi akan selalu mengikuti data ulasan terbaru.

## 7. Validasi Input

Validasi input diterapkan untuk mencegah kesalahan data yang masuk ke sistem. Beberapa validasi yang digunakan dalam backend ini antara lain:

- parameter `lat` harus berupa angka dan berada pada rentang `-90` sampai `90`
- parameter `lng` harus berupa angka dan berada pada rentang `-180` sampai `180`
- parameter `min_rating` harus berada pada rentang `0` sampai `5`
- parameter `rating` pada ulasan harus berada pada rentang `1` sampai `5`
- parameter `max_harga` dan `max_jarak` tidak boleh bernilai negatif
- ID destinasi harus berupa angka positif
- body request untuk ulasan harus memiliki format yang valid

Penerapan validasi ini bertujuan untuk menjaga konsistensi data dan mencegah terjadinya error akibat input yang tidak sesuai.

## 8. Error Handling

Backend ini menggunakan format response error yang konsisten agar memudahkan frontend dalam membaca hasil proses. Bentuk response error yang digunakan adalah sebagai berikut:

```json
{
  "success": false,
  "message": "Pesan error"
}
```

Beberapa kondisi error yang ditangani oleh sistem antara lain:

- parameter query tidak valid
- body request tidak valid
- data destinasi tidak ditemukan
- proses query database gagal

Dengan pendekatan ini, sistem dapat memberikan informasi kesalahan secara jelas dan terstruktur.

## 9. Kesesuaian dengan Flowchart

Berdasarkan flowchart sistem wisata yang digunakan pada project ini, implementasi backend Go saat ini telah mencakup bagian-bagian utama, yaitu:

- menampilkan list destinasi default ketika lokasi pengguna tidak digunakan
- menampilkan list destinasi terdekat ketika lokasi pengguna tersedia
- mendukung filter dan pengurutan data destinasi
- menampilkan detail destinasi
- menerima rating dan komentar dari pengguna

Adapun bagian chatbot belum diimplementasikan pada backend Go ini karena pada flowchart komponen tersebut ditempatkan sebagai service NLP atau FastAPI yang terpisah dari layanan backend wisata utama.

## 10. Alasan Pemilihan Desain Sederhana

Sistem ini tidak menggunakan arsitektur yang terlalu kompleks seperti clean architecture penuh, repository layer terpisah, atau service layer berlapis. Keputusan tersebut diambil karena beberapa pertimbangan:

- skala project masih relatif kecil
- fokus utama adalah keterbacaan kode dan kemudahan penjelasan
- struktur modular sederhana sudah cukup untuk memisahkan tanggung jawab antarbagian
- pendekatan ini lebih sesuai untuk kebutuhan project mahasiswa dan laporan kerja praktek

Dengan demikian, sistem tetap memiliki struktur yang rapi tanpa menambah kompleksitas yang tidak diperlukan.

## 11. Kesimpulan

Berdasarkan hasil refactor yang telah dilakukan, backend Wisata Bengkulu menjadi lebih terstruktur dibandingkan kondisi awal. Pemisahan tanggung jawab file telah membuat kode program lebih mudah dibaca dan dipelihara. Selain itu, konfigurasi database sudah dipindahkan ke file `.env`, validasi input menjadi lebih baik, error handling menjadi lebih konsisten, dan alur endpoint menjadi lebih sesuai dengan flowchart sistem.

Secara keseluruhan, backend ini telah memenuhi kebutuhan utama project, yaitu menyediakan layanan informasi destinasi wisata yang sederhana, rapi, mudah dipahami, dan layak digunakan sebagai bahan implementasi serta penjelasan dalam laporan kerja praktek.
