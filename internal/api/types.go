// Package api provides API types and response structures
package api

import (
	"encoding/json"
	"net/http"
)

// Response is a standard API response
type Response struct {
	Success bool        `json:"success"`
	Data    interface{} `json:"data,omitempty"`
	Error   string      `json:"error,omitempty"`
}

// WriteJSON writes a JSON response
func WriteJSON(w http.ResponseWriter, status int, data interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(data)
}

// WriteSuccess writes a success response
func WriteSuccess(w http.ResponseWriter, data interface{}) {
	WriteJSON(w, http.StatusOK, Response{
		Success: true,
		Data:    data,
	})
}

// WriteError writes an error response
func WriteError(w http.ResponseWriter, status int, message string) {
	WriteJSON(w, status, Response{
		Success: false,
		Error:   message,
	})
}

// ATResponse represents an AT command response
type ATResponse struct {
	Command  string `json:"command"`
	Response string `json:"response"`
	Error    string `json:"error,omitempty"`
}

// StatusResponse represents modem status
type StatusResponse struct {
	Connected     bool   `json:"connected"`
	SignalPercent int    `json:"signal_percent"`
	NetworkMode   string `json:"network_mode"`
	Band          string `json:"band"`
	Temperature   int    `json:"temperature"`
	Operator      string `json:"operator"`
	IMEI          string `json:"imei,omitempty"`
	ICCID         string `json:"iccid,omitempty"`
}

// SMSMessage represents an SMS message
type SMSMessage struct {
	Index  int    `json:"index"`
	From   string `json:"from"`
	Text   string `json:"text"`
	Date   string `json:"date"`
	Unread bool   `json:"unread"`
}

// CellInfo represents cell tower information
type CellInfo struct {
	NetworkType string `json:"network_type"` // NR5G-SA, LTE, etc
	EARFCN      int    `json:"earfcn"`
	PCI         int    `json:"pci"`
	RSRP        int    `json:"rsrp"`
	RSRQ        int    `json:"rsrq"`
	SINR        int    `json:"sinr"`
	Band        string `json:"band"`
	TAC         string `json:"tac,omitempty"`
	CellID      string `json:"cell_id,omitempty"`
}

// BandLockRequest represents a band lock request
type BandLockRequest struct {
	Bands []string `json:"bands"` // e.g., ["n78", "n41"]
}

// CellLockRequest represents a cell lock request
type CellLockRequest struct {
	EARFCN int `json:"earfcn"`
	PCI    int `json:"pci"`
}

// USSDRequest represents a USSD request
type USSDRequest struct {
	Code string `json:"code"`
}

// USSDResponse represents a USSD response
type USSDResponse struct {
	Code     string `json:"code"`
	Response string `json:"response"`
}
