package pegawaimodel

type Pegawai struct {
	ID     int    `json:"id"`
	Nama   string `json:"nama"`
	Alamat string `json:"alamat"`
}

var DataPegawai []Pegawai
var NextID int = 1
