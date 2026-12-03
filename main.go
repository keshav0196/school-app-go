package main

import (
	"html/template"
	"log"
	"net/http"
	"time"
)

var tpl = template.Must(template.New("").Funcs(template.FuncMap{
	"inc": func(i int) int { return i + 1 },
}).ParseGlob("templates/*.html"))

func main() {
	connectDB()
	defer db.Close()
	go cleanupSessions()

	mux := http.NewServeMux()

	mux.HandleFunc("GET /login", loginHandler)
	mux.HandleFunc("POST /login", loginHandler)
	mux.HandleFunc("GET /logout", logoutHandler)

	mux.HandleFunc("GET /{$}", requireLogin(indexHandler))
	mux.HandleFunc("GET /create", requireLogin(createHandler))
	mux.HandleFunc("POST /create", requireLogin(createHandler))
	mux.HandleFunc("GET /edit", requireLogin(editHandler))
	mux.HandleFunc("POST /edit", requireLogin(editHandler))
	mux.HandleFunc("POST /delete", requireAdmin(deleteHandler))
	mux.HandleFunc("GET /users", requireAdmin(usersHandler))
	mux.HandleFunc("POST /users", requireAdmin(usersHandler))
	mux.HandleFunc("GET /api-demo", requireLogin(apiDemoHandler))

	mux.HandleFunc("POST /api/login", apiLoginHandler)
	mux.HandleFunc("GET /api/me", apiRequireLogin(apiMeHandler))
	mux.HandleFunc("POST /api/logout", apiRequireLogin(apiLogoutHandler))
	mux.HandleFunc("GET /api/majors", apiRequireLogin(apiListMajors))
	mux.HandleFunc("GET /api/students", apiRequireLogin(apiListStudents))
	mux.HandleFunc("POST /api/students", apiRequireLogin(apiCreateStudent))
	mux.HandleFunc("GET /api/students/{id}", apiRequireLogin(apiGetStudent))
	mux.HandleFunc("PUT /api/students/{id}", apiRequireLogin(apiUpdateStudent))
	mux.HandleFunc("DELETE /api/students/{id}", apiRequireAdmin(apiDeleteStudent))

	handler := securityHeaders(limitBody(mux))
	server := &http.Server{
		Addr:              ":8080",
		Handler:           handler,
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       10 * time.Second,
		WriteTimeout:      15 * time.Second,
		IdleTimeout:       60 * time.Second,
	}
	log.Println("School app running at http://localhost:8080")
	log.Fatal(server.ListenAndServe())
}
