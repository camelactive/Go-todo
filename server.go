package main

import (
	"fmt"
	"html/template"
	"log"
	"net/http"
	"strconv"
)

const addrPort = ":8082"

var templates *template.Template

func StartMyServer() {

	var err error
	templates, err = template.ParseGlob("templates/*.html")

	if err != nil {
		log.Fatal(err)
	}
	mux := http.NewServeMux()
	fs := http.FileServer(http.Dir("static"))
	mux.Handle("/static/", http.StripPrefix("/static/", fs))
	mux.HandleFunc("/start", startHandleFunc)
	mux.HandleFunc("/add", addHandleFunc)
	mux.HandleFunc("/toggle", toggleHandleFunc)
	mux.HandleFunc("/delete", deleteHandleFunc)
	fmt.Printf("http://localhost%v/start\n", addrPort)
	if err := http.ListenAndServe(addrPort, mux); err != nil {
		log.Fatal(err)
	}
}

func startHandleFunc(w http.ResponseWriter, r *http.Request) {
	err := templates.ExecuteTemplate(w, "index.html", &allPageData)
	if err != nil {
		http.Error(w, "Ошибка", http.StatusInternalServerError)
		return
	}

}
func toggleHandleFunc(w http.ResponseWriter, r *http.Request) {

	taskId, err := strconv.Atoi(r.URL.Query().Get("id"))
	if err != nil {
		http.Error(w, "Ошибка Id", http.StatusBadRequest)
		return
	}
	allPageData.TaskList.ToggleStatus(taskId)

	http.Redirect(w, r, "/start", http.StatusSeeOther)
}
func addHandleFunc(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Недопустимый метод", http.StatusMethodNotAllowed)
		return
	}
	err := r.ParseForm()
	if err != nil {
		http.Error(w, "Что то с формой", http.StatusMethodNotAllowed)
		return
	}

	if r.FormValue("task") != "" {
		allPageData.TaskList.AddTask(r.FormValue("task"))
	}

	http.Redirect(w, r, "/start", http.StatusSeeOther)

}
func deleteHandleFunc(w http.ResponseWriter, r *http.Request) {
	taskId, err := strconv.Atoi(r.URL.Query().Get("id"))
	if err != nil {
		http.Error(w, "Ошибка Id", http.StatusBadRequest)
		return
	}
	allPageData.TaskList.DeleteById(taskId)
	http.Redirect(w, r, "/start", http.StatusSeeOther)
}
