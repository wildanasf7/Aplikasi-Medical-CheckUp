package main
import "fmt"

const nmax = 1001
type pasien struct {
	id, nama, gender    string
	usia, tinggi, BB    int
	TD, ST, kol         int
	tgl, bln, thn       int 
	namaP, jenisLayanan string 
	biaya               int    
}

type arr [nmax]pasien

// Prosedur untuk menambahkan data pasien dan paket MCU ke dalam array
// IS: Array A terdefinisi dengan jumlah elemen n (n >= 0)
// FS: Array A bertambah dengan data pasien baru yang diinput oleh pengguna hingga pengguna mengetik 'done' pada ID atau array penuh (n == nmax). Nilai n terupdate secara pass-by-reference.
func tambahData(A *arr, n *int) {
	var id string
	fmt.Println("\n--- INPUT DATA PASIEN & PAKET ---\nKetik 'done' pada bagian ID untuk selesai.")
	fmt.Print("Masukkan ID Pasien: ")
	fmt.Scan(&id)

	for *n < nmax && id != "done" {
		A[*n].id = id
		fmt.Println("Format data: Nama Gender Usia Tinggi BB TekananDarah SuhuTubuh Kolesterol")
		fmt.Scan(&A[*n].nama, &A[*n].gender, &A[*n].usia, &A[*n].tinggi, &A[*n].BB, &A[*n].TD, &A[*n].ST, &A[*n].kol)
		fmt.Println("Format Paket: Tgl Bln Thn NamaPaket JenisLayanan(umum/mahasiswa)")
		fmt.Scan(&A[*n].tgl, &A[*n].bln, &A[*n].thn, &A[*n].namaP, &A[*n].jenisLayanan)

		A[*n].biaya = 100
		if A[*n].jenisLayanan == "umum" {
			A[*n].biaya = 200
		} else if A[*n].jenisLayanan != "mahasiswa" {
			A[*n].biaya = 0
		}
		*n++
		if *n < nmax {
			fmt.Print("\nMasukkan ID Pasien berikutnya (atau ketik 'done'): ")
			fmt.Scan(&id)
		}
	}
}

// Prosedur untuk menampilkan seluruh data pasien secara umum ke layar
// IS: Array A berisi n data pasien terdefinisi (n >= 0)
// FS: Seluruh n data pasien di dalam array A tercetak ke layar sesuai format. Jika n == 0, menampilkan pesan "Data kosong."
func cetak(A arr, n int) {
	fmt.Println("\n--- DAFTAR DATA PASIEN SECARA UMUM ---")
	for i := 0; i < n; i++ {
		fmt.Printf("[%s] %s | %s | %d thn | %d cm | %d Kg | Tgl MCU: %02d-%02d-%04d | Paket: %s (%s)\n",
			A[i].id, A[i].nama, A[i].gender, A[i].usia, A[i].tinggi, A[i].BB, A[i].tgl, A[i].bln, A[i].thn, A[i].namaP, A[i].jenisLayanan)
	}
	if n == 0 {
		fmt.Println("Data kosong.")
	}
}

// Prosedur untuk mengubah (edit) data pasien berdasarkan nama yang dicari
// IS: Array A berisi n data pasien terdefinisi, variabel v bertipe string berisi nama pasien yang dicari
// FS: Jika nama v ditemukan (sequential search), data pasien tersebut diperbarui berdasarkan input baru dari pengguna. Jika tidak ditemukan, menampilkan pesan error.
func ganti(A *arr, n int, v string) {
	idx := -1
	for i := 0; i < n && idx == -1; i++ {
		if v == A[i].nama {
			idx = i
		}
	}
	if idx == -1 {
		fmt.Println("Nama yang ingin diubah tidak ditemukan")
		return
	}
	fmt.Println("Masukkan data BARU secara lengkap!\nFormat: ID Nama Gender Usia Tinggi BB TekananDarah SuhuTubuh Kolesterol")
	fmt.Scan(&A[idx].id, &A[idx].nama, &A[idx].gender, &A[idx].usia, &A[idx].tinggi, &A[idx].BB, &A[idx].TD, &A[idx].ST, &A[idx].kol)
	fmt.Println("Format Paket BARU: Tgl Bln Thn NamaPaket JenisLayanan(umum/mahasiswa)")
	fmt.Scan(&A[idx].tgl, &A[idx].bln, &A[idx].thn, &A[idx].namaP, &A[idx].jenisLayanan)
	A[idx].biaya = 100
	if A[idx].jenisLayanan == "umum" {
		A[idx].biaya = 200
	}
	fmt.Println("Seluruh berkas records berhasil diperbarui!")
}

