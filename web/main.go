package main

import (
	"html/template"
	"log"
	"net/http"
)

type Student struct {
	NIM  string
	Name string
}

// Parse all HTML templates once, when the program starts.
var tpl = template.Must(template.ParseGlob("templates/*.html"))

func main() {
	mux := http.NewServeMux() // the router: URL -> function

	mux.HandleFunc("GET /{$}", func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte("Hello from Go!"))
	})

	mux.HandleFunc("/students", func(w http.ResponseWriter, r *http.Request) {
		list := []Student{{"2301001", "Andi"}, {"2301002", "Siti <b>"}}
		tpl.ExecuteTemplate(w, "students.html", list)
	})

	log.Println("Server running at http://localhost:8080")
	log.Fatal(http.ListenAndServe(":8080", mux))
}
