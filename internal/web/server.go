// Package web provides the CyberAntennas web panel
// Uses stdlib net/http for minimal size
package web

import (
	"context"
	"cyberd/internal/atqueue"
	_ "embed"
	"encoding/json"
	"fmt"
	"html/template"
	"net/http"
	"strings"
	"time"
)

// Embedded templates and static files
var (
	//go:embed templates/base.html
	tmplBase string
	//go:embed templates/index.html
	tmplIndex string
	//go:embed templates/sms.html
	tmplSMS string
	//go:embed templates/ussd.html
	tmplUSSD string
	//go:embed templates/at.html
	tmplAT string
	//go:embed templates/lock.html
	tmplLock string
	//go:embed templates/celllock.html
	tmplCellLock string
	//go:embed templates/settings.html
	tmplSettings string
	//go:embed static/style.css
	staticCSS string
)

// initStaticFS initializes static file embedding
func init() {
	// Static files are embedded via go:embed above
}

var tmpl *template.Template

// Server is the web server
type Server struct {
	addr string
	srv  *http.Server
}

// NewServer creates web server
func NewServer(addr string) *Server {
	return &Server{addr: addr}
}

// Start starts the web server
func (s *Server) Start() error {
	// Load templates from embedded strings
	var err error
	tmpl = template.New("base")
	
	// Parse base template first
	tmpl, err = tmpl.Parse(tmplBase)
	if err != nil {
		return fmt.Errorf("parse base: %w", err)
	}
	
	// Parse other templates
	templates := map[string]string{
		"index.html":    tmplIndex,
		"sms.html":      tmplSMS,
		"ussd.html":     tmplUSSD,
		"at.html":       tmplAT,
		"lock.html":     tmplLock,
		"celllock.html": tmplCellLock,
		"settings.html": tmplSettings,
	}
	
	for name, content := range templates {
		_, err := tmpl.New(name).Parse(content)
		if err != nil {
			return fmt.Errorf("parse %s: %w", name, err)
		}
	}

	// Setup routes
	mux := http.NewServeMux()
	
	// Static files
	mux.HandleFunc("/static/style.css", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/css")
		w.Write([]byte(staticCSS))
	})
	
	// Pages
	mux.HandleFunc("/", handleIndex)
	mux.HandleFunc("/home", handleIndex)
	mux.HandleFunc("/sms", handleSMS)
	mux.HandleFunc("/ussd", handleUSSD)
	mux.HandleFunc("/at", handleAT)
	mux.HandleFunc("/lock", handleLock)
	mux.HandleFunc("/celllock", handleCellLock)
	mux.HandleFunc("/settings", handleSettings)
	
	// API
	mux.HandleFunc("/api/status", apiStatus)
	mux.HandleFunc("/api/signal", apiSignal)
	mux.HandleFunc("/api/at", apiAT)
	mux.HandleFunc("/api/sms/list", apiSMSList)
	mux.HandleFunc("/api/sms/send", apiSMSSend)
	mux.HandleFunc("/api/sms/delete", apiSMSDelete)
	mux.HandleFunc("/api/ussd/send", apiUSSDSend)
	mux.HandleFunc("/api/cell/info", apiCellInfo)
	mux.HandleFunc("/api/cell/lock", apiCellLock)
	mux.HandleFunc("/api/cell/unlock", apiCellUnlock)

	s.srv = &http.Server{
		Addr:    s.addr,
		Handler: mux,
	}

	return s.srv.ListenAndServe()
}

// Stop stops the server
func (s *Server) Stop() error {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	return s.srv.Shutdown(ctx)
}

// Handlers

func handleIndex(w http.ResponseWriter, r *http.Request) {
	data := getDashboardData()
	tmpl.ExecuteTemplate(w, "index.html", data)
}

func handleSMS(w http.ResponseWriter, r *http.Request) {
	data := map[string]interface{}{
		"Title": "SMS",
	}
	tmpl.ExecuteTemplate(w, "sms.html", data)
}

func handleUSSD(w http.ResponseWriter, r *http.Request) {
	data := map[string]interface{}{
		"Title": "USSD",
	}
	tmpl.ExecuteTemplate(w, "ussd.html", data)
}

func handleAT(w http.ResponseWriter, r *http.Request) {
	data := map[string]interface{}{
		"Title": "AT Terminal",
	}
	tmpl.ExecuteTemplate(w, "at.html", data)
}

func handleLock(w http.ResponseWriter, r *http.Request) {
	data := map[string]interface{}{
		"Title": "Band Lock",
	}
	tmpl.ExecuteTemplate(w, "lock.html", data)
}

func handleCellLock(w http.ResponseWriter, r *http.Request) {
	data := map[string]interface{}{
		"Title": "Cell Lock",
	}
	tmpl.ExecuteTemplate(w, "celllock.html", data)
}

func handleSettings(w http.ResponseWriter, r *http.Request) {
	data := map[string]interface{}{
		"Title": "Settings",
	}
	tmpl.ExecuteTemplate(w, "settings.html", data)
}

// API handlers

func apiStatus(w http.ResponseWriter, r *http.Request) {
	data := getDashboardData()
	json.NewEncoder(w).Encode(data)
}

func apiSignal(w http.ResponseWriter, r *http.Request) {
	resp, err := atqueue.SendCommand("AT+CSQ;+QTEMP;+QENG=\"servingcell\"")
	if err != nil {
		http.Error(w, err.Error(), 500)
		return
	}
	json.NewEncoder(w).Encode(map[string]string{
		"raw": resp,
	})
}

