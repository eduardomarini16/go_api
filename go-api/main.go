// criar servidor http

package main

import (
	"fmt"
	"net/http"
)

func main() {

	http.HandleFunc("/hello", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, "HEllo API!!!")
	})

	fmt.Println("Servidor rodando em http://localhost:3000")
	http.ListenAndServe(":3000", nil)
}
