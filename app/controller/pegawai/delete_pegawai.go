package pegawai

import (
	"net/http"
	"project3/db"
	"strconv"
)

func DeletePegawai(res http.ResponseWriter, req *http.Request) {
	idStr := req.URL.Query().Get("id")
	id, _ := strconv.Atoi(idStr)

	// delete from exec
	del, err := db.DB.Exec("DELETE FROM pegawai WHERE id = $1", id)
	if err != nil {
		http.Error(res, "gagal menghapus data", http.StatusInternalServerError)
		return
	}
	rowsAffected, _ := del.RowsAffected()
	if rowsAffected == 0 {
		http.Error(res, "tidak ditemukan", http.StatusNotFound)
		return
	}
	res.WriteHeader(http.StatusOK)
}
