package saldopegawai

import (
	"html/template"
	"net/http"
	pegawaimodel "project3/app/model"
	"project3/db"
)

type GetPegawaiWithAllSaldoResponse struct {
	Pegawai pegawaimodel.Pegawai        `json:"pegawai"`
	Saldo   []pegawaimodel.SaldoPegawai `json:"saldo_pegawai"`
}

var tmpl *template.Template

func GetSaldoAllPegawai(res http.ResponseWriter, req *http.Request) {
	pegawai, err := db.DB.Query("SELECT id, nama, alamat FROM pegawai")
	if err != nil {
		http.Error(res, "Failed to retrieve pegawai data", http.StatusInternalServerError)
		return
	}
	defer pegawai.Close()
	var result []GetPegawaiWithAllSaldoResponse
	for pegawai.Next() {
		var p pegawaimodel.Pegawai
		if err := pegawai.Scan(&p.ID, &p.Nama, &p.Alamat); err != nil {
			http.Error(res, "Failed to scan pegawai data", http.StatusInternalServerError)
			return
		}
		saldoRows, err := db.DB.Query("SELECT id, id_pegawai, pemasukan, pengeluaran FROM saldo_pegawai WHERE id_pegawai = $1", p.ID)
		if err != nil {
			http.Error(res, "gagal mengambil data saldo", http.StatusInternalServerError)
			return
		}
		defer saldoRows.Close()
		var saldos []pegawaimodel.SaldoPegawai
		for saldoRows.Next() {
			var s pegawaimodel.SaldoPegawai
			if err := saldoRows.Scan(&s.ID, &s.Idpegawai, &s.Pemasukan, &s.Pengeluaran); err != nil {
				http.Error(res, "Failed to scan saldo data", http.StatusInternalServerError)
				return
			}
			saldos = append(saldos, s)
		}
		result = append(result, GetPegawaiWithAllSaldoResponse{
			Pegawai: p,
			Saldo:   saldos,
		})
	}
	tmpl = template.Must(template.ParseGlob("views/*.html"))
	tmpl.ExecuteTemplate(res, "index.html", result)
}
