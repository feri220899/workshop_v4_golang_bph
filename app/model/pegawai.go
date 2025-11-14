package pegawaimodel

type Pegawai struct {
	ID     int    `json:"id"`
	Nama   string `json:"nama"`
	Alamat string `json:"alamat"`
}

var DataPegawai []Pegawai
var NextID int = 1

type SaldoPegawai struct {
	ID          int     `json:"id"`
	Idpegawai   int     `json:"id_pegawai"`
	Pemasukan   float64 `json:"pemasukan"`
	Pengeluaran float64 `json:"pengeluaran"`
}

var DataSaldoPegawai []SaldoPegawai
var NextSaldoID int = 1
