package domain

type Menu struct {
	IdMenu     int
	NamaMenu   string
	Harga      int
	Keterangan string
}

type PaketMenu struct {
	NamaPaket   string
	MenuPembuka Menu
	MenuUtana   Menu
	MenuPenutup Menu
	Harga       int
}
