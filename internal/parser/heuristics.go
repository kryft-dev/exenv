package parser

import (
	"strings"
)

var secretKeywords = []string{
	"PASSWORD",
	"PASS",
	"SECRET",
	"KEY",
	"TOKEN",
	"AUTH",
	"PRIVATE",
	"CREDENTIAL",
	"CERT",
	"SALT",
	"SIGNATURE",
}

// IsSecretKey returns true if the key name matches common secret patterns.
func IsSecretKey(key string) bool {
	upper := strings.ToUpper(key)
	for _, kw := range secretKeywords {
		if strings.Contains(upper, kw) {
			return true
		}
	}
	return false
}

// IsBoolValue returns true if the value string represents a boolean literal.
func IsBoolValue(val string) bool {
	lower := strings.ToLower(strings.TrimSpace(val))
	return lower == "true" || lower == "false"
}

// ContainsDynamicRef returns true if the string contains a ${VAR} reference.
func ContainsDynamicRef(val string) bool {
	return strings.Contains(val, "${")
}
