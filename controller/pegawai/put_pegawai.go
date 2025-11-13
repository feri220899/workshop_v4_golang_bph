package pegawai

import (
	"encoding/json"
	"net/http"
	pegawaimodel "project3/model"
	"strconv"
)

func PutPegawai(res http.ResponseWriter, req *http.Request) {
	idStr := req.URL.Query().Get("id")
	if idStr == "" {
		http.Error(res, "ID is required", http.StatusBadRequest)
		return
	}
	id, err := strconv.Atoi(idStr)
	if err != nil {
		http.Error(res, "Invalid ID", http.StatusBadRequest)
		return
	}
	var updatedPegawai pegawaimodel.Pegawai
	err = json.NewDecoder(req.Body).Decode(&updatedPegawai)
	if err != nil {
		http.Error(res, "Invalid input", http.StatusBadRequest)
		return
	}
	for i, p := range pegawaimodel.DataPegawai {
		if p.ID == id {
			updatedPegawai.ID = id
			pegawaimodel.DataPegawai[i] = updatedPegawai
			res.Header().Set("Content-Type", "application/json")
			json.NewEncoder(res).Encode(updatedPegawai)
			return
		}
	}
	http.Error(res, "Pegawai not found", http.StatusNotFound)
}
