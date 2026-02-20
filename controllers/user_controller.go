package controllers

import (
	"database/sql"
	"financial-record/config"
	"financial-record/entities"
	"financial-record/helpers"
	"financial-record/models"
	"financial-record/views"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"

	"golang.org/x/crypto/bcrypt"
)

type UserController struct {
	db *sql.DB
}

func NewUserController(db *sql.DB) *UserController {
	return &UserController{
		db: db,
	}
}

func (controller UserController) Profile(w http.ResponseWriter, r *http.Request) {

	layout := "views/user/profile.html"

	data := make(map[string]interface{})

	// menampilkan flash message ketika success update profile
	flash := config.SessionManager.PopString(r.Context(), "success")
	if flash != "" {
		data["success"] = flash
	}

	// ambil userid dari session
	sessionUserId := config.SessionManager.GetString(r.Context(), "USER_ID")

	// tampilkan data user
	userData, err := models.NewUserModel(controller.db).FindUserById(sessionUserId)
	if err != nil {
		data["error"] = "User tidak ditemukan " + err.Error()
	} else {
		data["user"] = userData
	}

	if r.Method == http.MethodPost {

		// batasi ukuran foto sebesar 5MB
		r.ParseMultipartForm(5 * 1024 * 1024)

		// ambil data yang mau diubah
		password := r.FormValue("password")
		user := entities.User{
			Id:       sessionUserId,
			Password: password,
			Name:     r.FormValue("name"),
			Photo:    userData.Photo,
		}

		// tampilkan error validasi
		if err := helpers.NewValidation(controller.db).ValidateStruct(user); err != nil {
			data["validation"] = err
			data["user"] = userData
			views.RenderTemplate(w, layout, data)
			return
		}

		// hash password baru
		if password != "" {
			hashPassword, _ := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
			user.Password = string(hashPassword) // masukkan kembali ke struct
		}

		if file, handler, err := r.FormFile("photo"); err == nil {

			defer file.Close() // jeda proses sampai dipilih filenya

			// validasi ukuran
			if handler.Size > 5*1024*1024 {
				data["error"] = "Ukuran file terlalu besar, maksimal 5MB"
				data["user"] = userData
				views.RenderTemplate(w, layout, data)
				return
			}

			// validasi extensi file
			ext := strings.ToLower(filepath.Ext(handler.Filename))
			if ext != ".jpg" && ext != ".jpeg" && ext != ".png" && ext != ".webp" {
				data["error"] = "Tipe file tidak didukung"
				data["user"] = userData
				views.RenderTemplate(w, layout, data)
				return
			}

			// nama dan path file baru
			filename := fmt.Sprintf("profile_%s%s", time.Now().Format("2006-01-02_15-04-05"), ext)
			path := filepath.Join("public/user_photo", filename)

			// hapus foto lama jika ada
			if userData.Photo != nil && *userData.Photo != "" {
				oldPath := filepath.Join("public/user_photo", *userData.Photo)
				os.Remove(oldPath)
			}

			// buat file foto baru
			out, err := os.Create(path)
			if err != nil {
				data["error"] = "Gagal membuat file baru " + err.Error()
				data["user"] = userData
				views.RenderTemplate(w, layout, data)
				return
			}

			defer out.Close() // jeda proses sampai file baru terbuat

			// simpan file baru
			_, errCopy := io.Copy(out, file)
			if errCopy != nil {
				data["error"] = "Gagal menyimpan file baru " + errCopy.Error()
				data["user"] = userData
				views.RenderTemplate(w, layout, data)
				return
			}

			// set ke struct
			user.Photo = &filename
		}

		// update profile
		if err := models.NewUserModel(controller.db).UpdateProfile(user); err != nil {
			data["error"] = "Gagal mengubah data profile " + err.Error()
		} else {
			config.SessionManager.Put(r.Context(), "success", "Berhasil mengubah data profile")
			http.Redirect(w, r, "/profile", http.StatusSeeOther)
			return
		}
	}

	views.RenderTemplate(w, layout, data)
}
