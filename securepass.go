package main

import (
	"encoding/json"
	"fmt"
	"os"
	"strings"
	"time"
)

type Akun struct {
	NamaLayanan      string
	Email            string
	KataSandi        string
	TanggalPembaruan time.Time
}

var daftarAkun []Akun
const fileData = "securepass.json"

func main() {
	loadData()
	defer saveData()

	for {
		fmt.Println("\n=== SECUREPASS ===")
		fmt.Println("1. Tambah Akun")
		fmt.Println("2. Ubah Akun")
		fmt.Println("3. Hapus Akun")
		fmt.Println("4. Cari (Sequential Search)")
		fmt.Println("5. Cari (Binary Search)")
		fmt.Println("6. Urutkan Nama (Selection Sort)")
		fmt.Println("7. Urutkan Waktu (Insertion Sort)")
		fmt.Println("8. Tampilkan Semua")
		fmt.Println("9. Statistik")
		fmt.Println("0. Keluar")
		fmt.Print("Pilih: ")

		var pilih int
		fmt.Scan(&pilih)

		switch pilih {
		case 1:
			tambahAkun()
		case 2:
			ubahAkun()
		case 3:
			hapusAkun()
		case 4:
			cariSequential()
		case 5:
			cariBinary()
		case 6:
			selectionSort()
			tampilkanSemua()
		case 7:
			insertionSort()
			tampilkanSemua()
		case 8:
			tampilkanSemua()
		case 9:
			statistik()
		case 0:
			fmt.Println("Terima kasih!")
			return
		default:
			fmt.Println("Pilihan salah!")
		}
	}
}

func baca(prompt string) string {
	fmt.Print(prompt)
	var s string
	fmt.Scan(&s)
	return s
}

func loadData() {
	file, err := os.Open(fileData)
	if err != nil {
		daftarAkun = []Akun{}
		return
	}
	defer file.Close()
	json.NewDecoder(file).Decode(&daftarAkun)
}

func saveData() {
	file, _ := os.Create(fileData)
	defer file.Close()
	encoder := json.NewEncoder(file)
	encoder.SetIndent("", "  ")
	encoder.Encode(daftarAkun)
}

func tambahAkun() {
	var nama, email, sandi string
	nama = baca("Nama Layanan: ")
	email = baca("Email: ")
	sandi = baca("Kata Sandi: ")

	daftarAkun = append(daftarAkun, Akun{nama, email, sandi, time.Now()})
	saveData()
	fmt.Println("Akun ditambahkan!")
}

func ubahAkun() {
	if len(daftarAkun) == 0 {
		fmt.Println("Tidak ada akun!")
		return
	}

	tampilkanSemua()
	var idx int
	fmt.Print("Nomor akun yang akan diubah: ")
	fmt.Scan(&idx)
	idx--

	if idx < 0 || idx >= len(daftarAkun) {
		fmt.Println("Nomor tidak valid!")
		return
	}

	fmt.Println("(Kosongkan dengan mengetik '-' jika tidak diubah)")
	var nama, email, sandi string
	nama = baca("Nama baru: ")
	email = baca("Email baru: ")
	sandi = baca("Sandi baru: ")

	if nama != "-" && nama != "" {
		daftarAkun[idx].NamaLayanan = nama
	}
	if email != "-" && email != "" {
		daftarAkun[idx].Email = email
	}
	if sandi != "-" && sandi != "" {
		daftarAkun[idx].KataSandi = sandi
	}
	daftarAkun[idx].TanggalPembaruan = time.Now()
	saveData()
	fmt.Println("Akun diubah!")
}

func hapusAkun() {
	if len(daftarAkun) == 0 {
		fmt.Println("Tidak ada akun!")
		return
	}

	tampilkanSemua()
	var idx int
	fmt.Print("Nomor akun yang akan dihapus: ")
	fmt.Scan(&idx)
	idx--

	if idx < 0 || idx >= len(daftarAkun) {
		fmt.Println("Nomor tidak valid!")
		return
	}

	daftarAkun = append(daftarAkun[:idx], daftarAkun[idx+1:]...)
	saveData()
	fmt.Println("Akun dihapus!")
}

func cariSequential() {
	if len(daftarAkun) == 0 {
		fmt.Println("Tidak ada akun!")
		return
	}

	var nama string
	nama = baca("Masukkan nama layanan: ")

	for i := 0; i < len(daftarAkun); i++ {
		if strings.EqualFold(daftarAkun[i].NamaLayanan, nama) {
			tampilkanAkun(i)
			return
		}
	}
	fmt.Println("Akun tidak ditemukan!")
}

