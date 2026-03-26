# Layanan *858# — Simulasi USSD

Simulasi layanan USSD pulsa & kuota berbasis Go + SQLite.

## Cara Menjalankan

### 1. Pastikan sudah install Go
```bash
go version
```

### 2. Install dependency
```bash
go mod tidy
```

> **Catatan:** `go-sqlite3` membutuhkan GCC/C compiler.
> - **Windows:** Install [TDM-GCC](https://jmeubank.github.io/tdm-gcc/) atau gunakan WSL
> - **Mac:** `xcode-select --install`
> - **Linux:** `sudo apt install gcc`

### 3. Jalankan server
```bash
go run main.go
```

### 4. Buka browser
```
http://localhost:8080
```

---

## Alur Penggunaan

1. Masukkan **nomor HP** (contoh: `08123456789`)
2. Ketik **`*858#`** untuk masuk menu
3. Pilih menu:
   - `1` → Cek Pulsa
   - `2` → Cek Kuota
   - `3` → Beli Kuota
4. Navigasi:
   - `0` → Kembali ke menu utama
   - `9` → Keluar

---

## Struktur Project

```
layanan_pulsa_858/
├── main.go
├── go.mod
├── go.sum
├── config/
│   └── database.go
├── controllers/
│   └── ussd.go
├── models/
│   ├── user.go
│   └── session.go
├── views/
│   └── index.html
└── data/
    └── ussd858.db  ← dibuat otomatis saat pertama kali jalan
```

## Default Data User Baru
- Pulsa: Rp 50.000
- Kuota: 5.0 GB
- Masa aktif: 1 bulan dari sekarang
