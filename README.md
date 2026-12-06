# ATM Sederhana

Program ATM berbasis terminal (CLI) dalam Bahasa Go yang menyediakan fitur autentikasi PIN, cek saldo beserta estimasi bunga tahunan, tarik tunai, setor tunai, transfer antar rekening, dan riwayat transaksi. Saldo awal adalah `Rp1.000.000` dengan PIN default `123456`. Program hanya menggunakan paket standar `fmt` untuk menampilkan teks dan membaca input.

## Pseudocode

```text
Program ATMSederhana
kamus
    saldo, pilihan : integer
    jalan : boolean
    riwayat : array of string
algoritma
    saldo = 1000000
    jalan = true
    riwayat = []

    output("=== Selamat Datang di ATM Sederhana ===")
    if verifikasiPIN() == false then
        output("Kartu diblokir karena salah PIN 3 kali. Silakan hubungi bank.")
    else
        while jalan == true do
            tampilkanMenu()
            pilihan = bacaAngka("Pilih menu (1-6): ")

            if pilihan == 1 then
                cekSaldo(saldo)
            else if pilihan == 2 then
                saldo, riwayat = tarikTunai(saldo, riwayat)
            else if pilihan == 3 then
                saldo, riwayat = setorTunai(saldo, riwayat)
            else if pilihan == 4 then
                saldo, riwayat = transferDana(saldo, riwayat)
            else if pilihan == 5 then
                tampilkanRiwayat(riwayat)
            else if pilihan == 6 then
                output("Terima kasih telah menggunakan ATM.")
                jalan = false
            else
                output("Pilihan tidak valid. Silakan pilih angka 1 sampai 6.")
            endif

            if pilihan >= 1 and pilihan <= 5 then
                jalan = tanyaTransaksiLagi()
            endif
        endwhile
    endif
endprogram
```

## Penjelasan Fungsi

- `main`: Mengatur saldo awal (`int`), status loop (`bool`), slice `riwayat` (`[]string`), memanggil `verifikasiPIN`, serta menjalankan alur utama program.
- `verifikasiPIN`: Memberikan maksimal 3 kali kesempatan memasukkan PIN (`"123456"`). Mengembalikan `true` jika benar atau `false` jika gagal 3 kali.
- `tampilkanMenu`: Menampilkan daftar pilihan menu ATM (1 sampai 6) secara langsung.
- `bacaAngka`: Membaca input bilangan bulat (`int`) dengan validasi agar input non-angka tidak menyebabkan error atau infinite loop.
- `cekSaldo`: Menampilkan saldo saat ini dengan format pemisah ribuan dan menghitung estimasi bunga tabungan 2.5%/tahun menggunakan tipe data `float64`.
- `tarikTunai`: Memvalidasi nominal penarikan (`0` untuk batal, menolak nilai negatif dan nominal melebihi saldo), memperbarui saldo, serta mencatat transaksi ke `riwayat`.
- `setorTunai`: Memvalidasi nominal setoran (`0` untuk batal, menolak nilai negatif), menambah saldo, serta mencatat transaksi ke `riwayat`.
- `transferDana`: Meminta nomor rekening tujuan (minimal 4 karakter, `0` untuk batal) dan nominal transfer dengan biaya admin `Rp2.500`, memvalidasi kecukupan saldo, memperbarui saldo, serta mencatat transaksi ke `riwayat`.
- `tampilkanRiwayat`: Menampilkan seluruh catatan transaksi yang tersimpan di slice `riwayat`.
- `tanyaTransaksiLagi`: Meminta konfirmasi `y` atau `n` untuk melanjutkan atau mengakhiri sesi ATM.
- `formatSaldo`: Mengubah angka nominal menjadi teks dengan pemisah ribuan titik (misalnya `1000000` menjadi `1.000.000`).

## Menjalankan Program

```text
go run main.go
```

PIN default untuk masuk adalah `123456`. Input non-angka pada menu maupun nominal transaksi akan ditolak dan pengguna dapat langsung memasukkan ulang nilai yang sesuai.
