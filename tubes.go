package main

//WGTIK

import (
	"fmt"
	"strings"
)

const MAX_MAHASISWA = 1000
const MAX_JURUSAN = 10

// Struct
type Mahasiswa struct {
	ID        string
	Nama      string
	NilaiTes  int
	JurusanID string
	Status    string
}

type Jurusan struct {
	ID   string
	Nama string
}

// Array Global
var daftarMahasiswa [MAX_MAHASISWA]Mahasiswa
var jumlahMahasiswa int

var daftarJurusan [MAX_JURUSAN]Jurusan
var jumlahJurusan int

// Fungsi Utility
func inputString(prompt string) string {
	var input string
	fmt.Print(prompt)
	fmt.Scan(&input)
	return input
}

func inputInt(prompt string) int {
	var input int
	fmt.Print(prompt)
	fmt.Scan(&input)
	return input
}

// Search Mahasiswa (digunakan dalam fungsi tambahMahasiswa dan editMahasiswa)
func sequentialSearchByID(id string) int {
	for i := 0; i < jumlahMahasiswa; i++ {
		if daftarMahasiswa[i].ID == id {
			return i
		}
	}
	return -1
}

// Search Jurusan (digunakan dalam fungsi tambahMahasiswa dan editMahasiswa)
func findJurusanIDByName(namaJurusan string) string {
	for i := 0; i < jumlahJurusan; i++ {
		if strings.EqualFold(daftarJurusan[i].Nama, namaJurusan) {
			return daftarJurusan[i].ID
		}
	}
	return ""
}

// Mahasiswa
func tambahMahasiswa() {
	if jumlahMahasiswa >= MAX_MAHASISWA {
		fmt.Println("Kapasitas mahasiswa penuh!")
		return
	}

	m := Mahasiswa{}
	m.ID = inputString("ID Mahasiswa: ")
	m.Nama = inputString("Nama Mahasiswa: ")

	namaJurusanInput := inputString("Nama Jurusan: ")
	jurusanID := findJurusanIDByName(namaJurusanInput)

	if jurusanID == "" {
		fmt.Printf("Jurusan '%s' tidak ditemukan. Harap tambahkan jurusan tersebut terlebih dahulu atau masukkan nama jurusan yang benar.\n", namaJurusanInput)
		return
	}
	m.JurusanID = jurusanID

	m.NilaiTes = inputInt("Nilai Tes: ")
	if m.NilaiTes >= 60 {
		m.Status = "Diterima"
	} else {
		m.Status = "Ditolak"
	}
	daftarMahasiswa[jumlahMahasiswa] = m
	jumlahMahasiswa++
	fmt.Println("Mahasiswa berhasil ditambahkan!")
}

func editMahasiswa() {
	id := inputString("Masukkan ID Mahasiswa yang akan diedit: ")
	idx := sequentialSearchByID(id)
	if idx == -1 {
		fmt.Println("Mahasiswa tidak ditemukan.")
		return
	}
	m := &daftarMahasiswa[idx]
	m.Nama = inputString("Nama baru: ")

	namaJurusanInput := inputString("Nama Jurusan baru: ")
	jurusanID := findJurusanIDByName(namaJurusanInput)

	if jurusanID == "" {
		fmt.Printf("Jurusan '%s' tidak ditemukan. Perubahan jurusan dibatalkan.\n", namaJurusanInput)
		return
	}
	m.JurusanID = jurusanID // Update ID jurusan yang ditemukan

	m.NilaiTes = inputInt("Nilai Tes baru: ")
	if m.NilaiTes >= 60 {
		m.Status = "Diterima"
	} else {
		m.Status = "Ditolak"
	}
	fmt.Println("Mahasiswa berhasil diubah!")
}

