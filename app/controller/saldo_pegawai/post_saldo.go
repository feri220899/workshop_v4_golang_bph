package saldopegawai

import (
	"encoding/json"
	"net/http"
	pegawaimodel "project3/app/model"
	"project3/db"
)

func PostSaldoPegawai(res http.ResponseWriter, req *http.Request) {
	var saldo pegawaimodel.SaldoPegawai
	if err := json.NewDecoder(req.Body).Decode(&saldo); err != nil {
		http.Error(res, err.Error(), http.StatusBadRequest)
		return
	}
	err := db.DB.QueryRow(
		"INSERT INTO saldo_pegawai (id_pegawai, pemasukan, pengeluaran) VALUES ($1, $2, $3) RETURNING id",
		saldo.Idpegawai, saldo.Pemasukan, saldo.Pengeluaran,
	).Scan(&saldo.ID)
	if err != nil {
		http.Error(res, "Failed to insert saldo data", http.StatusInternalServerError)
		return
	}
	res.Header().Set("Content-Type", "application/json")
	json.NewEncoder(res).Encode(saldo)
}