func cariBinary() {
	if len(daftarAkun) == 0 {
		fmt.Println("Tidak ada akun!")
		return
	}

	selectionSortTemp()

	var nama string
	nama = baca("Masukkan nama layanan: ")

	kiri, kanan := 0, len(daftarAkun)-1
	for kiri <= kanan {
		tengah := (kiri + kanan) / 2
		if strings.ToLower(daftarAkun[tengah].NamaLayanan) == strings.ToLower(nama) {
			tampilkanAkun(tengah)
			return
		} else if strings.ToLower(daftarAkun[tengah].NamaLayanan) < strings.ToLower(nama) {
			kiri = tengah + 1
		} else {
			kanan = tengah - 1
		}
	}
	fmt.Println("Akun tidak ditemukan!")
}

func selectionSort() {
	for i := 0; i < len(daftarAkun)-1; i++ {
		minIdx := i
		for j := i + 1; j < len(daftarAkun); j++ {
			if strings.ToLower(daftarAkun[j].NamaLayanan) < strings.ToLower(daftarAkun[minIdx].NamaLayanan) {
				minIdx = j
			}
		}
		if minIdx != i {
			daftarAkun[i], daftarAkun[minIdx] = daftarAkun[minIdx], daftarAkun[i]
		}
	}
	saveData()
	fmt.Println("Data terurut berdasarkan nama!")
}

func selectionSortTemp() {
	for i := 0; i < len(daftarAkun)-1; i++ {
		minIdx := i
		for j := i + 1; j < len(daftarAkun); j++ {
			if strings.ToLower(daftarAkun[j].NamaLayanan) < strings.ToLower(daftarAkun[minIdx].NamaLayanan) {
				minIdx = j
			}
		}
		if minIdx != i {
			daftarAkun[i], daftarAkun[minIdx] = daftarAkun[minIdx], daftarAkun[i]
		}
	}
}

func insertionSort() {
	for i := 1; i < len(daftarAkun); i++ {
		key := daftarAkun[i]
		j := i - 1
		for j >= 0 && daftarAkun[j].TanggalPembaruan.After(key.TanggalPembaruan) {
			daftarAkun[j+1] = daftarAkun[j]
			j--
		}
		daftarAkun[j+1] = key
	}
	saveData()
	fmt.Println("Data terurut berdasarkan waktu!")
}

func tampilkanSemua() {
	if len(daftarAkun) == 0 {
		fmt.Println("Tidak ada akun!")
		return
	}

	fmt.Println("\n=== DAFTAR AKUN ===")
	for i := 0; i < len(daftarAkun); i++ {
		fmt.Printf("%d. %s - %s\n", i+1, daftarAkun[i].NamaLayanan, daftarAkun[i].Email)
	}
}

func tampilkanAkun(idx int) {
	fmt.Println("\n=== DETAIL AKUN ===")
	fmt.Println("Nama Layanan    : ", daftarAkun[idx].NamaLayanan)
	fmt.Println("Email           : ", daftarAkun[idx].Email)
	fmt.Println("Kata Sandi      : ", daftarAkun[idx].KataSandi)
	fmt.Println("Kekuatan Sandi  : ", cekKekuatan(daftarAkun[idx].KataSandi))
	fmt.Println("Terakhir Update : ", daftarAkun[idx].TanggalPembaruan.Format("02-01-2006 15:04:05"))
}

func cekKekuatan(sandi string) string {
	var panjang int
	panjang = len(sandi)
	var upper, lower, digit, special bool = false, false, false, false

	for i := 0; i < panjang; i++ {
		c := sandi[i]
		if c >= 'A' && c <= 'Z' {
			upper = true
		} else if c >= 'a' && c <= 'z' {
			lower = true
		} else if c >= '0' && c <= '9' {
			digit = true
		} else {
			special = true
		}
	}

	if panjang >= 8 && upper && lower && digit && special {
		return "KUAT"
	} else if panjang >= 6 && ((upper && lower) || (lower && digit)) {
		return "SEDANG"
	}
	return "LEMAH"
}

func statistik() {
	if len(daftarAkun) == 0 {
		fmt.Println("Tidak ada akun!")
		return
	}

	var kuat, sedang, lemah int = 0, 0, 0
	for i := 0; i < len(daftarAkun); i++ {
		switch cekKekuatan(daftarAkun[i].KataSandi) {
		case "KUAT":
			kuat++
		case "SEDANG":
			sedang++
		case "LEMAH":
			lemah++
		}
	}

	fmt.Println("\n=== STATISTIK ===")
	fmt.Println("Total akun: ", len(daftarAkun))
	fmt.Println("Kata Sandi KUAT   : ", kuat)
	fmt.Println("Kata Sandi SEDANG : ", sedang)
	fmt.Println("Kata Sandi LEMAH  : ", lemah)
}