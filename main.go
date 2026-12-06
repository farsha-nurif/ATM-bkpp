package main

import "fmt"

func main() {
	var saldo int = 1000000
	var jalan bool = true
	var riwayat []string

	fmt.Println("=== Selamat Datang di ATM Sederhana ===")
	if verifikasiPIN() == false {
		fmt.Println("Kartu diblokir karena salah PIN 3 kali. Silakan hubungi bank.")
		return
	}

	for jalan == true {
		tampilkanMenu()
		var pilihan int = bacaAngka("Pilih menu (1-6): ")

		switch pilihan {
		case 1:
			cekSaldo(saldo)
		case 2:
			saldo, riwayat = tarikTunai(saldo, riwayat)
		case 3:
			saldo, riwayat = setorTunai(saldo, riwayat)
		case 4:
			saldo, riwayat = transferDana(saldo, riwayat)
		case 5:
			tampilkanRiwayat(riwayat)
		case 6:
			fmt.Println("Terima kasih telah menggunakan ATM.")
			jalan = false
		default:
			fmt.Println("Pilihan tidak valid. Silakan pilih angka 1 sampai 6.")
		}

		if pilihan >= 1 && pilihan <= 5 {
			jalan = tanyaTransaksiLagi()
		}
	}
}

func verifikasiPIN() bool {
	var pinBenar string = "123456"

	for percobaan := 1; percobaan <= 3; percobaan++ {
		var inputPIN string
		fmt.Printf("Masukkan PIN (percobaan %d/3): ", percobaan)
		_, err := fmt.Scanln(&inputPIN)
		if err != nil {
			var buang string
			fmt.Scanln(&buang)
		}

		if inputPIN == pinBenar {
			fmt.Println("Login berhasil.")
			return true
		} else {
			fmt.Println("PIN salah.")
		}
	}

	return false
}

func tampilkanMenu() {
	fmt.Println("\n=== ATM Sederhana ===")
	fmt.Println("1. Cek saldo")
	fmt.Println("2. Tarik tunai")
	fmt.Println("3. Setor tunai")
	fmt.Println("4. Transfer")
	fmt.Println("5. Riwayat transaksi")
	fmt.Println("6. Keluar")
}

func bacaAngka(pesan string) int {
	var angka int
	var valid bool = false

	for valid == false {
		fmt.Print(pesan)
		_, err := fmt.Scanln(&angka)
		if err == nil {
			valid = true
		} else {
			var buang string
			fmt.Scanln(&buang)
			fmt.Println("Input harus berupa bilangan bulat. Silakan coba lagi.")
		}
	}

	return angka
}

func cekSaldo(saldo int) {
	var sukuBunga float64 = 0.025
	var estimasiBunga float64 = float64(saldo) * sukuBunga

	fmt.Println("Saldo Anda: Rp" + formatSaldo(saldo))
	fmt.Printf("Estimasi bunga tabungan (2.5%%/tahun): Rp%.2f\n", estimasiBunga)
}

func tarikTunai(saldo int, riwayat []string) (int, []string) {
	var selesai bool = false

	for selesai == false {
		var jumlah int = bacaAngka("Jumlah yang ingin ditarik (0 untuk batal): ")

		if jumlah == 0 {
			fmt.Println("Penarikan dibatalkan.")
			selesai = true
		} else if jumlah < 0 {
			fmt.Println("Jumlah tidak boleh negatif. Silakan masukkan kembali.")
		} else if jumlah > saldo {
			fmt.Println("Saldo tidak mencukupi. Saldo Anda: Rp" + formatSaldo(saldo))
		} else {
			saldo = saldo - jumlah
			fmt.Println("Penarikan berhasil. Saldo sekarang: Rp" + formatSaldo(saldo))
			riwayat = append(riwayat, "Tarik tunai: -Rp"+formatSaldo(jumlah))
			selesai = true
		}
	}

	return saldo, riwayat
}

