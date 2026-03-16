// Package utils provides common utility functions
package utils

import (
	"fmt"
	"strconv"
	"strings"
	"time"
)

// ParseCSQ parses AT+CSQ response to dBm
func ParseCSQ(csq string) (rssi int, ber int) {
	// Format: +CSQ: 25,99
	parts := strings.Split(csq, ":")
	if len(parts) < 2 {
		return -1, -1
	}

	values := strings.Split(strings.TrimSpace(parts[1]), ",")
	if len(values) >= 1 {
		rssi, _ = strconv.Atoi(strings.TrimSpace(values[0]))
		// Convert to dBm: 0=-113dBm, 31=-51dBm, 99=unknown
		if rssi != 99 {
			rssi = -113 + (rssi * 2)
		}
	}
	if len(values) >= 2 {
		ber, _ = strconv.Atoi(strings.TrimSpace(values[1]))
	}
	return
}

// SignalToPercent converts signal dBm to percentage
func SignalToPercent(dbm int) int {
	if dbm <= -113 {
		return 0
	}
	if dbm >= -51 {
		return 100
	}
	return int((float64(dbm+113) / 62.0) * 100)
}

// ParseTemperature parses AT+QTEMP response
func ParseTemperature(temp string) int {
	// Format: +QTEMP: 45
	parts := strings.Split(temp, ":")
	if len(parts) < 2 {
		return -1
	}
	t, _ := strconv.Atoi(strings.TrimSpace(parts[1]))
	return t
}

// FormatDuration formats duration in human-readable form
func FormatDuration(d time.Duration) string {
	if d < time.Minute {
		return fmt.Sprintf("%ds", int(d.Seconds()))
	}
	if d < time.Hour {
		return fmt.Sprintf("%dm", int(d.Minutes()))
	}
	return fmt.Sprintf("%dh", int(d.Hours()))
}

// ContainsAny checks if string contains any of the substrings
func ContainsAny(s string, substrs []string) bool {
	for _, substr := range substrs {
		if strings.Contains(s, substr) {
			return true
		}
	}
	return false
}

// TruncateString truncates string to max length with ellipsis
func TruncateString(s string, maxLen int) string {
	if len(s) <= maxLen {
		return s
	}
	if maxLen <= 3 {
		return s[:maxLen]
	}
	return s[:maxLen-3] + "..."
}

// SanitizeATCommand sanitizes AT command for logging
func SanitizeATCommand(cmd string) string {
	// Mask sensitive data (PIN, passwords)
	if strings.Contains(strings.ToUpper(cmd), "+CPIN=") {
		return "AT+CPIN=****"
	}
	return cmd
}

// ParseQENG parses AT+QENG="servingcell" response
func ParseQENG(response string) map[string]string {
	result := make(map[string]string)
	lines := strings.Split(response, "\n")

	for _, line := range lines {
		line = strings.TrimSpace(line)
		if !strings.HasPrefix(line, "+QENG:") {
			continue
		}

		// Parse: +QENG: "servingcell","NOCONN","NR5G-SA","n78",632048,99,119,0,...
		parts := strings.Split(line[6:], ",")
		if len(parts) < 3 {
			continue
		}

		result["network_type"] = strings.Trim(parts[2], "\"")
		if len(parts) > 3 {
			result["band"] = strings.Trim(parts[3], "\"")
		}
		if len(parts) > 4 {
			result["earfcn"] = parts[4]
		}
		if len(parts) > 5 {
			result["pci"] = parts[5]
		}
		if len(parts) > 8 {
			result["rsrp"] = parts[8]
		}
		if len(parts) > 9 {
			result["rsrq"] = parts[9]
		}
	}

	return result
}

// BytesToHuman converts bytes to human-readable format
func BytesToHuman(b int64) string {
	const unit = 1024
	if b < unit {
		return fmt.Sprintf("%d B", b)
	}
	div, exp := int64(unit), 0
	for n := b / unit; n >= unit; n /= unit {
		div *= unit
		exp++
	}
	return fmt.Sprintf("%.1f %cB", float64(b)/float64(div), "KMGTPE"[exp])
}

// IsValidATCommand checks if string is a valid AT command
func IsValidATCommand(cmd string) bool {
	cmd = strings.ToUpper(strings.TrimSpace(cmd))
	return strings.HasPrefix(cmd, "AT") || cmd == "A/" || cmd == "+++"
}

// CleanPhoneNumber cleans phone number for SMS
func CleanPhoneNumber(number string) string {
	// Remove spaces, dashes, and other formatting
	return strings.Map(func(r rune) rune {
		if r >= '0' && r <= '9' {
			return r
		}
		if r == '+' {
			return r
		}
		return -1
	}, number)
}
