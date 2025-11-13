package pegawai

import (
	"encoding/json"
	"net/http"
	pegawaimodel "project3/model"
)

func PostPegawai(res http.ResponseWriter, req *http.Request) {
	var newPegawai pegawaimodel.Pegawai
	err := json.NewDecoder(req.Body).Decode(&newPegawai)
	if err != nil {
		http.Error(res, "Invalid input", http.StatusBadRequest)
		return
	}
	newPegawai.ID = pegawaimodel.NextID
	pegawaimodel.NextID++
	pegawaimodel.DataPegawai = append(pegawaimodel.DataPegawai, newPegawai)
	json.NewEncoder(res).Encode(newPegawai)
}