func apiAT(w http.ResponseWriter, r *http.Request) {
	if r.Method != "POST" {
		http.Error(w, "POST required", 405)
		return
	}

	r.ParseForm()
	cmd := r.FormValue("command")
	if cmd == "" {
		http.Error(w, "command required", 400)
		return
	}

	resp, err := atqueue.SendCommand(cmd)
	if err != nil {
		http.Error(w, err.Error(), 500)
		return
	}

	json.NewEncoder(w).Encode(map[string]string{
		"command":  cmd,
		"response": resp,
	})
}

func apiSMSList(w http.ResponseWriter, r *http.Request) {
	// List SMS via AT
	resp, err := atqueue.SendCommand("AT+CMGL=\"ALL\"")
	if err != nil {
		http.Error(w, err.Error(), 500)
		return
	}
	json.NewEncoder(w).Encode(map[string]string{
		"messages": resp,
	})
}

func apiSMSSend(w http.ResponseWriter, r *http.Request) {
	if r.Method != "POST" {
		http.Error(w, "POST required", 405)
		return
	}

	r.ParseForm()
	to := r.FormValue("to")
	text := r.FormValue("text")

	if to == "" || text == "" {
		http.Error(w, "to and text required", 400)
		return
	}

	// Send SMS via AT commands
	resp, err := sendSMS(to, text)
	if err != nil {
		http.Error(w, err.Error(), 500)
		return
	}

	json.NewEncoder(w).Encode(map[string]string{
		"status": "sent",
		"to":     to,
		"resp":   resp,
	})
}

func apiSMSDelete(w http.ResponseWriter, r *http.Request) {
	if r.Method != "POST" {
		http.Error(w, "POST required", 405)
		return
	}

	r.ParseForm()
	index := r.FormValue("index")

	_, err := atqueue.SendCommand(fmt.Sprintf("AT+CMGD=%s", index))
	if err != nil {
		http.Error(w, err.Error(), 500)
		return
	}

	json.NewEncoder(w).Encode(map[string]string{
		"status": "deleted",
	})
}

func apiUSSDSend(w http.ResponseWriter, r *http.Request) {
	if r.Method != "POST" {
		http.Error(w, "POST required", 405)
		return
	}

	r.ParseForm()
	code := r.FormValue("code")

	// Send USSD
	resp, err := atqueue.SendCommand(fmt.Sprintf("AT+CUSD=1,\"%s\",15", code))
	if err != nil {
		http.Error(w, err.Error(), 500)
		return
	}

	json.NewEncoder(w).Encode(map[string]string{
		"code": code,
		"resp": resp,
	})
}

func apiCellInfo(w http.ResponseWriter, r *http.Request) {
	resp, err := atqueue.SendCommand("AT+QENG=\"servingcell\"")
	if err != nil {
		http.Error(w, err.Error(), 500)
		return
	}

	json.NewEncoder(w).Encode(map[string]string{
		"cell": resp,
	})
}

func apiCellLock(w http.ResponseWriter, r *http.Request) {
	if r.Method != "POST" {
		http.Error(w, "POST required", 405)
		return
	}

	r.ParseForm()
	earfcn := r.FormValue("earfcn")
	pci := r.FormValue("pci")

	resp, err := atqueue.SendCommand(fmt.Sprintf("AT+QNWLOCK=\"common/lte\",1,%s,%s", earfcn, pci))
	if err != nil {
		http.Error(w, err.Error(), 500)
		return
	}

	json.NewEncoder(w).Encode(map[string]string{
		"status": "locked",
		"resp":   resp,
	})
}

func apiCellUnlock(w http.ResponseWriter, r *http.Request) {
	resp, err := atqueue.SendCommand("AT+QNWLOCK=\"common/lte\",0")
	if err != nil {
		http.Error(w, err.Error(), 500)
		return
	}

	json.NewEncoder(w).Encode(map[string]string{
		"status": "unlocked",
		"resp":   resp,
	})
}

// Helpers

func getDashboardData() map[string]interface{} {
	data := map[string]interface{}{
		"Title":     "Dashboard",
		"Version":   "cyberd-1.0.0",
		"Timestamp": time.Now().Format("2006-01-02 15:04:05"),
	}

	// Try to get signal
	resp, err := atqueue.SendCommand("AT+CSQ;+QTEMP")
	if err == nil {
		data["SignalRaw"] = resp
		// Parse CSQ
		if strings.Contains(resp, "+CSQ:") {
			parts := strings.Split(resp, "+CSQ:")
			if len(parts) > 1 {
				csqPart := strings.TrimSpace(parts[1])
				csqPart = strings.Split(csqPart, "\n")[0]
				data["Signal"] = csqPart
			}
		}
	}

	// Get cell info
	cell, err := atqueue.SendCommand("AT+QENG=\"servingcell\"")
	if err == nil {
		data["CellInfo"] = cell
	}

	return data
}

func sendSMS(to, text string) (string, error) {
	// Set text mode
	atqueue.SendCommand("AT+CMGF=1")
	time.Sleep(100 * time.Millisecond)

	// Set recipient
	resp, err := atqueue.SendCommand(fmt.Sprintf("AT+CMGS=\"%s\"", to))
	if err != nil {
		return "", err
	}

	if !strings.Contains(resp, ">") {
		return "", fmt.Errorf("no prompt")
	}

	// Send text + Ctrl+Z
	resp, err = atqueue.SendCommand(text + "\x1a")
	return resp, err
}
