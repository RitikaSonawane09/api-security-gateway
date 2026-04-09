package main

import (
	"fmt"
	"net/http"
)

func main() {
	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprintf(w, "Backend OK 🚀")
	})

	fmt.Println("Backend running on :8081")
	http.ListenAndServe(":8081", nil)
}
