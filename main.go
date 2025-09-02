package main

import (
	"fmt"
	"net/http"
)

func main() {
	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprintln(w, "Olá, mundo! Rodando em Go online 🚀")
	})

	http.ListenAndServe(":1234", nil)
}
