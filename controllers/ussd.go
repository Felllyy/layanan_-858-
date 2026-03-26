package controllers

import (
	"fmt"
	"strconv"
	"ussd858/models"
)

type ScreenData struct {
	Title string
	Body  string
	Hint  string
}

func Handle(sess *models.Session, input string) {
	sess.Message = ""

	if sess.Nomor != "" {
		if input == "9" && sess.Menu != "input_nomor" {
			sess.Menu = "exit"
			return
		}
		if input == "0" && sess.Menu != "input_nomor" && sess.Menu != "exit" {
			sess.Menu = "main"
			return
		}
	}

	switch sess.Menu {
	case "input_nomor":
		handleInputNomor(sess, input)
	case "start":
		handleStart(sess, input)
	case "main":
		handleMain(sess, input)
	case "cek_pulsa", "cek_kuota":
		sess.Menu = "main"
	case "beli_kuota":
		handleBeliKuota(sess, input)
	case "konfirmasi_beli":
		handleKonfirmasi(sess, input)
	case "sukses_beli", "gagal_beli":
		sess.Menu = "main"
	case "exit":
		sess.Menu = "input_nomor"
		sess.Nomor = ""
	}
}

func handleInputNomor(sess *models.Session, input string) {
	if len(input) < 9 || len(input) > 13 {
		sess.Message = "Nomor tidak valid (9-13 digit)."
		return
	}
	for _, c := range input {
		if c < '0' || c > '9' {
			sess.Message = "Nomor hanya boleh berisi angka."
			return
		}
	}
	_, err := models.GetOrCreateUser(input)
	if err != nil {
		sess.Message = "Gagal memuat data."
		return
	}
	sess.Nomor = input
	sess.Menu = "start"
}

func handleStart(sess *models.Session, input string) {
	if input == "*858#" {
		sess.Menu = "main"
	} else {
		sess.Message = "Kode tidak dikenali. Masukkan *858#"
	}
}

func handleMain(sess *models.Session, input string) {
	switch input {
	case "1":
		sess.Menu = "cek_pulsa"
	case "2":
		sess.Menu = "cek_kuota"
	case "3":
		sess.Menu = "beli_kuota"
	default:
		sess.Message = "Pilihan tidak valid."
	}
}

func handleBeliKuota(sess *models.Session, input string) {
	id, err := strconv.Atoi(input)
	if err != nil {
		sess.Message = "Pilihan tidak valid."
		return
	}
	p := models.GetPaketByID(id)
	if p == nil {
		sess.Message = "Pilihan paket tidak valid."
		return
	}
	sess.ChosenPaket = p
	sess.Menu = "konfirmasi_beli"
}

func handleKonfirmasi(sess *models.Session, input string) {
	switch input {
	case "1":
		if sess.ChosenPaket == nil {
			sess.Menu = "main"
			return
		}
		ok, err := models.BeliKuota(sess.Nomor, sess.ChosenPaket)
		if err != nil {
			sess.Message = "Terjadi kesalahan sistem."
			return
		}
		if ok {
			sess.SuksesInfo = fmt.Sprintf(
				"Paket %s aktif!\nKuota: +%.1f GB\nPulsa: -Rp %.0f",
				sess.ChosenPaket.Nama, sess.ChosenPaket.Kuota, sess.ChosenPaket.Harga,
			)
			sess.Menu = "sukses_beli"
		} else {
			sess.Menu = "gagal_beli"
		}
	case "2":
		sess.Menu = "beli_kuota"
	default:
		sess.Message = "Pilih 1 (Ya) atau 2 (Tidak)."
	}
}

