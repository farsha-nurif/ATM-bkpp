# ATM Sederhana

Program ATM berbasis terminal ini menyediakan fitur cek saldo, tarik tunai, dan setor tunai. Saldo awal adalah Rp1.000.000. Program menggunakan paket `fmt` untuk menampilkan teks dan membaca input.

## Pseudocode

```text
MULAI
    saldo <- 1.000.000
    menu <- ["Cek saldo", "Tarik tunai", "Setor tunai", "Keluar"]

    ULANGI:
        Tampilkan setiap item menu beserta nomor urutnya
        Baca pilihan pengguna

        JIKA pilihan = 1:
            Tampilkan saldo dengan pemisah ribuan
        JIKA pilihan = 2:
            Baca jumlah penarikan
            JIKA jumlah <= 0:
                Tampilkan pesan jumlah tidak valid
            SELAIN JIKA jumlah > saldo:
                Tampilkan pesan saldo tidak mencukupi
            SELAIN ITU:
                saldo <- saldo - jumlah
                Tampilkan saldo terbaru
        JIKA pilihan = 3:
            Baca jumlah setoran
            JIKA jumlah <= 0:
                Tampilkan pesan jumlah tidak valid
            SELAIN ITU:
                saldo <- saldo + jumlah
                Tampilkan saldo terbaru
        JIKA pilihan = 4:
            Tampilkan pesan terima kasih
            SELESAI
        JIKA pilihan bukan 1, 2, 3, atau 4:
            Tampilkan pesan pilihan tidak valid

        JIKA pilihan = 1, 2, atau 3:
            Tanyakan apakah pengguna ingin mengakses fitur lain
            ULANGI sampai jawaban adalah y atau n
            JIKA jawaban = n:
                Tampilkan pesan terima kasih
                SELESAI
    KEMBALI KE ULANGI
SELESAI
```

## Penjelasan fungsi

- `main` mengatur saldo awal dan alur utama program: menampilkan menu, membaca pilihan, menjalankan fitur, lalu menanyakan apakah pengguna ingin melanjutkan.
- `tampilkanMenu` menampilkan pilihan menu dari sebuah slice. Nomor menu dibuat berdasarkan posisi item di dalam slice.
- `prosesPilihan` memilih tindakan berdasarkan nomor menu. Fungsi ini mengembalikan saldo terbaru dan penanda apakah program perlu dilanjutkan.
- `cekSaldo` menampilkan saldo saat ini.
- `tarikTunai` memeriksa jumlah penarikan dan saldo. Saldo hanya berkurang jika jumlahnya lebih dari nol dan tidak melebihi saldo yang tersedia.
- `setorTunai` memeriksa jumlah setoran. Saldo hanya bertambah jika jumlahnya lebih dari nol.
- `formatSaldo` mengubah angka menjadi teks dengan tanda titik setiap tiga digit, misalnya `1000000` menjadi `1.000.000`.
- `tanyaTransaksiLagi` meminta jawaban `y` atau `n`. Jawaban selain itu akan diminta kembali.

## Menjalankan program

```text
go run main.go
```

Masukkan angka untuk pilihan menu dan jumlah transaksi. Program ini tidak menangani input nonangka.
