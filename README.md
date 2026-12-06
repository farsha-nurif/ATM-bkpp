# ATM Sederhana

Program ATM berbasis terminal (CLI) dalam Bahasa Go yang menyediakan fitur autentikasi PIN, cek saldo beserta estimasi bunga tahunan, tarik tunai, setor tunai, transfer antar rekening, dan riwayat transaksi. Saldo awal adalah `Rp1.000.000` dengan PIN default `123456`. Program hanya menggunakan paket standar `fmt` untuk menampilkan teks dan membaca input.

## Pseudocode

```text
MULAI
    saldo <- 1000000
    jalan <- true
    riwayat <- []

    JIKA verifikasiPIN() = false:
        Tampilkan pesan kartu diblokir
        SELESAI

    SELAMA jalan = true:
        tampilkanMenu()
        pilihan <- bacaAngka("Pilih menu (1-6): ")

        PILIH pilihan:
            1: cekSaldo(saldo)
            2: saldo, riwayat <- tarikTunai(saldo, riwayat)
            3: saldo, riwayat <- setorTunai(saldo, riwayat)
            4: saldo, riwayat <- transferDana(saldo, riwayat)
            5: tampilkanRiwayat(riwayat)
            6: Tampilkan pesan terima kasih; jalan <- false
            LAINNYA: Tampilkan pesan pilihan tidak valid

        JIKA pilihan >= 1 DAN pilihan <= 5:
            jalan <- tanyaTransaksiLagi()
    SELESAI-SELAMA
SELESAI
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
