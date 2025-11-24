package main

import (
	"net/http"
	"project3/app/config"
	pegawai "project3/app/controller/pegawai"
	saldopegawai "project3/app/controller/saldo_pegawai"
	"project3/db"
)

func main() {
	db.Init()
	config.Route("GET", "/pegawai", pegawai.GetPegawai)
	config.Route("POST", "/create-pegawai", pegawai.PostPegawai)
	config.Route("PUT", "/update-pegawai", pegawai.PutPegawai)
	config.Route("DELETE", "/delete-pegawai", pegawai.DeletePegawai)
	config.Route("GET", "/saldo-pegawai", saldopegawai.GetSaldoAllPegawai)
	config.Route("POST", "/create-saldo-pegawai", saldopegawai.PostSaldoPegawai)
	config.Route("PUT", "/update-saldo-pegawai", saldopegawai.PutSaldoPegawai)
	config.Route("DELETE", "/delete-saldo-pegawai", saldopegawai.DeleteSaldoPegawai)
	http.ListenAndServe(":8080", nil)
}
