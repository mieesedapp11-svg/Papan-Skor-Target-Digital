package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

func main() {
	var nama, jawaban, sampah string
	var jumlahTembakan, terbaca int
	var skor, totalSkor, rataRata float64
	var valid bool
	var kategori rune

	reader := bufio.NewReader(os.Stdin)

	fmt.Println("PAPAN SKOR DIGITAL")
    
	valid = false
	for !valid {
		fmt.Print("Masukkan nama peserta (tanpa spasi): ")
		baris, _ := reader.ReadString('\n')
		nama = strings.TrimSpace(baris)

		if nama == "" {
			fmt.Println("Nama tidak valid! Nama tidak boleh kosong.")
		} else if strings.ContainsAny(nama, " \t") {
			fmt.Println("Nama tidak valid! Nama tidak boleh mengandung spasi.")
		} else {
			valid = true
		}
	}

	totalSkor = 0
	jumlahTembakan = 0
	jawaban = "y"

	for jawaban == "y" || jawaban == "Y" {

		valid = false
		for !valid {
			fmt.Print("Masukkan skor tembakan (0 - 10): ")
			terbaca, _ = fmt.Fscan(reader, &skor)
			if terbaca == 1 && skor >= 0 && skor <= 10 {
				valid = true
			} else {
				fmt.Println("Skor tidak valid! Masukkan angka antara 0 sampai 10.")
				if terbaca != 1 {
					fmt.Fscan(reader, &sampah)
				}
			}
		}
		totalSkor = totalSkor + skor
		jumlahTembakan = jumlahTembakan + 1
		fmt.Printf("Skor %.2f berhasil dicatat (tembakan ke-%d).\n", skor, jumlahTembakan)

		valid = false
		for !valid {
			fmt.Print("Tambah tembakan lagi? (y/t): ")
			fmt.Fscan(reader, &jawaban)
			if jawaban == "y" || jawaban == "Y" || jawaban == "t" || jawaban == "T" {
				valid = true
			} else {
				fmt.Println("Jawaban tidak valid! Ketik y untuk Ya atau t untuk Tidak.")
			}
		}
	}

	rataRata = totalSkor / float64(jumlahTembakan)

	if rataRata >= 8 {
		kategori = 'A'
	} else if rataRata >= 5 {
		kategori = 'B'
	} else {
		kategori = 'C'
	}

	fmt.Println()
	fmt.Println("HASIL AKHIR")
	fmt.Println("Nama peserta   :", nama)
	fmt.Println("Jumlah tembakan:", jumlahTembakan)
	fmt.Printf("Total skor     : %.2f\n", totalSkor)
	fmt.Printf("Rata-rata skor : %.2f\n", rataRata)
	fmt.Printf("Kategori       : %c", kategori)
	if kategori == 'A' {
		fmt.Println(" (Sangat Baik)")
	} else if kategori == 'B' {
		fmt.Println(" (Baik)")
	} else {
		fmt.Println(" (Perlu Peningkatan)")
	}
}