package main

import "fmt"

func main() {
	saldo := 1000000
	menu := []string{"Cek saldo", "Tarik tunai", "Setor tunai", "Keluar"}

	for {
		tampilkanMenu(menu)

		var pilihan int
		fmt.Scan(&pilihan)

		var lanjut bool
		saldo, lanjut = prosesPilihan(pilihan, saldo)
		if !lanjut {
			return
		}

		if pilihan >= 1 && pilihan <= 3 && !tanyaTransaksiLagi() {
			fmt.Println("Terima kasih telah menggunakan ATM.")
			return
		}
	}
}

func tampilkanMenu(menu []string) {
	fmt.Println("\n=== ATM Sederhana ===")
	for i, item := range menu {
		fmt.Printf("%d. %s\n", i+1, item)
	}
	fmt.Print("Pilih menu: ")
}

func prosesPilihan(pilihan int, saldo int) (int, bool) {
	switch pilihan {
	case 1:
		cekSaldo(saldo)
	case 2:
		saldo = tarikTunai(saldo)
	case 3:
		saldo = setorTunai(saldo)
	case 4:
		fmt.Println("Terima kasih telah menggunakan ATM.")
		return saldo, false
	default:
		fmt.Println("Pilihan tidak valid.")
	}
	return saldo, true
}

func cekSaldo(saldo int) {
	fmt.Printf("Saldo Anda: Rp%s\n", formatSaldo(saldo))
}

func formatSaldo(nominal int) string {
	angka := fmt.Sprintf("%d", nominal)
	hasil := ""

	for i, digit := range angka {
		if i > 0 && (len(angka)-i)%3 == 0 {
			hasil += "."
		}
		hasil += string(digit)
	}

	return hasil
}

func tanyaTransaksiLagi() bool {
	for {
		fmt.Print("Ingin mengakses fitur lain? (y/n): ")
		var jawaban string
		fmt.Scan(&jawaban)

		switch jawaban {
		case "y", "Y":
			return true
		case "n", "N":
			return false
		default:
			fmt.Println("Masukkan y atau n.")
		}
	}
}

func tarikTunai(saldo int) int {
	var jumlah int
	fmt.Print("Jumlah yang ingin ditarik: ")
	fmt.Scan(&jumlah)

	if jumlah <= 0 {
		fmt.Println("Jumlah harus lebih dari 0.")
	} else if jumlah > saldo {
		fmt.Println("Saldo tidak mencukupi.")
	} else {
		saldo -= jumlah
		fmt.Printf("Penarikan berhasil. Saldo sekarang: Rp%s\n", formatSaldo(saldo))
	}
	return saldo
}

func setorTunai(saldo int) int {
	var jumlah int
	fmt.Print("Jumlah yang ingin disetor: ")
	fmt.Scan(&jumlah)

	if jumlah <= 0 {
		fmt.Println("Jumlah harus lebih dari 0.")
	} else {
		saldo += jumlah
		fmt.Printf("Setoran berhasil. Saldo sekarang: Rp%s\n", formatSaldo(saldo))
	}
	return saldo
}
