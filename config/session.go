package config

import (
	"time"

	"github.com/alexedwards/scs/v2"
)

// konfigurasi session

var SessionManager *scs.SessionManager

func InitSession() {

	SessionManager = scs.New()

	SessionManager.Lifetime = 24 * time.Hour
	SessionManager.Cookie.Name = "financial_record_jan"
	SessionManager.Cookie.Path = "/"
	SessionManager.Cookie.HttpOnly = true
	SessionManager.Cookie.Secure = true
}