// Prosedur untuk menghapus data pasien berdasarkan nama dari database statis array
// IS: Array A berisi n data pasien terdefinisi, name bertipe string berisi nama pasien yang akan dihapus
// FS: Jika name ditemukan, elemen array pada indeks tersebut dihapus, data setelahnya digeser ke kiri, dan nilai n berkurang 1. Jika tidak ditemukan, array tetap dan mencetak pesan error.
func hapus(A *arr, n *int, name string) {
	idx := -1
	for i := 0; i < *n && idx == -1; i++ {
		if name == A[i].nama {
			idx = i
		}
	}
	if idx == -1 {
		fmt.Println("Nama tidak ditemukan")
		return
	}
	for i := idx; i < *n-1; i++ {
		A[i] = A[i+1]
	}
	*n--
	fmt.Println("Data berhasil dihapus dari database statis.")
}

// Prosedur untuk menghitung dan mencetak laporan pemasukan rumah sakit pada periode bulan dan tahun tertentu
// IS: Array A berisi n data pasien terdefinisi, bln dan thn mewakili periode bulan dan tahun laporan yang dicari
// FS: Menampilkan daftar transaksi pasien yang sesuai dengan kriteria periode dan mencetak total akumulasi biaya (pemasukan) periode tersebut ke layar.
func laporanPemasukanPeriode(A arr, n, bln, thn int) {
	totalBiaya := 0
	fmt.Printf("\n--- LAPORAN PEMASUKAN PERIODE %02d-%04d ---\n", bln, thn)
	for i := 0; i < n; i++ {
		if A[i].bln == bln && A[i].thn == thn {
			fmt.Printf("Tgl: %02d | Nama Pasien: %-10s | Jenis Layanan: %-10s | Biaya: %d rb\n", A[i].tgl, A[i].nama, A[i].jenisLayanan, A[i].biaya)
			totalBiaya += A[i].biaya
		}
	}
	fmt.Printf("-----------------------------------------------------\nTotal Pemasukan Rumah Sakit Periode Ini: %d rb\n", totalBiaya)
}

// Prosedur untuk mencari dan menampilkan daftar pasien yang mengambil nama paket tertentu
// IS: Array A berisi n data pasien terdefinisi, paket bertipe string berisi nama paket yang dicari
// FS: Menampilkan semua informasi pasien yang memiliki nama paket sesuai kriteria pencarian ke layar. Jika tidak ada, menampilkan pesan tidak ditemukan.
func cariBerdasarPaket(A arr, n int, paket string) {
	fmt.Printf("\n--- HASIL PENCARIAN PAKET: %s ---\n", paket)
	ketemu := false
	for i := 0; i < n; i++ {
		if A[i].namaP == paket {
			fmt.Printf("[%s] %s | Layanan: %s | Tgl MCU: %02d-%02d-%04d\n", A[i].id, A[i].nama, A[i].jenisLayanan, A[i].tgl, A[i].bln, A[i].thn)
			ketemu = true
		}
	}
	if !ketemu {
		fmt.Println("Tidak ada pasien yang memesan paket tersebut.")
	}
}

// Prosedur untuk mencari dan menampilkan daftar pasien yang melakukan MCU pada tanggal, bulan, dan tahun spesifik
// IS: Array A berisi n data pasien terdefinisi, tgl, bln, dan thn berisi parameter waktu kunjungan yang dicari
// FS: Menampilkan semua informasi pasien yang melakukan MCU sesuai tanggal periode ke layar. Jika tidak ditemukan, menampilkan pesan error.
func cariBerdasarPeriode(A arr, n, tgl, bln, thn int) {
	fmt.Printf("\n--- HASIL PENCARIAN PERIODE MCU %02d-%02d-%04d ---\n", tgl, bln, thn)
	ketemu := false
	for i := 0; i < n; i++ {
		if A[i].tgl == tgl && A[i].bln == bln && A[i].thn == thn {
			fmt.Printf("[%s] %s | Paket: %s | Usia: %d\n", A[i].id, A[i].nama, A[i].namaP, A[i].usia)
			ketemu = true
		}
	}
	if !ketemu {
		fmt.Println("Tidak ditemukan riwayat kunjungan pasien pada tanggal tersebut.")
	}
}