func hapusMahasiswa() {
	id := inputString("Masukkan ID Mahasiswa yang akan dihapus: ")
	idx := sequentialSearchByID(id) // Moved to Search section for clarity
	if idx == -1 {
		fmt.Println("Mahasiswa tidak ditemukan.")
		return
	}
	for i := idx; i < jumlahMahasiswa-1; i++ {
		daftarMahasiswa[i] = daftarMahasiswa[i+1]
	}
	jumlahMahasiswa--
	fmt.Println("Mahasiswa berhasil dihapus!")
}

func tampilMahasiswa() {
	if jumlahMahasiswa == 0 {
		fmt.Println("Belum Ada Data Mahasiswa.")
		return
	}
	fmt.Println("\n--- Data Mahasiswa ---")
	for i := 0; i < jumlahMahasiswa; i++ {
		m := daftarMahasiswa[i]
		jurusanNama := "Tidak Diketahui"
		for j := 0; j < jumlahJurusan; j++ {
			if daftarJurusan[j].ID == m.JurusanID {
				jurusanNama = daftarJurusan[j].Nama
				break
			}
		}
		fmt.Printf("[%d] ID: %s | Nama: %s | Nilai Tes: %d | Jurusan: %s | Status: %s\n", i+1, m.ID, m.Nama, m.NilaiTes, jurusanNama, m.Status)
	}
}

// Jurusan
func tambahJurusan() {
	if jumlahJurusan >= MAX_JURUSAN {
		fmt.Println("Kapasitas jurusan penuh!")
		return
	}
	j := Jurusan{}
	j.ID = inputString("ID Jurusan: ")
	j.Nama = inputString("Nama Jurusan: ")
	daftarJurusan[jumlahJurusan] = j
	jumlahJurusan++ // Menambah jumlah jurusan dengan terurut
	fmt.Println("Jurusan berhasil ditambahkan!")
}

func tampilJurusan() {
	if jumlahJurusan == 0 {
		fmt.Println("Belum Ada Data Jurusan.")
		return
	}
	fmt.Println("\n--- Data Jurusan ---")
	for i := 0; i < jumlahJurusan; i++ {
		j := daftarJurusan[i]
		fmt.Printf("[%d] ID: %s | Nama: %s\n", i+1, j.ID, j.Nama)
	}
}

// Urutkan mahasiswa
func selectionSortByNilai(asc bool) {
	for i := 0; i < jumlahMahasiswa-1; i++ {
		idx := i
		for j := i + 1; j < jumlahMahasiswa; j++ {
			if (asc && daftarMahasiswa[j].NilaiTes < daftarMahasiswa[idx].NilaiTes) || // Ascending untuk kecil ke besar
				(!asc && daftarMahasiswa[j].NilaiTes > daftarMahasiswa[idx].NilaiTes) { //Descending untuk besar ke kecil
				idx = j
			}
		}
		daftarMahasiswa[i], daftarMahasiswa[idx] = daftarMahasiswa[idx], daftarMahasiswa[i]
	}
}

func insertionSortByNama(asc bool) {
	for i := 1; i < jumlahMahasiswa; i++ {
		temp := daftarMahasiswa[i]
		j := i - 1
		for j >= 0 && ((asc && temp.Nama < daftarMahasiswa[j].Nama) || // Ascending untuk A-Z
			(!asc && temp.Nama > daftarMahasiswa[j].Nama)) { // Descending untuk Z-A
			daftarMahasiswa[j+1] = daftarMahasiswa[j]
			j-- // Mengurangi indeks j
		}
		daftarMahasiswa[j+1] = temp
	}
}

// Search Mahasiswa
func binarySearchByNama(nama string) int {
	// Pastikan data sudah diurutkan berdasarkan nama (A-Z) sebelum memanggil fungsi ini.
	kiri := 0
	kanan := jumlahMahasiswa - 1
	for kiri <= kanan {
		tengah := (kiri + kanan) / 2

		if strings.EqualFold(daftarMahasiswa[tengah].Nama, nama) {
			return tengah
		} else if strings.ToLower(daftarMahasiswa[tengah].Nama) < strings.ToLower(nama) {
			kiri = tengah + 1
		} else {
			kanan = tengah - 1
		}
	}
	return -1
}

