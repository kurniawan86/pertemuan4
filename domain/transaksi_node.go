package domain

type TransaksiPenjualan struct {
	IdPenjualan      int
	TanggalPenjualan string
	MenuPenjualan    Menu
	PaketPenjualan   PaketMenu
	JenisTransaksi   string
	NominalTransaksi int
	Diskon           float32
	DP               int
	Lunas            float32
}
