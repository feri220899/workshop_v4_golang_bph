package main

import (
	"fmt"
	"net/http"
	pegawai "project3/controller/pegawai"
)

func main() {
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
			fmt.Fprintln(res, "Mengambil saldo pegawai")
		case "POST":
			fmt.Fprintln(res, "Menambah saldo pegawai")
		case "PUT":
			fmt.Fprintln(res, "Memperbarui saldo pegawai")
		case "DELETE":
			fmt.Fprintln(res, "Menghapus saldo pegawai")
		default:
			http.Error(res, "Metode tidak diizinkan", http.StatusMethodNotAllowed)
		}
	})
	http.ListenAndServe(":8080", nil)
}