// Prosedur untuk mencari data pasien berdasarkan nama menggunakan algoritma pencarian biner (Binary Search)
// IS: Array A berisi n data pasien terdefinisi, o bertipe string berisi nama pasien yang dicari
// FS: Array A diurutkan terlebih dahulu berdasarkan nama secara alfabetis dengan Selection Sort, kemudian dicari menggunakan Binary Search. Menampilkan data pasien ke layar jika ditemukan, atau pesan error jika tidak ada.
func cariBerdasarNamaBinary(A *arr, n int, o string) {
	for i := 0; i < n-1; i++ {
		idxMin := i
		for j := i + 1; j < n; j++ {
			if A[j].nama < A[idxMin].nama {
				idxMin = j
			}
		}
		A[i], A[idxMin] = A[idxMin], A[i]
	}

	low, high, idx := 0, n-1, -1
	for low <= high && idx == -1 {
		mid := (low + high) / 2
		if A[mid].nama == o {
			idx = mid
		} else if A[mid].nama < o {
			low = mid + 1
		} else {
			high = mid - 1
		}
	}
	if idx == -1 {
		fmt.Println("Pasien dengan nama tersebut tidak ditemukan.")
		return
	}
	fmt.Printf("\n[KETEMU VIA BINARY SEARCH] ID: %s | Nama: %s | Gender: %s | Paket: %s\n", A[idx].id, A[idx].nama, A[idx].gender, A[idx].namaP)
}

// Prosedur untuk mengurutkan data pasien berdasarkan waktu kunjungan MCU menggunakan algoritma Selection Sort
// IS: Array A berisi n data pasien terdefinisi, asc bernilai boolean penentu arah urutan
// FS: Array A terurut berdasarkan kronologi waktu MCU (Thn-Bln-Tgl) secara Ascending (jika asc == true) atau Descending (jika asc == false).
func urutWaktuSelection(A *arr, n int, asc bool) {
	for i := 0; i < n-1; i++ {
		idxExtreme := i
		for j := i + 1; j < n; j++ {
			v1 := A[j].thn*10000 + A[j].bln*100 + A[j].tgl
			v2 := A[idxExtreme].thn*10000 + A[idxExtreme].bln*100 + A[idxExtreme].tgl
			if (asc && v1 < v2) || (!asc && v1 > v2) {
				idxExtreme = j
			}
		}
		A[i], A[idxExtreme] = A[idxExtreme], A[i]
	}
}

// Prosedur untuk mengurutkan data pasien berdasarkan nama paket MCU menggunakan algoritma Insertion Sort
// IS: Array A berisi n data pasien terdefinisi, asc bernilai boolean penentu arah urutan
// FS: Array A terurut berdasarkan nama paket secara leksikografis/alfabetis secara Ascending (jika asc == true) atau Descending (jika asc == false).
func urutPaketInsertion(A *arr, n int, asc bool) {
	for i := 1; i < n; i++ {
		key := A[i]
		j := i - 1
		for j >= 0 && ((asc && A[j].namaP > key.namaP) || (!asc && A[j].namaP < key.namaP)) {
			A[j+1] = A[j]
			j--
		}
		A[j+1] = key
	}
}

// Prosedur untuk mencetak rekapitulasi analisis medis/kesehatan (MCU) dari setiap pasien
// IS: Array A berisi n data pasien beserta rekam medis mentahnya terdefinisi
// FS: Menampilkan analisis status Berat Badan ideal, status Kolesterol, status Tekanan Darah, status Suhu Tubuh, serta kesimpulan akhir ("SEHAT SUKSES" atau "PERLU OBSERVASI") ke layar untuk seluruh n pasien.
func MCU(A arr, n int) {
	var bbIdeal int
	var statusBB, statusTD, statusST, statusKol string
	fmt.Println("\n--- REKAPITULASI HASIL KESEHATAN (MCU) ---")

	for i := 0; i < n; i++ {
		p := A[i]
		factor := 15
		if p.gender == "Pria" && p.usia >= 12 && p.usia <= 17 {
			factor = 10
		} else if p.gender != "Pria" {
			if p.usia >= 12 && p.usia <= 17 {
				factor = 15
			} else {
				factor = 20
			}
		}
		bbIdeal = (p.tinggi - 100) - ((p.tinggi - 100) * factor / 100)

		statusKol = "Tinggi"
		if p.kol < 200 {
			statusKol = "Normal"
		} else if p.kol <= 239 {
			statusKol = "Borderline"
		}

		statusBB = "Ideal"
		if p.BB < bbIdeal-5 {
			statusBB = "Kurus"
		} else if p.BB > bbIdeal+5 {
			statusBB = "Gemuk"
		}

		statusTD = "Normal"
		if p.TD < 90 {
			statusTD = "Rendah"
		} else if p.TD > 120 {
			statusTD = "Tinggi"
		}

		statusST = "Normal"
		if p.ST < 36 {
			statusST = "Hipotermia"
		} else if p.ST > 37 {
			statusST = "Demam"
		}
		fmt.Printf("========================================\n"+
			"ID Pasien : %s\nNama      : %s\nPaket MCU : %s (%s)\nWaktu MCU : %02d-%02d-%04d\n"+
			"Status BB : %s (Ideal: %d kg)\nStatus Kol: %s\nStatus TD : %s\nStatus ST : %s\n",
			p.id, p.nama, p.namaP, p.jenisLayanan, p.tgl, p.bln, p.thn, statusBB, bbIdeal, statusKol, statusTD, statusST)
		if statusBB == "Ideal" && statusTD == "Normal" && statusST == "Normal" && statusKol == "Normal" {
			fmt.Println("KESIMPULAN: SEHAT SUKSES")
		} else {
			fmt.Println("KESIMPULAN: PERLU OBSERVASI MEDIS LANJUTAN")
		}
		fmt.Println("========================================")
	}
	if n == 0 {
		fmt.Println("Tidak ada data rekapitulasi MCU.")
	}
}

