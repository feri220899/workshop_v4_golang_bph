package pegawai

import (
	"encoding/json"
	"net/http"
	pegawaimodel "project3/app/model"
	"project3/db"
	"strconv"
)

func PutPegawai(res http.ResponseWriter, req *http.Request) {
	idStr := req.URL.Query().Get("id")
	id, _ := strconv.Atoi(idStr)
	var updatedPegawai pegawaimodel.Pegawai
	json.NewDecoder(req.Body).Decode(&updatedPegawai)

	put, err := db.DB.Exec("UPDATE pegawai SET nama = $1, alamat = $2 WHERE id = $3", updatedPegawai.Nama, updatedPegawai.Alamat, id)
	if err != nil {
		http.Error(res, "Failed to update data", http.StatusInternalServerError)
		return
	}
	rowsAffected, _ := put.RowsAffected()
	if rowsAffected == 0 {
		http.Error(res, "Pegawai not found", http.StatusNotFound)
		return
	}
	res.WriteHeader(http.StatusOK)
}
