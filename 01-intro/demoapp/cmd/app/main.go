package main

import (
	"demoapp/pkg/stringutils"
	"net/http"
)

func main() {
	http.ListenAndServe(
		":8080",
		http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			s := r.URL.Query().Get("s")
			rev := stringutils.Rev(s)
			w.Write([]byte(rev))
		}),
	)
}
