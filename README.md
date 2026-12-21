# LAPORAN PRAKTIKUM GO
# SISTEM PENYEWAAN KENDARAAN

## 1. Deskripsi Proyek

Program Sistem Penyewaan Kendaraan merupakan proyek praktikum menggunakan bahasa pemrograman Go.

Proyek ini dibuat untuk mempelajari konsep Object-Oriented Programming (OOP) dalam Go, khususnya Struct, Method, Embedding, dan Composition.

Pada proyek ini terdapat tiga struct utama, yaitu:

- `Kendaraan` sebagai struct dasar.
- `Mobil` sebagai struct yang menggunakan embedding.
- `Motor` sebagai struct yang menggunakan composition dengan field biasa.

## 2. Struktur Folder

```text
penyewaan-kendaraan-pertemuan-2/
│
├── kendaraan/
│   ├── kendaraan.go
│   ├── mobil.go
│   └── motor.go
│
├── main.go
├── go.mod
├── compose.yaml
└── README.md
```

## 3. Diagram Struktur Program

```mermaid
classDiagram
    class Kendaraan {
        -string id
        -string nama
        -string jenis
        -int hargaSewa
        -bool tersedia
        +Nama() string
        +HargaSewa() int
        +Tersedia() bool
        +Label() string
        +Info() string
    }

    class Mobil {
        +Kendaraan
        -int jumlahPintu
        +Label() string
    }

    class Motor {
        -Kendaraan kendaraan
        -int kapasitasCC
        +Label() string
        +Info() string
        +Nama() string
        +HargaSewa() int
        +Tersedia() bool
    }

    Mobil --> Kendaraan : embedding
    Motor --> Kendaraan : field biasa

    note for Kendaraan "Constructor: NewKendaraan()"
    note for Mobil "Constructor: NewMobil()"
    note for Motor "Constructor: NewMotor()"
```

### Penjelasan Diagram

**A. Kendaraan**

Struct `Kendaraan` merupakan struct dasar yang menyimpan informasi umum kendaraan:

- ID kendaraan.
- Nama kendaraan.
- Jenis kendaraan.
- Harga sewa.
- Status ketersediaan.

Struct ini memiliki beberapa method, seperti `Nama()`, `HargaSewa()`, `Tersedia()`, `Label()`, dan `Info()`.

**B. Mobil**

Struct `Mobil` menggunakan embedding dengan menyisipkan struct `Kendaraan`.

```go
type Mobil struct {
    Kendaraan
    jumlahPintu int
}
```

Dengan embedding, field dan method milik `Kendaraan` dapat diakses melalui objek `Mobil` tanpa harus menuliskan ulang seluruh method tersebut.

Mobil juga memiliki method khusus `Label()` untuk menampilkan nama mobil beserta jumlah pintunya.

**C. Motor**

Struct `Motor` menggunakan composition dengan menyimpan `Kendaraan` sebagai field biasa.

```go
type Motor struct {
    kendaraan   Kendaraan
    kapasitasCC int
}
```

Karena menggunakan field biasa, method dari `Kendaraan` tidak otomatis dipromosikan. Oleh karena itu, diperlukan forwarding method untuk meneruskan pemanggilan method ke field `kendaraan`.

Motor memiliki method khusus `Label()` untuk menampilkan nama motor beserta kapasitas mesinnya.

## 4. Perbedaan Embedding dan Composition

| Embedding | Composition |
|---|---|
| Menyisipkan struct secara langsung | Menyimpan struct sebagai field biasa |
| Method dapat dipromosikan | Method tidak otomatis dipromosikan |
| Akses anggota lebih ringkas | Akses anggota lebih eksplisit |
| Contoh: `Kendaraan` | Contoh: `kendaraan Kendaraan` |

Embedding di Go bukan inheritance seperti pada Java. Struct yang menggunakan embedding tidak otomatis menjadi tipe dari struct yang di-embed.

## 5. Hasil Pengujian Program

### A. Data Mobil

| Keterangan | Nilai |
|---|---|
| ID | M001 |
| Nama | McLaren 720S |
| Jenis | Mobil |
| Harga sewa | Rp30.000.000 |
| Jumlah pintu | 2 |

### B. Data Motor

| Keterangan | Nilai |
|---|---|
| ID | MT001 |
| Nama | Honda CBR 1000RR |
| Jenis | Motor |
| Harga sewa | Rp5.000.000 |
| Kapasitas mesin | 1.000 CC |

### C. Hasil Output Program

```text
=== SISTEM PENYEWAAN KENDARAAN ===

=== DATA MOBIL ===
Label: Mclaren 720s (2 pintu)
Info: Mclaren 720s | Jenis: Mobil | Harga Sewa: Rp30000000

=== DATA MOTOR ===
Label: Honda CBR 1000RR (1000 CC)
Info: Honda CBR 1000RR | Jenis: Motor | Harga Sewa: Rp5000000

=== CETAK INFORMASI ===
Informasi kendaraan: Mclaren 720s | Jenis: Mobil | Harga Sewa: Rp30000000
```

## 6. Catatan Pengujian Langkah C

### A. Prediksi Sebelum Program Dijalankan

Prediksi: Ketika method `Info()` dipanggil pada objek Mobil, informasi jumlah pintu tidak akan ikut ditampilkan karena method `Info()` memanggil `Label()` milik `Kendaraan`.

