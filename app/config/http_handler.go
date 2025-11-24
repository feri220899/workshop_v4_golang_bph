package config

import "net/http"

func Route(Method string, path string, handler func(http.ResponseWriter, *http.Request)) {
	http.HandleFunc(path, func(res http.ResponseWriter, req *http.Request) {
		if Method == req.Method {
			handler(res, req)
		} else {
			http.Error(res, "Metode tidak diizinkan", http.StatusMethodNotAllowed)
		}
	})
}
