package main

import (
	"financial-record/config"
	"financial-record/routes"
	"log"
	"net/http"
)

func main() {

	// panggil session
	config.InitSession()

	mux := http.NewServeMux()

	// daftarkan direktori
	mux.Handle("/user_photo/", http.StripPrefix("/user_photo/", http.FileServer(http.Dir("public/user_photo"))))

	// panggil database
	db := config.InitDatabase()

	// panggil route
	routes.Route(db, mux)

	log.Println("Service berjalan di http://localhost:8080")
	http.ListenAndServe(":8080", config.SessionManager.LoadAndSave(mux))

}

// download library, package, dependency
// 1. MySQL driver
// 2. Validator v10
// 3. Google UUID
// 4. Sessions
// 5. Bcrypt (enkripsi password)

// http.HandleFunc("/testing", func(w http.ResponseWriter, r *http.Request) {
// 	tmpl, err := template.ParseFiles("views/testing.html")
// 	if err != nil {
// 		http.Error(w, "template error", http.StatusInternalServerError)
// 		return
// 	}

// 	// kirim data dari go ke html
// 	var data = make(map[string]interface{})
// 	data["name"] = "ID-Networkers"
// 	data["training"] = "Golang"
// 	data["duration"] = 4

// 	if r.Method == http.MethodPost {

// 		// ambil data dari html
// 		r.ParseForm()
// 		username := r.FormValue("username")
// 		age := r.FormValue("age")

// 		fmt.Println(username, age)
// 	}

// 	tmpl.Execute(w, data)
// })
