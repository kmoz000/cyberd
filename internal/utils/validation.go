// Package utils provides validation utilities
package utils

import (
	"regexp"
	"strings"
)

// ValidatePhoneNumber validates phone number format
func ValidatePhoneNumber(number string) bool {
	// Remove spaces and dashes
	clean := strings.Map(func(r rune) rune {
		if r >= '0' && r <= '9' || r == '+' {
			return r
		}
		return -1
	}, number)

	// Must be at least 7 digits and max 15
	if len(clean) < 7 || len(clean) > 15 {
		return false
	}

	// If starts with +, must have country code
	if strings.HasPrefix(clean, "+") && len(clean) < 10 {
		return false
	}

	return true
}

// ValidateUSSDCode validates USSD code format
func ValidateUSSDCode(code string) bool {
	// Must start with * and end with #
	if !strings.HasPrefix(code, "*") || !strings.HasSuffix(code, "#") {
		return false
	}

	// Only allow digits, * and #
	for _, r := range code {
		if r < '0' || r > '9' && r != '*' && r != '#' {
			return false
		}
	}

	return len(code) >= 3 && len(code) <= 20
}

// ValidateEARFCN validates EARFCN value
func ValidateEARFCN(earfcn int) bool {
	// EARFCN ranges for LTE: 0-262143
	// For NR: can be up to 3279165
	return earfcn >= 0 && earfcn <= 3279165
}

// ValidatePCI validates PCI value
func ValidatePCI(pci int) bool {
	// PCI range: 0-503 for LTE, 0-1007 for NR
	return pci >= 0 && pci <= 1007
}

// ValidateATCommand validates AT command safety
func ValidateATCommand(cmd string) (bool, string) {
	cmd = strings.ToUpper(strings.TrimSpace(cmd))

	// Check for dangerous commands
	dangerous := []string{
		"AT+CFUN=0",   // Airplane mode
		"AT+CFUN=1,1", // Reset
		"AT&F",        // Factory reset
		"AT+FORMAT",   // Format storage
	}

	for _, d := range dangerous {
		if strings.HasPrefix(cmd, d) {
			return false, "Potentially dangerous command: " + d
		}
	}

	// Check format
	if !strings.HasPrefix(cmd, "AT") && cmd != "A/" && cmd != "+++" {
		return false, "Invalid AT command format"
	}

	return true, ""
}

// ValidateSMS validates SMS message
func ValidateSMS(number, text string) (bool, string) {
	if !ValidatePhoneNumber(number) {
		return false, "Invalid phone number"
	}

	if len(text) == 0 {
		return false, "Message is empty"
	}

	if len(text) > 160 {
		return false, "Message too long (max 160 chars for single SMS)"
	}

	return true, ""
}

// SanitizeInput sanitizes user input
func SanitizeInput(input string) string {
	// Remove control characters except newline and tab
	return strings.Map(func(r rune) rune {
		if r < 32 && r != '\n' && r != '\t' && r != '\r' {
			return -1
		}
		if r == 127 {
			return -1
		}
		return r
	}, input)
}

// IsValidIP validates IP address
func IsValidIP(ip string) bool {
	pattern := `^(?:(?:25[0-5]|2[0-4][0-9]|[01]?[0-9][0-9]?)\.){3}(?:25[0-5]|2[0-4][0-9]|[01]?[0-9][0-9]?)$`
	matched, _ := regexp.MatchString(pattern, ip)
	return matched
}

// IsValidPort validates port number
func IsValidPort(port int) bool {
	return port >= 1 && port <= 65535
}