func main() {
	var A arr
	var n, x, urutOpt, tglFilt, blnFilt, thnPilt int
	var namaCari, paketCari, namaHapus, namaGanti string
	running := true

	for running {
		fmt.Print("\n$$$$$$$$$ MEDICAL CHECK-UP APP KING EMYU $$$$$$$$$\n" +
			"1. Input/Tambah Data Pasien & Paket MCU\n2. Tampilkan Semua Pasien\n" +
			"3. Edit/Ubah Data (Pasien, Paket, & Hasil)\n4. Hapus Data Pasien\n" +
			"5. Cetak Hasil/Rekapitulasi MCU\n6. Laporan Pemasukan pada Periode Tertentu\n" +
			"7. Pencarian Pasien Berdasarkan Nama (Binary Search)\n8. Pencarian Pasien Berdasarkan Paket tertentu\n" +
			"9. Pencarian Pasien Berdasarkan Periode tertentu\n10. Urutkan Data Pasien Berdasarkan Waktu MCU (Selection Sort)\n" +
			"11. Urutkan Data Pasien Berdasarkan Paket MCU (Insertion Sort)\n12. Keluar Aplikasi\n" +
			"-----------------------------------------------------\nPilih Menu: ")
		fmt.Scan(&x)
		switch x {
		case 12:
			fmt.Println("Terimakasih telah menggunakan aplikasi KING EMYU!")
			running = false
		case 1:
			tambahData(&A, &n)
		case 2:
			cetak(A, n)
		case 3:
			fmt.Print("Masukkan nama pasien yang ingin diubah bos!: ")
			fmt.Scan(&namaGanti)
			ganti(&A, n, namaGanti)
		case 4:
			fmt.Print("Masukkan nama pasien yang ingin dihapus bro!: ")
			fmt.Scan(&namaHapus)
			hapus(&A, &n, namaHapus)
		case 5:
			MCU(A, n)
		case 6:
			fmt.Print("Masukkan Bulan & Tahun laporan (Pisah spasi ye): ")
			fmt.Scan(&blnFilt, &thnPilt)
			laporanPemasukanPeriode(A, n, blnFilt, thnPilt)
		case 7:
			fmt.Print("Masukkan nama pasien yang dicari bosq!: ")
			fmt.Scan(&namaCari)
			cariBerdasarNamaBinary(&A, n, namaCari)
		case 8:
			fmt.Print("Masukkan nama paket yang dicari yuk! (contoh: Gold): ")
			fmt.Scan(&paketCari)
			cariBerdasarPaket(A, n, paketCari)
		case 9:
			fmt.Print("Masukkan Tanggal, Bulan, Tahun periode (Pisah spasi juga ye): ")
			fmt.Scan(&tglFilt, &blnFilt, &thnPilt)
			cariBerdasarPeriode(A, n, tglFilt, blnFilt, thnPilt)
		case 10:
			fmt.Print("Pilih Urutan (1. Ascending / 2. Descending): ")
			fmt.Scan(&urutOpt)
			urutWaktuSelection(&A, n, urutOpt == 1)
			cetak(A, n)
		case 11:
			fmt.Print("Pilih Urutan (1. Ascending / 2. Descending): ")
			fmt.Scan(&urutOpt)
			urutPaketInsertion(&A, n, urutOpt == 1)
			cetak(A, n)
		default:
			fmt.Println("Pilihan menu ga valid cees!")
		}
	}
}