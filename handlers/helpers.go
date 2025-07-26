package handlers

import (
	"strings"
)

// formatAlertWithContext creates an alert message with optional context lines.
// This is a generic helper that can be used for any alert type.
func formatAlertWithContext(mainMessage string, contextLines ...string) string {
	if len(contextLines) == 0 {
		return mainMessage
	}

	var result strings.Builder
	result.WriteString(mainMessage)

	for _, line := range contextLines {
		if line != "" {
			result.WriteString("\n• ")
			result.WriteString(line)
		}
	}

	return result.String()
}

// formatListAlert creates an alert with a list of items (for TPMS-style alerts).
// This is useful when the alert contains multiple related items or reasons.
func formatListAlert(title string, items []string, contextLines ...string) string {
	var result strings.Builder
	result.WriteString(title)

	for _, item := range items {
		if item != "" {
			result.WriteString("\n- ")
			result.WriteString(item)
		}
	}

	for _, line := range contextLines {
		if line != "" {
			result.WriteString("\n• ")
			result.WriteString(line)
		}
	}

	return result.String()
}
