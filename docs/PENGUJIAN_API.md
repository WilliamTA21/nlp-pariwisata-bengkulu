# Panduan Pengujian API

Dokumen ini digunakan untuk menguji endpoint backend wisata setelah server berjalan.

## Prasyarat

Pastikan hal berikut sudah siap:

- MySQL aktif
- database `db_pariwisata_bengkulu` sudah diimport
- file `.env` sudah sesuai
- server dijalankan dengan `go run main.go`

Base URL default:

```text
http://localhost:8080
```

Catatan untuk PowerShell:

- gunakan `curl.exe` agar tidak bentrok dengan alias `curl` bawaan PowerShell

## Skenario Uji 1: Ambil Semua Destinasi

Tujuan:

- memastikan endpoint daftar destinasi berjalan

Perintah:

```powershell
curl.exe http://localhost:8080/api/destinasi
```

Hasil yang diharapkan:

- status sukses
- field `success` bernilai `true`
- field `data` berisi array destinasi

## Skenario Uji 2: Ambil Semua Destinasi dengan Filter

Tujuan:

- memastikan filter rating, harga, dan sorting berjalan

Perintah:

```powershell
curl.exe "http://localhost:8080/api/destinasi?min_rating=4&max_harga=30000&sort_by=rating&order=desc"
```

Hasil yang diharapkan:

- status sukses
- data hanya berisi destinasi yang sesuai filter
- urutan data mengikuti parameter sorting

## Skenario Uji 3: Ambil Destinasi Terdekat

Tujuan:

- memastikan perhitungan Haversine dan sorting jarak berjalan

Perintah:

```powershell
curl.exe "http://localhost:8080/api/terdekat?lat=-3.8000&lng=102.2600"
```

Hasil yang diharapkan:

- status sukses
- setiap item memiliki field `jarak_km`
- data terurut dari jarak terdekat ke yang lebih jauh

## Skenario Uji 4: Ambil Destinasi Terdekat dengan Filter

Tujuan:

- memastikan filter rating, harga, dan jarak maksimum pada endpoint terdekat berjalan

Perintah:

```powershell
curl.exe "http://localhost:8080/api/terdekat?lat=-3.8000&lng=102.2600&min_rating=4&max_harga=30000&max_jarak=10"
```

Hasil yang diharapkan:

- status sukses
- data hanya berisi destinasi dalam batas filter
- semua nilai `jarak_km` tidak melebihi `10`

## Skenario Uji 5: Validasi Error Koordinat

Tujuan:

- memastikan validasi input endpoint terdekat berjalan

Perintah:

```powershell
curl.exe "http://localhost:8080/api/terdekat?lat=abc&lng=102.2600"
```

Hasil yang diharapkan:

- response error
- field `success` bernilai `false`
- message menjelaskan bahwa parameter tidak valid

## Skenario Uji 6: Ambil Detail Destinasi

Tujuan:

- memastikan detail destinasi dan ulasan bisa diambil

Perintah:

```powershell
curl.exe http://localhost:8080/api/destinasi/1
```

Hasil yang diharapkan:

- status sukses
- field `data.destinasi` berisi detail destinasi
- field `data.ulasan` berisi array ulasan

## Skenario Uji 7: Tambah Ulasan Destinasi

Tujuan:

- memastikan user dapat menambahkan rating atau komentar

Perintah:

```powershell
curl.exe -X POST http://localhost:8080/api/destinasi/1/ulasan -H "Content-Type: application/json" -d "{\"nama_user\":\"Budi\",\"rating\":5,\"komentar\":\"Tempatnya bagus dan nyaman\"}"
```

Hasil yang diharapkan:

- status sukses
- ulasan baru tersimpan
- response menampilkan data ulasan yang baru dibuat

## Skenario Uji 8: Validasi Error Ulasan

Tujuan:

- memastikan input ulasan tidak valid ditolak

Perintah:

```powershell
curl.exe -X POST http://localhost:8080/api/destinasi/1/ulasan -H "Content-Type: application/json" -d "{\"nama_user\":\"Budi\",\"rating\":10,\"komentar\":\"Tes\"}"
```

Hasil yang diharapkan:

- response error
- field `success` bernilai `false`
- message menjelaskan bahwa rating harus pada rentang `1` sampai `5`

## Checklist Pengujian

Gunakan checklist berikut saat demo atau penulisan laporan:

- server berhasil dijalankan
- koneksi database berhasil
- endpoint daftar destinasi berhasil
- filter dan sorting berhasil
- endpoint destinasi terdekat berhasil
- validasi `lat` dan `lng` berhasil
- endpoint detail destinasi berhasil
- endpoint tambah ulasan berhasil
- validasi rating ulasan berhasil

## Catatan untuk Laporan

Pada laporan kerja praktek, hasil pengujian bisa ditulis dalam bentuk tabel yang memuat:

- nama pengujian
- endpoint
- input
- output yang diharapkan
- output aktual
- status berhasil atau gagal

Dokumen ini bisa dijadikan dasar untuk menyusun tabel pengujian tersebut.
