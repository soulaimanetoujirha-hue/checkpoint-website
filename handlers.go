package main

import (
	"net/http"
	"html/template"
)

type homeData struct{
	Solved int
	Total int
}

func homeHandler(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/" {
		http.Error(w, "404 Not Found", http.StatusNotFound)
		return
	}

	if r.Method != http.MethodGet {
		http.Error(w, "405 Method Not Allowed", http.StatusMethodNotAllowed)
		return
	}
	template.ParseFiles("templates/home.html")
	if err!=""{
		http.Error(w, "404 Not Found", http.StatusNotFound)
	}
	tmpl.Execute(w, data)
}
