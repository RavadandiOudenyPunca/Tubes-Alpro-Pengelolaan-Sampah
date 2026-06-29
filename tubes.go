package main

import "fmt"

const NMAX = 100

type Sampah struct {
	ID    int
	Nama  string
	Jenis string
	Berat float64
}

var data [NMAX]Sampah
var n int

func tambahData() {
	if n >= NMAX {
		fmt.Println("Data penuh")
		return
	}

	fmt.Print("ID: ")
	fmt.Scan(&data[n].ID)

	fmt.Print("Nama: ")
	fmt.Scan(&data[n].Nama)

	fmt.Print("Jenis (Organik/Anorganik/B3): ")
	fmt.Scan(&data[n].Jenis)

	fmt.Print("Berat: ")
	fmt.Scan(&data[n].Berat)

	n++
	fmt.Println("Data berhasil ditambah")
}

func tampilData() {
	var i int

	if n == 0 {
		fmt.Println("Belum ada data")
		return
	}

	fmt.Println("\n===== DATA SAMPAH =====")

	for i = 0; i < n; i++ {
		fmt.Printf("%d %s %s %.2f kg\n",
			data[i].ID,
			data[i].Nama,
			data[i].Jenis,
			data[i].Berat)
	}
}

func cariID(id int) int {
	var i int

	for i = 0; i < n; i++ {
		if data[i].ID == id {
			return i
		}
	}

	return -1
}

func cariNama(nama string) {
	var i int
	var ketemu bool

	ketemu = false

	for i = 0; i < n; i++ {
		if data[i].Nama == nama {

			if !ketemu {
				fmt.Println("Data ditemukan:")
			}

			fmt.Println(data[i])
			ketemu = true
		}
	}

	if !ketemu {
		fmt.Println("Data tidak ditemukan")
	}
}

func selectionSortID() {
	var pass, idxMin, i int
	var temp Sampah

	for pass = 0; pass < n-1; pass++ {

		idxMin = pass

		for i = pass + 1; i < n; i++ {
			if data[i].ID < data[idxMin].ID {
				idxMin = i
			}
		}

		temp = data[pass]
		data[pass] = data[idxMin]
		data[idxMin] = temp
	}
}
func selectionSortIDDesc() {
	var pass, idxMax, i int
	var temp Sampah

	for pass = 0; pass < n-1; pass++ {
		idxMax = pass

		for i = pass + 1; i < n; i++ {
			if data[i].ID > data[idxMax].ID {
				idxMax = i
			}
		}

		temp = data[pass]
		data[pass] = data[idxMax]
		data[idxMax] = temp
	}
}

func insertionSortNama() {
	var pass, i int
	var temp Sampah

	for pass = 1; pass < n; pass++ {

		temp = data[pass]
		i = pass

		for i > 0 && temp.Nama < data[i-1].Nama {
			data[i] = data[i-1]
			i--
		}

		data[i] = temp
	}
}
func hapusData() {
	var id int
	var idx, i int

	if n == 0 {
		fmt.Println("Belum ada data")
		return
	}

	fmt.Print("Masukkan ID yang akan dihapus: ")
	fmt.Scan(&id)

	idx = cariID(id)

	if idx == -1 {
		fmt.Println("Data tidak ditemukan")
		return
	}

	for i = idx; i < n-1; i++ {
		data[i] = data[i+1]
	}

	n--

	fmt.Println("Data berhasil dihapus")
}

func totalBerat() float64 {
	var i int
	var total float64

	for i = 0; i < n; i++ {
		total += data[i].Berat
	}

	return total
}

func statistikJenis() {
	var i int
	var organik, anorganik, b3 int

	for i = 0; i < n; i++ {

		if data[i].Jenis == "Organik" {
			organik++
		} else if data[i].Jenis == "Anorganik" {
			anorganik++
		} else if data[i].Jenis == "B3" {
			b3++
		}
	}

	fmt.Println("Organik   :", organik)
	fmt.Println("Anorganik :", anorganik)
	fmt.Println("B3        :", b3)
}

func main() {

	var pilih int
	var id int
	var nama string
	var idx int

	for {

		fmt.Println()
		fmt.Println("===== PENGELOLA SAMPAH =====")
		fmt.Println("1. Tambah Data")
		fmt.Println("2. Tampilkan Data")
		fmt.Println("3. Cari ID")
		fmt.Println("4. Cari Nama")
		fmt.Println("5. Urutkan ID Ascending")
		fmt.Println("6. Urutkan ID Descending")
		fmt.Println("7. Urutkan Nama")
		fmt.Println("8. Hapus Data")
		fmt.Println("9. Total Berat")
		fmt.Println("10. Statistik Jenis")
		fmt.Println("0. Keluar")
		fmt.Print("Pilih: ")
		fmt.Scan(&pilih)

		if pilih == 1 {

			tambahData()

		} else if pilih == 2 {
			tampilData()

		} else if pilih == 3 {

			fmt.Print("Masukkan ID: ")
			fmt.Scan(&id)

			idx = cariID(id)

			if idx == -1 {
				fmt.Println("Data tidak ditemukan")
			} else {
				fmt.Println("Data ditemukan:")
				fmt.Println(data[idx])
			}

		} else if pilih == 4 {

			fmt.Print("Masukkan Nama: ")
			fmt.Scan(&nama)

			cariNama(nama)

		} else if pilih == 5 {

			selectionSortID()
			fmt.Println("Data berhasil diurutkan berdasarkan ID (Ascending)")
			tampilData()

		} else if pilih == 7 {

			insertionSortNama()
			fmt.Println("Data berhasil diurutkan berdasarkan Nama")
			tampilData()

		} else if pilih == 6 {

			selectionSortIDDesc()
			fmt.Println("Data berhasil diurutkan berdasarkan ID (Descending)")
			tampilData()

		} else if pilih == 8 {

			hapusData()

		} else if pilih == 9 {

			fmt.Printf("Total Berat Sampah = %.2f kg\n", totalBerat())

		} else if pilih == 10 {

			statistikJenis()

		} else if pilih == 0 {

			fmt.Println("Program selesai")
			return

		} else {

			fmt.Println("Pilihan tidak valid")

		}
	}
}
