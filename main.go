package main

import (
	"fmt"
	"html/template"
	"log"
	"math"
	"net/http"
	"strings"
	"ussd858/config"
	"ussd858/controllers"
	"ussd858/models"
)

type PageData struct {
	Screen  controllers.ScreenData
	User    *models.User
	Riwayat []models.Transaksi
	Message string
	Nomor   string
}

func formatRupiah(f float64) string {
	n := int(math.Round(f))
	s := fmt.Sprintf("%d", n)
	result := ""
	for i, c := range s {
		if i > 0 && (len(s)-i)%3 == 0 {
			result += "."
		}
		result += string(c)
	}
	return result
}

var tmpl *template.Template

func init() {
	funcMap := template.FuncMap{
		"formatRupiah": formatRupiah,
	}
	tmpl = template.Must(
		template.New("index.html").Funcs(funcMap).ParseFiles("views/index.html"),
	)
}

func getSessionID(r *http.Request) string {
	cookie, err := r.Cookie("session_id")
	if err != nil {
		return ""
	}
	return cookie.Value
}

func setSessionID(w http.ResponseWriter, id string) {
	http.SetCookie(w, &http.Cookie{
		Name:  "session_id",
		Value: id,
		Path:  "/",
	})
}

func generateID(r *http.Request) string {
	return strings.ReplaceAll(r.RemoteAddr, ":", "_")
}

func indexHandler(w http.ResponseWriter, r *http.Request) {
	sessID := getSessionID(r)
	if sessID == "" {
		sessID = generateID(r)
		setSessionID(w, sessID)
	}

	sess := models.GetSession(sessID)

	if r.Method == http.MethodPost {
		r.ParseForm()
		input := strings.TrimSpace(r.FormValue("input"))
		controllers.Handle(sess, input)
		http.Redirect(w, r, "/", http.StatusSeeOther)
		return
	}

	var user *models.User
	var riwayat []models.Transaksi
	if sess.Nomor != "" {
		user, _ = models.GetOrCreateUser(sess.Nomor)
		riwayat, _ = models.GetRiwayat(sess.Nomor, 5)
	}

	screen := controllers.BuildScreen(sess)

	data := PageData{
		Screen:  screen,
		User:    user,
		Riwayat: riwayat,
		Message: sess.Message,
		Nomor:   sess.Nomor,
	}

	tmpl.Execute(w, data)
}

func resetHandler(w http.ResponseWriter, r *http.Request) {
	sessID := getSessionID(r)
	if sessID == "" {
		sessID = generateID(r)
		setSessionID(w, sessID)
	}
	models.ResetSession(sessID)
	http.Redirect(w, r, "/", http.StatusSeeOther)
}

func main() {
	config.InitDB()
	defer config.DB.Close()

	http.HandleFunc("/", indexHandler)
	http.HandleFunc("/reset", resetHandler)

	port := ":8080"
	fmt.Println("🚀 Server berjalan di http://localhost" + port)
	log.Fatal(http.ListenAndServe(port, nil))
}
