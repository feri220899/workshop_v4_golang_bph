package pegawai

import (
	"encoding/json"
	"net/http"
	pegawaimodel "project3/model"
)

func GetPegawai(res http.ResponseWriter, req *http.Request) {
	res.Header().Set("Content-Type", "application/json")
	json.NewEncoder(res).Encode(pegawaimodel.DataPegawai)
}
