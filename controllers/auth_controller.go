package controllers

import (
	"database/sql"
	"financial-record/config"
	"financial-record/entities"
	"financial-record/helpers"
	"financial-record/models"
	"financial-record/views"
	"net/http"

	"github.com/google/uuid"
	"golang.org/x/crypto/bcrypt"
)

type AuthController struct {
	db *sql.DB
}

func NewAuthController(db *sql.DB) *AuthController {
	return &AuthController{
		db: db,
	}
}

func (controller AuthController) Register(w http.ResponseWriter, r *http.Request) {

	// file layout
	template := "views/auth/register.html"

	// kirim data dari go ke html
	var data = make(map[string]interface{})

	// ketika button register diklik
	if r.Method == http.MethodPost {

		r.ParseForm()
		register := entities.Register{
			Id:              uuid.New().String(),
			Name:            r.FormValue("name"),
			Email:           r.FormValue("email"),
			Password:        r.FormValue("password"),
			ConfirmPassword: r.FormValue("confirm_password"),
		}

		// tampilkan error dari validator
		if err := helpers.NewValidation(controller.db).ValidateStruct(register); err != nil {
			data["validation"] = err
			data["register"] = register
			views.RenderTemplate(w, template, data)
			return
		}

		// hash password
		hashPassword, _ := bcrypt.GenerateFromPassword([]byte(register.Password), bcrypt.DefaultCost)
		register.Password = string(hashPassword)

		// insert ke database
		if err := models.NewAuthModel(controller.db).Register(register); err != nil {
			data["error"] = "Registrasi gagal " + err.Error()
			views.RenderTemplate(w, template, data)
			return
		} else {
			http.Redirect(w, r, "/login", http.StatusSeeOther)
			return
		}

	}

	views.RenderTemplate(w, template, nil)
}

func (controller AuthController) Login(w http.ResponseWriter, r *http.Request) {

	template := "views/auth/login.html"

	// kirim data dari go ke html
	var data = make(map[string]interface{})

	if r.Method == http.MethodPost {

		// ambil inputan dari HTML
		r.ParseForm()
		login := entities.Auth{
			Email:    r.FormValue("email"),
			Password: r.FormValue("password"),
		}

		// tampilkan error dari validator
		if err := helpers.NewValidation(controller.db).ValidateStruct(login); err != nil {
			data["validation"] = err
			data["login"] = login
			views.RenderTemplate(w, template, data)
			return
		}

		// cari user berdasarkan email
		user, err := models.NewAuthModel(controller.db).Login(login.Email)
		if err != nil {
			data["error"] = "Akun tidak ditemukan " + err.Error()
			views.RenderTemplate(w, template, data)
			return
		}

		// cocokkan password
		if err := bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(login.Password)); err != nil {
			data["error"] = "Password tidak sesuai"
			views.RenderTemplate(w, template, data)
			return
		}

		// simpan data ke session
		// login, user_id
		config.SessionManager.Put(r.Context(), "LOGGED_IN", true)
		config.SessionManager.Put(r.Context(), "USER_ID", user.Id)

		// flash message
		config.SessionManager.Put(r.Context(), "success", "Selamat datang "+user.Name)

		http.Redirect(w, r, "/home", http.StatusSeeOther)
		return

	}

	views.RenderTemplate(w, template, nil)
}

func (controller AuthController) Logout(w http.ResponseWriter, r *http.Request) {

	// hapus semua session
	err := config.SessionManager.Destroy(r.Context())
	if err != nil {
		http.Error(w, "Gagal logout", http.StatusInternalServerError)
		return
	}

	http.Redirect(w, r, "/login", http.StatusSeeOther)
}
