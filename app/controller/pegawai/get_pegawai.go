package pegawai

import (
	"encoding/json"
	"net/http"
	pegawaimodel "project3/app/model"
	"project3/db"
)

func GetPegawai(res http.ResponseWriter, req *http.Request) {
	rows, err := db.DB.Query("SELECT id, nama, alamat FROM pegawai")
	if err != nil {
		http.Error(res, "Failed to retrieve data", http.StatusInternalServerError)
		return
	}
	defer rows.Close()
	var pegawailist []pegawaimodel.Pegawai
	for rows.Next() {
		var pegawai pegawaimodel.Pegawai
		if err := rows.Scan(&pegawai.ID, &pegawai.Nama, &pegawai.Alamat); err != nil {
			http.Error(res, "gagal mengambil data", http.StatusInternalServerError)
			return
		}
		pegawailist = append(pegawailist, pegawai)
	}
	res.Header().Set("Content-Type", "application/json")
	json.NewEncoder(res).Encode(pegawailist)
}
