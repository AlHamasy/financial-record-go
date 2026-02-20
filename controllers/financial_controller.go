package controllers

import (
	"database/sql"
	"financial-record/config"
	"financial-record/entities"
	"financial-record/helpers"
	"financial-record/models"
	"financial-record/views"
	"fmt"
	"html/template"
	"net/http"
	"path/filepath"
	"strconv"
	"strings"
	"time"
)

type FinancialController struct {
	db *sql.DB
}

func NewFinancialController(db *sql.DB) *FinancialController {
	return &FinancialController{
		db: db,
	}
}

// format rupiah
func formatIDR(n int64) string {
	str := fmt.Sprintf("%d", n)
	var result []string
	for len(str) > 3 {
		result = append([]string{str[len(str)-3:]}, result...)
		str = str[:len(str)-3]
	}
	if len(str) > 0 {
		result = append([]string{str}, result...)
	}
	return strings.Join(result, ".") + ",00"
}

func (controller FinancialController) Home(w http.ResponseWriter, r *http.Request) {

	layout := "views/financial/home.html"

	var data = make(map[string]interface{})

	// menampilkan flash message dari login
	flash := config.SessionManager.PopString(r.Context(), "success")
	if flash != "" {
		data["success"] = flash
	}

	// tampilkan dropdown bulan
	currentDate := time.Now()
	var months []string
	for i := 0; i < 6; i++ {
		previousMonth := currentDate.AddDate(0, -i, 0)
		months = append(months, previousMonth.Format("January 2006"))
	}
	data["months"] = months // tampilkan di HTML

	// pilih bulan
	selectedMonth := r.URL.Query().Get("selected_month")
	if selectedMonth == "" {
		selectedMonth = currentDate.Format("January 2006")
	}
	data["selectedMonth"] = selectedMonth

	// pilih tipe (pemasukan/pengeluaran)
	pemasukanOnly := r.URL.Query().Get("pemasukanOnly") == "true"
	data["pemasukanOnly"] = pemasukanOnly
	pengeluaranOnly := r.URL.Query().Get("pengeluaranOnly") == "true"
	data["pengeluaranOnly"] = pengeluaranOnly

	// ambil userid dari session
	sessionUserId := config.SessionManager.GetString(r.Context(), "USER_ID")

	// tampilkan total pemasukan, total pengeluaran
	pemasukan, pengeluaran, err := models.NewFinancialModel(controller.db).GetFinancialTotalNominal(sessionUserId, selectedMonth, pemasukanOnly, pengeluaranOnly)
	if err != nil {
		data["error"] = "Gagal menampilkan total pemasukan & pengeluaran " + err.Error()
	} else {
		data["total_pemasukan"] = pemasukan
		data["total_pengeluaran"] = pengeluaran
	}

	// tampilkan data list
	listFinancial, err := models.NewFinancialModel(controller.db).FindAllFinancial(sessionUserId, selectedMonth, pemasukanOnly, pengeluaranOnly)
	if err != nil {
		data["error"] = "Gagal menampilkan list keuangan " + err.Error()
	} else {
		data["financials"] = listFinancial
	}

	funcMap := template.FuncMap{
		"formatIDR": formatIDR,
		"indexNo":   func(a, b int) int { return a + b },
	}

	tmpl, _ := template.New(filepath.Base(layout)).Funcs(funcMap).ParseFiles(layout)
	tmpl.Execute(w, data)
}

func (controller FinancialController) AddFinancialRecord(w http.ResponseWriter, r *http.Request) {

	layout := "views/financial/create.html"

	var data = make(map[string]interface{})

	if r.Method == http.MethodPost {

		r.ParseForm()

		// ambil tanggal
		dateStr := r.FormValue("date")
		date, _ := time.Parse("2006-01-02", dateStr)

		// ambil nominal
		nominalStr := r.FormValue("nominal")
		nominal, _ := strconv.ParseInt(nominalStr, 10, 64)

		// ambil attachment
		var attachment *string
		if attachmentValue := r.FormValue("attachment"); attachmentValue != "" {
			attachment = &attachmentValue
		}

		// ambil deskripsi
		var description *string
		if descriptionValue := r.FormValue("description"); descriptionValue != "" {
			description = &descriptionValue
		}

		// ambil userid dari session
		sessionUserId := config.SessionManager.GetString(r.Context(), "USER_ID")

		// masukkan ke struct
		financial := entities.AddFinancial{
			UserId:      sessionUserId,
			Date:        date,
			Type:        r.FormValue("type"),
			Category:    r.FormValue("category"),
			Nominal:     nominal,
			Attachment:  attachment,
			Description: description,
		}

		// tampilkan error
		if err := helpers.NewValidation(controller.db).ValidateStruct(financial); err != nil {
			data["validation"] = err
			data["financial"] = financial
			views.RenderTemplate(w, layout, data)
			return
		}

		// tambahkan data ke database
		if err := models.NewFinancialModel(controller.db).AddFinancialRecord(financial); err != nil {
			data["error"] = err
			views.RenderTemplate(w, layout, data)
			return
		} else {

			//flash message
			config.SessionManager.Put(r.Context(), "success", "Berhasil menambahkan data keuangan")

			http.Redirect(w, r, "/home", http.StatusSeeOther)
			return
		}

	}

	views.RenderTemplate(w, layout, nil)
}

