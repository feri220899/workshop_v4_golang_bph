package pegawai

import (
	"encoding/json"
	"fmt"
	"net/http"
	pegawaimodel "project3/app/model"
	"project3/db"
)

func PostPegawai(res http.ResponseWriter, req *http.Request) {
	var pegawai pegawaimodel.Pegawai
	if err := json.NewDecoder(req.Body).Decode(&pegawai); err != nil {
		http.Error(res, err.Error(), http.StatusBadRequest)
		return
	}

	err := db.DB.QueryRow(
		"INSERT INTO pegawai (nama, alamat) VALUES ($1, $2) RETURNING id",
		pegawai.Nama, pegawai.Alamat,
	).Scan(&pegawai.ID)
	if err != nil {
		fmt.Println("Insert ERROR:", err)
		http.Error(res, "Failed to insert data", http.StatusInternalServerError)
		return
	}
	res.Header().Set("Content-Type", "application/json")
	json.NewEncoder(res).Encode(pegawai)
}