### B. Hasil Pengujian

Hasil pengujian menunjukkan bahwa:

- `mobil.Label()` menampilkan nama mobil beserta jumlah pintu.
- `mobil.Info()` menampilkan nama, jenis, dan harga sewa tanpa jumlah pintu.

Hal ini membuktikan bahwa pemanggilan `Label()` dari dalam method `Info()` milik `Kendaraan` tetap menggunakan `Label()` milik `Kendaraan`, bukan milik `Mobil`.

### C. Pengujian Tipe Data

Fungsi yang dibuat:

```go
func cetakInfoKendaraan(k *kendaraan.Kendaraan) {
    fmt.Println("Informasi kendaraan:", k.Info())
}
```

Percobaan pemanggilan yang menghasilkan error:

```go
cetakInfoKendaraan(mobil)
```

Pesan error yang diperoleh:

```text
cannot use mobil (variable of type *kendaraan.Mobil)
as *kendaraan.Kendaraan value in argument to cetakInfoKendaraan
```

Penyebabnya adalah `mobil` memiliki tipe `*kendaraan.Mobil`, sedangkan fungsi meminta tipe `*kendaraan.Kendaraan`.

Embedding tidak membuat kedua tipe tersebut menjadi tipe yang sama.

### D. Perbaikan

Pemanggilan diperbaiki menjadi:

```go
cetakInfoKendaraan(&mobil.Kendaraan)
```

Dengan mengambil field `Kendaraan` yang di-embed dan menggunakan operator `&`, tipe data yang dikirim sesuai dengan parameter fungsi.

### E. Kesimpulan Pengujian

Embedding memberikan kemudahan dalam mengakses field dan method dari struct yang di-embed. Namun, embedding tidak membuat struct yang melakukan embedding menjadi subtype dari struct tersebut.

## 7. Pertanyaan dan Jawaban

### 1. Apa saja yang ikut dipromosikan saat sebuah struct di-embed?

Field dan method dari struct yang di-embed dapat dipromosikan sehingga dapat diakses melalui struct yang melakukan embedding.

Namun, akses tersebut tetap mengikuti aturan visibility Go. Anggota yang tidak diekspor atau diawali huruf kecil tidak dapat diakses langsung dari package lain.

### 2. Mengapa Info() pada Mobil tidak memakai Label() milik Mobil?

Karena method `Info()` merupakan method milik `Kendaraan`. Ketika method tersebut memanggil `k.Label()`, Go menggunakan `Label()` milik `Kendaraan`, bukan milik `Mobil`.

Hal ini berbeda dengan method overriding pada Java.

### 3. Mengapa Mobil tidak bisa dikirim ke fungsi yang meminta Kendaraan?

Karena embedding bukan inheritance. `Mobil` dan `Kendaraan` tetap merupakan dua tipe yang berbeda.

Oleh karena itu, `*Mobil` tidak otomatis dapat digunakan sebagai `*Kendaraan`. Untuk mengirimkan field yang di-embed, kita harus mengaksesnya secara eksplisit:

```go
cetakInfoKendaraan(&mobil.Kendaraan)
```

### 4. Kapan sebaiknya menggunakan field biasa daripada embedding?

Field biasa lebih tepat digunakan ketika ingin membuat hubungan komposisi yang eksplisit, mengontrol akses ke objek yang disimpan, dan menentukan sendiri method mana yang ingin diteruskan melalui forwarding method.

## 8. Alasan Pemilihan Desain

Pada proyek ini, struct `Mobil` menggunakan embedding karena memiliki banyak perilaku umum yang sama dengan `Kendaraan`, seperti mengambil nama, harga sewa, dan menampilkan informasi kendaraan.

Sementara itu, struct `Motor` menggunakan composition dengan field biasa agar hubungan dengan `Kendaraan` lebih eksplisit dan pemanggilan method dapat dikontrol melalui forwarding method.

Dengan demikian, kedua pendekatan dapat dibandingkan secara langsung untuk memahami perbedaan embedding dan composition pada Go.

## 9. Konfigurasi dan Pengujian Docker

Program dijalankan menggunakan Docker Compose dengan perintah:

```bash
docker compose run --rm app go run .
```

Konfigurasi Docker Compose menggunakan image Go:

```yaml
services:
  app:
    image: golang:1.27
    working_dir: /app
    volumes:
      - .:/app
```

Hasil pengujian menunjukkan bahwa program berhasil dijalankan melalui Docker Compose.

## 10. Teknologi yang Digunakan

- Bahasa Pemrograman: Go
- Code Editor: Visual Studio Code
- Container: Docker
- Orkestrasi Container: Docker Compose
- Diagram: Mermaid

## 11. Prompt yang Digunakan

1. Meminta penjelasan konsep embedding dan composition pada bahasa Go.
2. Meminta bantuan membuat studi kasus sistem penyewaan kendaraan.
3. Meminta penjelasan penggunaan struct, method, dan constructor.
4. Meminta bantuan memahami error ketika mengirimkan pointer Mobil ke fungsi yang meminta pointer Kendaraan.
5. Meminta bantuan menyusun diagram Mermaid dan dokumentasi README.

---

**Proyek Praktikum Go — Sistem Penyewaan Kendaraan**