func (controller FinancialController) EditFinancialRecord(w http.ResponseWriter, r *http.Request) {

	layout := "views/financial/edit.html"

	var data = make(map[string]interface{})

	// ambil & check id dari URL
	idStr := r.URL.Query().Get("id")
	id, err := strconv.ParseInt(idStr, 10, 16)
	if idStr == "" || err != nil {
		data["error"] = "ID tidak valid " + err.Error()
		views.RenderTemplate(w, layout, data)
		return
	}

	// tampilkan data berdasarkan id
	findFinancial, err := models.NewFinancialModel(controller.db).FindFinancialById(int16(id))
	if err != nil {
		data["error"] = "Data keuangan tidak ditemukan " + err.Error()
	} else {
		data["financial"] = findFinancial
	}

	if r.Method == http.MethodPost {

		r.ParseForm()

		// ambil tanggal
		dateStr := r.FormValue("date")
		date, _ := time.Parse("2006-01-02", dateStr)

		// ambil nominal
		nominalStr := r.FormValue("nominal")
		nominal, _ := strconv.ParseInt(nominalStr, 10, 64)

		// ambil attachment
		var attachment *string
		if attachmentValue := r.FormValue("attachment"); attachmentValue != "" {
			attachment = &attachmentValue
		}

		// ambil deskripsi
		var description *string
		if descriptionValue := r.FormValue("description"); descriptionValue != "" {
			description = &descriptionValue
		}

		// ambil userid dari session
		sessionUserId := config.SessionManager.GetString(r.Context(), "USER_ID")

		// masukkan ke struct
		financial := entities.AddFinancial{
			Id:          int16(id),
			UserId:      sessionUserId,
			Date:        date,
			Type:        r.FormValue("type"),
			Category:    r.FormValue("category"),
			Nominal:     nominal,
			Attachment:  attachment,
			Description: description,
		}

		// tampilkan error
		if err := helpers.NewValidation(controller.db).ValidateStruct(financial); err != nil {
			data["validation"] = err
			data["financial"] = financial
			views.RenderTemplate(w, layout, data)
			return
		}

		// ubah data
		if err := models.NewFinancialModel(controller.db).EditFinancialRecord(financial); err != nil {
			data["error"] = "Gagal mengubah data keuangan " + err.Error()
			views.RenderTemplate(w, layout, data)
			return
		} else {
			//flash message
			config.SessionManager.Put(r.Context(), "success", "Berhasil mengubah data keuangan")

			http.Redirect(w, r, "/home", http.StatusSeeOther)
			return
		}

	}

	views.RenderTemplate(w, layout, data)
}

func (controller FinancialController) DeleteFinancialRecord(w http.ResponseWriter, r *http.Request) {

	// ambil & check id dari URL
	idStr := r.URL.Query().Get("id")
	id, err := strconv.ParseInt(idStr, 10, 16)
	if idStr == "" || err != nil {
		config.SessionManager.Put(r.Context(), "error", "Gagal mengambil data keuangan "+err.Error())
		http.Redirect(w, r, "/home", http.StatusSeeOther)
		return
	}

	// hapus data
	if err := models.NewFinancialModel(controller.db).DeleteFinancialRecord(int16(id)); err != nil {
		config.SessionManager.Put(r.Context(), "error", "Gagal menghapus data keuangan "+err.Error())
	} else {
		config.SessionManager.Put(r.Context(), "success", "Berhasil menghapus data keuangan ")
	}

	http.Redirect(w, r, "/home", http.StatusSeeOther)
}

func (controller FinancialController) DownloadFinancialRecord(w http.ResponseWriter, r *http.Request) {

	layout := "views/financial/download.html"

	var data = make(map[string]interface{})

	// pilih bulan
	selectedMonth := r.URL.Query().Get("selected_month")
	data["selectedMonth"] = selectedMonth

	// pilih tipe (pemasukan/pengeluaran)
	pemasukanOnly := r.URL.Query().Get("pemasukanOnly") == "true"
	data["pemasukanOnly"] = pemasukanOnly
	pengeluaranOnly := r.URL.Query().Get("pengeluaranOnly") == "true"
	data["pengeluaranOnly"] = pengeluaranOnly

	// ambil userid dari session
	sessionUserId := config.SessionManager.GetString(r.Context(), "USER_ID")

	// tampilkan total pemasukan, total pengeluaran
	pemasukan, pengeluaran, err := models.NewFinancialModel(controller.db).GetFinancialTotalNominal(sessionUserId, selectedMonth, pemasukanOnly, pengeluaranOnly)
	if err != nil {
		data["error"] = "Gagal menampilkan total pemasukan & pengeluaran " + err.Error()
	} else {
		data["total_pemasukan"] = pemasukan
		data["total_pengeluaran"] = pengeluaran
	}

	// tampilkan data list
	listFinancial, err := models.NewFinancialModel(controller.db).FindAllFinancial(sessionUserId, selectedMonth, pemasukanOnly, pengeluaranOnly)
	if err != nil {
		data["error"] = "Gagal menampilkan list keuangan " + err.Error()
	} else {
		data["financials"] = listFinancial
	}

	funcMap := template.FuncMap{
		"formatIDR": formatIDR,
		"indexNo":   func(a, b int) int { return a + b },
	}

	tmpl, _ := template.New(filepath.Base(layout)).Funcs(funcMap).ParseFiles(layout)
	tmpl.Execute(w, data)

}
