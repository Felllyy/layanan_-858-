package models

import (
	"time"
	"ussd858/config"
)

type User struct {
	ID        int
	Nomor     string
	Pulsa     float64
	Kuota     float64
	MasaAktif string
}

type Transaksi struct {
	ID         int
	Nomor      string
	Jenis      string
	Keterangan string
	Jumlah     float64
	Waktu      string
}

type Paket struct {
	ID    int
	Nama  string
	Kuota float64
	Harga float64
	Masa  int
}

var DaftarPaket = []Paket{
	{1, "1 GB", 1.0, 10000, 7},
	{2, "3 GB", 3.0, 25000, 14},
	{3, "5 GB", 5.0, 35000, 30},
	{4, "10 GB", 10.0, 60000, 30},
}

func GetOrCreateUser(nomor string) (*User, error) {
	u := &User{}
	err := config.DB.QueryRow(
		"SELECT id, nomor, pulsa, kuota, masa_aktif FROM users WHERE nomor = ?", nomor,
	).Scan(&u.ID, &u.Nomor, &u.Pulsa, &u.Kuota, &u.MasaAktif)

	if err != nil {
		_, err = config.DB.Exec(
			"INSERT INTO users (nomor, pulsa, kuota, masa_aktif) VALUES (?, 50000, 5.0, ?)",
			nomor, time.Now().AddDate(0, 1, 0).Format("2006-01-02"),
		)
		if err != nil {
			return nil, err
		}
		return GetOrCreateUser(nomor)
	}
	return u, nil
}

func GetPaketByID(id int) *Paket {
	for _, p := range DaftarPaket {
		if p.ID == id {
			return &p
		}
	}
	return nil
}

func BeliKuota(nomor string, paket *Paket) (bool, error) {
	u, err := GetOrCreateUser(nomor)
	if err != nil {
		return false, err
	}
	if u.Pulsa < paket.Harga {
		return false, nil
	}

	newPulsa := u.Pulsa - paket.Harga
	newKuota := u.Kuota + paket.Kuota
	newMasa := time.Now().AddDate(0, 0, paket.Masa).Format("2006-01-02")

	_, err = config.DB.Exec(
		"UPDATE users SET pulsa=?, kuota=?, masa_aktif=? WHERE nomor=?",
		newPulsa, newKuota, newMasa, nomor,
	)
	if err != nil {
		return false, err
	}

	_, err = config.DB.Exec(
		"INSERT INTO transaksi (nomor, jenis, keterangan, jumlah) VALUES (?,?,?,?)",
		nomor, "Beli Kuota", "Paket "+paket.Nama, paket.Harga,
	)
	return true, err
}

func GetRiwayat(nomor string, limit int) ([]Transaksi, error) {
	rows, err := config.DB.Query(
		"SELECT id, nomor, jenis, keterangan, jumlah, waktu FROM transaksi WHERE nomor=? ORDER BY id DESC LIMIT ?",
		nomor, limit,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var list []Transaksi
	for rows.Next() {
		var t Transaksi
		rows.Scan(&t.ID, &t.Nomor, &t.Jenis, &t.Keterangan, &t.Jumlah, &t.Waktu)
		list = append(list, t)
	}
	return list, nil
}