func setorTunai(saldo int, riwayat []string) (int, []string) {
	var selesai bool = false

	for selesai == false {
		var jumlah int = bacaAngka("Jumlah yang ingin disetor (0 untuk batal): ")

		if jumlah == 0 {
			fmt.Println("Setoran dibatalkan.")
			selesai = true
		} else if jumlah < 0 {
			fmt.Println("Jumlah tidak boleh negatif. Silakan masukkan kembali.")
		} else {
			saldo = saldo + jumlah
			fmt.Println("Setoran berhasil. Saldo sekarang: Rp" + formatSaldo(saldo))
			riwayat = append(riwayat, "Setor tunai: +Rp"+formatSaldo(jumlah))
			selesai = true
		}
	}

	return saldo, riwayat
}

func transferDana(saldo int, riwayat []string) (int, []string) {
	var rekening string
	var rekeningValid bool = false

	for rekeningValid == false {
		fmt.Print("Masukkan nomor rekening tujuan (0 untuk batal): ")
		_, err := fmt.Scanln(&rekening)
		if err != nil {
			var buang string
			fmt.Scanln(&buang)
			fmt.Println("Nomor rekening tidak valid. Silakan coba lagi.")
		} else if rekening == "0" {
			fmt.Println("Transfer dibatalkan.")
			return saldo, riwayat
		} else if len(rekening) < 4 {
			fmt.Println("Nomor rekening minimal 4 karakter.")
		} else {
			rekeningValid = true
		}
	}

	var biayaAdmin int = 2500
	var selesai bool = false

	for selesai == false {
		var jumlah int = bacaAngka("Jumlah transfer (0 untuk batal): ")

		if jumlah == 0 {
			fmt.Println("Transfer dibatalkan.")
			selesai = true
		} else if jumlah < 0 {
			fmt.Println("Jumlah tidak boleh negatif. Silakan masukkan kembali.")
		} else {
			var totalPotongan int = jumlah + biayaAdmin
			if totalPotongan > saldo {
				fmt.Println("Saldo tidak mencukupi (termasuk biaya admin Rp" + formatSaldo(biayaAdmin) + "). Saldo Anda: Rp" + formatSaldo(saldo))
			} else {
				saldo = saldo - totalPotongan
				fmt.Println("Transfer ke " + rekening + " berhasil (biaya admin Rp" + formatSaldo(biayaAdmin) + ").")
				fmt.Println("Saldo sekarang: Rp" + formatSaldo(saldo))
				riwayat = append(riwayat, "Transfer ke "+rekening+": -Rp"+formatSaldo(jumlah)+" (admin Rp"+formatSaldo(biayaAdmin)+")")
				selesai = true
			}
		}
	}

	return saldo, riwayat
}

func tampilkanRiwayat(riwayat []string) {
	fmt.Println("\n=== Riwayat Transaksi ===")
	if len(riwayat) == 0 {
		fmt.Println("Belum ada transaksi.")
		return
	}

	for i := 0; i < len(riwayat); i++ {
		fmt.Printf("%d. %s\n", i+1, riwayat[i])
	}
}

func tanyaTransaksiLagi() bool {
	var hasil bool = false
	var selesai bool = false

	for selesai == false {
		var jawaban string
		fmt.Print("Ingin mengakses fitur lain? (y/n): ")
		_, err := fmt.Scanln(&jawaban)
		if err != nil {
			var buang string
			fmt.Scanln(&buang)
			fmt.Println("Masukkan y atau n.")
		} else {
			switch jawaban {
			case "y", "Y":
				hasil = true
				selesai = true
			case "n", "N":
				fmt.Println("Terima kasih telah menggunakan ATM.")
				hasil = false
				selesai = true
			default:
				fmt.Println("Masukkan y atau n.")
			}
		}
	}

	return hasil
}

func formatSaldo(nominal int) string {
	if nominal == 0 {
		return "0"
	}

	var negatif bool = false
	var angka int = nominal
	if angka < 0 {
		negatif = true
		angka = -angka
	}

	var hasil string = ""
	var hitung int = 0

	for angka > 0 {
		if hitung == 3 {
			hasil = "." + hasil
			hitung = 0
		}
		var digit int = angka % 10
		hasil = fmt.Sprint(digit) + hasil
		angka = angka / 10
		hitung = hitung + 1
	}

	if negatif {
		hasil = "-" + hasil
	}

	return hasil
}