func BuildScreen(sess *models.Session) ScreenData {
	var u *models.User
	if sess.Nomor != "" {
		u, _ = models.GetOrCreateUser(sess.Nomor)
	}

	switch sess.Menu {
	case "input_nomor":
		return ScreenData{
			Title: "MASUK",
			Body:  "━━━━━━━━━━━━━━━━\n📱 Selamat Datang!\n━━━━━━━━━━━━━━━━\n\nMasukkan nomor\ntelepon Anda\nuntuk melanjutkan.\n\nContoh:\n08123456789",
			Hint:  "Masukkan nomor HP...",
		}

	case "start":
		return ScreenData{
			Title: "DIAL USSD",
			Body:  fmt.Sprintf("Nomor: %s\n\nMasukkan kode USSD\nuntuk memulai:\n\n  *858#", sess.Nomor),
			Hint:  "Ketik *858#",
		}

	case "main":
		return ScreenData{
			Title: "MENU UTAMA",
			Body: fmt.Sprintf(
				"Nomor: %s\n\n─────────────────\n1. Cek Pulsa\n2. Cek Kuota\n3. Beli Kuota\n─────────────────\n\n0. Menu  |  9. Keluar",
				u.Nomor,
			),
			Hint: "Pilih 1 / 2 / 3",
		}

	case "cek_pulsa":
		return ScreenData{
			Title: "CEK PULSA",
			Body: fmt.Sprintf(
				"━━━━━━━━━━━━━━━━\n📱 Info Pulsa\n━━━━━━━━━━━━━━━━\n\nNomor:\n%s\n\nSaldo Pulsa:\n  Rp %.0f\n\n━━━━━━━━━━━━━━━━\n0. Menu  |  9. Keluar",
				u.Nomor, u.Pulsa,
			),
			Hint: "0 = Menu | 9 = Keluar",
		}

	case "cek_kuota":
		return ScreenData{
			Title: "CEK KUOTA",
			Body: fmt.Sprintf(
				"━━━━━━━━━━━━━━━━\n📶 Info Kuota\n━━━━━━━━━━━━━━━━\n\nNomor:\n%s\n\nSisa Kuota:\n  %.1f GB\n\nMasa Aktif:\n  %s\n\n━━━━━━━━━━━━━━━━\n0. Menu  |  9. Keluar",
				u.Nomor, u.Kuota, u.MasaAktif,
			),
			Hint: "0 = Menu | 9 = Keluar",
		}

	case "beli_kuota":
		body := "━━━━━━━━━━━━━━━━\n🛒 Pilih Paket\n━━━━━━━━━━━━━━━━"
		for _, p := range models.DaftarPaket {
			body += fmt.Sprintf("\n\n%d. %s – Rp %.0f\n   (%d hari)", p.ID, p.Nama, p.Harga, p.Masa)
		}
		body += "\n\n━━━━━━━━━━━━━━━━\n0. Menu  |  9. Keluar"
		return ScreenData{Title: "BELI KUOTA", Body: body, Hint: "Pilih paket (1-4)"}

	case "konfirmasi_beli":
		p := sess.ChosenPaket
		return ScreenData{
			Title: "KONFIRMASI",
			Body: fmt.Sprintf(
				"━━━━━━━━━━━━━━━━\n✅ Konfirmasi Beli\n━━━━━━━━━━━━━━━━\n\nPaket  : %s\nKuota  : %.1f GB\nHarga  : Rp %.0f\nBerlaku: %d hari\n\nSaldo  : Rp %.0f\n\n1. Ya, Beli\n2. Tidak\n━━━━━━━━━━━━━━━━",
				p.Nama, p.Kuota, p.Harga, p.Masa, u.Pulsa,
			),
			Hint: "1 = Ya  |  2 = Tidak",
		}

	case "sukses_beli":
		return ScreenData{
			Title: "BERHASIL ✓",
			Body: fmt.Sprintf(
				"━━━━━━━━━━━━━━━━\n✅ Transaksi Sukses\n━━━━━━━━━━━━━━━━\n\n%s\n\nSaldo sekarang:\nRp %.0f\n\n━━━━━━━━━━━━━━━━\n0 / Enter = Menu",
				sess.SuksesInfo, u.Pulsa,
			),
			Hint: "0 = Menu Utama",
		}

	case "gagal_beli":
		return ScreenData{
			Title: "GAGAL ✗",
			Body: fmt.Sprintf(
				"━━━━━━━━━━━━━━━━\n❌ Transaksi Gagal\n━━━━━━━━━━━━━━━━\n\nSaldo tidak cukup.\n\nSaldo saat ini:\nRp %.0f\n\n━━━━━━━━━━━━━━━━\n0 / Enter = Menu",
				u.Pulsa,
			),
			Hint: "0 = Menu Utama",
		}

	case "exit":
		return ScreenData{
			Title: "KELUAR",
			Body:  "Terima kasih!\n\nTelah menggunakan\nlayanan *858#\n\nSampai jumpa! 👋\n\nEnter = Mulai ulang",
			Hint:  "Enter = Mulai ulang",
		}
	}

	return ScreenData{Title: "Error", Body: "Menu tidak ditemukan.", Hint: ""}
}