// Menu
func mainMenu() {
	for {
		fmt.Println("\n--- MENU ---")
		fmt.Println("\n--- Manajemen Mahasiswa ---")
		fmt.Println("1. Tambah Mahasiswa")
		fmt.Println("2. Tampilkan Mahasiswa")
		fmt.Println("3. Edit Mahasiswa")
		fmt.Println("4. Hapus Mahasiswa")
		fmt.Println("\n--- Manajemen Jurusan ---")
		fmt.Println("5. Tambah Jurusan")
		fmt.Println("6. Tampilkan Jurusan")
		fmt.Println("\n--- Sorting Mahasiswa ---")
		fmt.Println("7. Urutkan Mahasiswa Berdasarkan Nilai Tes Tertinggi")
		fmt.Println("8. Urutkan Mahasiswa Berdasarkan Nilai Tes Terendah")
		fmt.Println("9. Urutkan Mahasiswa Berdasarkan Nama A - Z")
		fmt.Println("10. Urutkan Mahasiswa Berdasarkan Nama Z - A")
		fmt.Println("\n--- Pencarian Mahasiswa ---")
		fmt.Println("11. Cari Mahasiswa Berdasarkan Nama")
		fmt.Println("\n--- Lain-lain ---")
		fmt.Println("0. Keluar")
		fmt.Print("\nPilih menu: ")
		var pilih int
		_, err := fmt.Scan(&pilih) // Use Scan to get input
		if err != nil {
			fmt.Println("Input tidak valid. Masukkan angka.")
			continue // Continue the loop to show the menu again
		}

		switch pilih {
		case 1:
			tambahMahasiswa()
		case 2:
			tampilMahasiswa()
		case 3:
			editMahasiswa()
		case 4:
			hapusMahasiswa()
		case 5:
			tambahJurusan()
		case 6:
			tampilJurusan()
		case 7:
			selectionSortByNilai(false) // Untuk tertinggi, urut descending
			fmt.Println("Data diurutkan berdasarkan nilai tes (Tertinggi ke Terendah).")
			tampilMahasiswa()
		case 8:
			selectionSortByNilai(true) // Untuk terendah, urut ascending
			fmt.Println("Data diurutkan berdasarkan nilai tes (Terendah ke Tertinggi).")
			tampilMahasiswa()
		case 9:
			insertionSortByNama(true)
			fmt.Println("Data diurutkan berdasarkan nama (A-Z).")
			tampilMahasiswa()
		case 10:
			insertionSortByNama(false)
			fmt.Println("Data diurutkan berdasarkan nama (Z-A).")
			tampilMahasiswa()
		case 11:
			nama := inputString("Masukkan nama yang dicari: ")
			// It's crucial to sort by name (A-Z) before performing a binary search for name
			insertionSortByNama(true)
			idx := binarySearchByNama(nama)
			if idx == -1 {
				fmt.Println("Mahasiswa tidak ditemukan.")
			} else {
				m := daftarMahasiswa[idx]
				// Opsional: Tampilkan nama jurusan juga di hasil pencarian
				jurusanNama := "Tidak Diketahui"
				for j := 0; j < jumlahJurusan; j++ {
					if daftarJurusan[j].ID == m.JurusanID {
						jurusanNama = daftarJurusan[j].Nama
						break
					}
				}
				fmt.Printf("Ditemukan: ID: %s | Nama: %s | Nilai Tes: %d | Jurusan: %s | Status: %s\n", m.ID, m.Nama, m.NilaiTes, jurusanNama, m.Status)
			}
		case 0:
			fmt.Println("Keluar dari program.")
			return
		default:
			fmt.Println("Pilihan tidak valid.")
		}
	}
}

func main() {
	mainMenu()
}
