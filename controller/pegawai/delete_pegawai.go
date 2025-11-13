package pegawai

import (
	"encoding/json"
	"net/http"
	pegawaimodel "project3/model"
	"strconv"
)

func DeletePegawai(res http.ResponseWriter, req *http.Request) {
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
	for i, p := range pegawaimodel.DataPegawai {
		if p.ID == id {
			pegawaimodel.DataPegawai = append(pegawaimodel.DataPegawai[:i], pegawaimodel.DataPegawai[i+1:]...)
			res.Header().Set("Content-Type", "application/json")
			json.NewEncoder(res).Encode(map[string]string{"message": "Dengan id " + idStr + " telah dihapus"})
			return
		}
	}
	http.Error(res, "Pegawai not found", http.StatusNotFound)
}
