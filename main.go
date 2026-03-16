package main

import (
	"fmt"
	"pertemuan3/model"
	"pertemuan3/view"
)

func loadData() {
	model.MenuInsertStatic()
}
func menuCRUDMenu() {

	for {
		fmt.Println()
		fmt.Println("===== MANAJEMEN MENU =====")
		fmt.Println("1. Insert Menu")
		fmt.Println("2. Update Menu")
		fmt.Println("3. Delete Menu")
		fmt.Println("4. View Menu")
		fmt.Println("5. Kembali")

		var pilih int
		fmt.Print("Pilih menu : ")
		fmt.Scanln(&pilih)

		switch pilih {

		case 1:
			view.MenuInsertView()

		case 2:
			view.MenuUpdateView()

		case 3:
			view.MenuDeleteView()

		case 4:
			view.MenuViewAll()

		case 5:
			return

		default:
			fmt.Println("Menu tidak tersedia")
		}
	}
}
func main() {

	loadData()

	for {
		fmt.Println()
		fmt.Println("===== MENU UTAMA =====")
		fmt.Println("1. Manajemen Data Menu")
		fmt.Println("2. Manajemen Paket")
		fmt.Println("3. Transaksi Penjualan")
		fmt.Println("4. Keluar")

		var pilih int
		fmt.Print("Pilih menu : ")
		fmt.Scanln(&pilih)

		switch pilih {

		case 1:
			menuCRUDMenu()

		case 2:
			fmt.Println("Fitur manajemen paket belum dibuat")

		case 3:
			fmt.Println("Fitur transaksi penjualan belum dibuat")

		case 4:
			fmt.Println("Program selesai")
			return

		default:
			fmt.Println("Menu tidak tersedia")
		}
	}
}
