package saldopegawai

import (
	"fmt"
	"net/http"
)

func GetSaldoAllPegawai(res http.ResponseWriter, req *http.Request) {
	fmt.Fprintln(res, "Mengambil semua saldo pegawai")
}
