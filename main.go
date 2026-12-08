package main
import "fmt"
func main() {
    var nama, jawaban string
    var jumlahTembakan int
    var skor, totalSkor, rataRata float64
    var valid bool
    var kategori rune

    fmt.Println("PAPAN SKOR DIGITAL")

    fmt.Print("Masukkan nama peserta (tanpa spasi): ")
    fmt.Scan(&nama)

     
    totalSkor = 0
    jumlahTembakan = 0
    jawaban = "y"

    for jawaban == "y" || jawaban == "Y" {

        for {
            fmt.Print("Masukkan skor tembakan (0 - 10): ")
            fmt.Scan(&skor)

            if skor >= 0 && skor <= 10 {
                break
            } else {
                fmt.Println("Skor tidak valid! Masukkan angka antara 0 sampai 10.")
            }
        }

        totalSkor = totalSkor + skor
        jumlahTembakan = jumlahTembakan + 1

        fmt.Println("Skor", skor, "berhasil dicatat.")

        valid = false
        for !valid {
            fmt.Print("Tambah tembakan lagi? (y/t): ")
            fmt.Scan(&jawaban)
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
    fmt.Println("Total skor     :", totalSkor)
    fmt.Println("Rata-rata skor :", rataRata)
    fmt.Println("Kategori       :", kategori)
    if kategori == 'A' {
        fmt.Println(" (Sangat Baik)")
    } else if kategori == 'B' {
        fmt.Println(" (Baik)")
    } else {
        fmt.Println(" (Perlu Peningkatan)")
    }
}

