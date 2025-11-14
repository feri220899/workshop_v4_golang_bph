package saldopegawai

import (
	"encoding/json"
	"net/http"
	"project3/db"
	"strconv"
)

func DeleteSaldoPegawai(res http.ResponseWriter, req *http.Request) {
	id_string := req.URL.Query().Get("id")
	id, _ := strconv.Atoi(id_string)
	_, err := db.DB.Exec("DELETE FROM saldo_pegawai WHERE id = $1", id)
	if err != nil {
		http.Error(res, "Failed to delete saldo data", http.StatusInternalServerError)
		return
	}
	res.Header().Set("Content-Type", "application/json")
	json.NewEncoder(res).Encode("Saldo pegawai berhasil dihapus")
}
