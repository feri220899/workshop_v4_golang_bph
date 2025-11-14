package main

import (
	"net/http"
	pegawai "project3/app/controller/pegawai"
	saldopegawai "project3/app/controller/saldo_pegawai"
	"project3/db"
)

func main() {
	db.Init()
	http.HandleFunc("/pegawai", func(res http.ResponseWriter, req *http.Request) {
		switch req.Method {
		case "GET":
			pegawai.GetPegawai(res, req)
		case "POST":
			pegawai.PostPegawai(res, req)
		case "PUT":
			pegawai.PutPegawai(res, req)
		case "DELETE":
			pegawai.DeletePegawai(res, req)
		default:
			http.Error(res, "Metode tidak diizinkan", http.StatusMethodNotAllowed)
		}
	})
	http.HandleFunc("/saldo-pegawai", func(res http.ResponseWriter, req *http.Request) {
		switch req.Method {
		case "GET":
			saldopegawai.GetSaldoAllPegawai(res, req)
		case "POST":
			saldopegawai.PostSaldoPegawai(res, req)
		case "PUT":
			saldopegawai.PutSaldoPegawai(res, req)
		case "DELETE":
			saldopegawai.DeleteSaldoPegawai(res, req)
		default:
			http.Error(res, "Metode tidak diizinkan", http.StatusMethodNotAllowed)
		}
	})
	http.ListenAndServe(":8080", nil)
}
