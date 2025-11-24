package saldopegawai

import (
	"encoding/json"
	"net/http"
	pegawaimodel "project3/app/model"
	"project3/db"
	"strconv"
)

func PutSaldoPegawai(res http.ResponseWriter, req *http.Request) {
	id_string := req.URL.Query().Get("id")
	id, _ := strconv.Atoi(id_string)
	var saldo pegawaimodel.SaldoPegawai
	if err := json.NewDecoder(req.Body).Decode(&saldo); err != nil {
		http.Error(res, err.Error(), http.StatusBadRequest)
		return
	}

	_, err := db.DB.Exec(
		"UPDATE saldo_pegawai SET  pemasukan = $1, pengeluaran = $2 WHERE id = $3",
		saldo.Pemasukan, saldo.Pengeluaran, id,
	)
	if err != nil {
		http.Error(res, "Failed to update saldo data", http.StatusInternalServerError)
		return
	}
	res.Header().Set("Content-Type", "application/json")
	json.NewEncoder(res).Encode("Saldo pegawai berhasil diperbarui")
}
