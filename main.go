package main

import (
	"log"
	"net/http"
	"time"
)

func PageFileServer(root http.FileSystem) http.Handler {
	fs := http.FileServer(root)
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, err := root.Open(r.URL.Path)
		if err != nil {
			index, err := root.Open(("index.html"))
			if err != nil {
				http.Error(w, "Page cannot be opened", http.StatusInternalServerError)
				return
			}
			defer index.Close()
			w.Header().Set("Content-Type", "text/html; charset=utf-8")
			http.ServeContent(w, r, "index.html", time.Time{}, index)
			return
		}
		fs.ServeHTTP(w, r)
	})
}

func main() {
	http.HandleFunc("/api/data", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.Write([]byte(`{"message": "Hello"}`))
	})
	staticHandler := PageFileServer(http.Dir("./workflow-sample/dist"))
	http.Handle("/", staticHandler)

	log.Fatal(http.ListenAndServe(":8080", nil))
}
