package ui

import (
	"bytes"
	"encoding/json"
	"fmt"
	"html"
	"mime"
	"net/http"
	"regexp"
	"strings"

	"github.com/charmbracelet/lipgloss"
)

// Formatter handles content formatting
type Formatter struct {
	colorEnabled  bool
	indentJSON    bool
	highlightText bool
}

// NewFormatter creates a new formatter
func NewFormatter() *Formatter {
	return &Formatter{
		colorEnabled:  true,
		indentJSON:    true,
		highlightText: true,
	}
}

// FormatBody formats the body content based on content type
func (f *Formatter) FormatBody(body []byte, contentType string) string {
	if len(body) == 0 {
		return "[No content]"
	}

	switch {
	case strings.Contains(contentType, "application/json"):
		return f.formatJSON(body)
	case strings.Contains(contentType, "text/html"):
		return f.formatHTML(body)
	case strings.Contains(contentType, "text/plain"):
		return string(body)
	case strings.Contains(contentType, "application/x-www-form-urlencoded"):
		return f.formatFormData(body)
	case strings.Contains(contentType, "application/xml") || strings.Contains(contentType, "text/xml"):
		return f.formatXML(body)
	default:
		if isFormatterTextContent(body) {
			return string(body)
		}
		return fmt.Sprintf("[Binary data: %d bytes]", len(body))
	}
}

// FormatJSON formats JSON content
func (f *Formatter) formatJSON(data []byte) string {
	if len(data) == 0 {
		return ""
	}

	// Try to unmarshal and re-marshal with indentation
	var obj interface{}
	d := json.NewDecoder(bytes.NewReader(data))
	d.UseNumber()

	if err := d.Decode(&obj); err != nil {
		// If JSON parsing fails, return the raw data
		return string(data)
	}

	var buf bytes.Buffer
	encoder := json.NewEncoder(&buf)
	encoder.SetIndent("", "  ")
	encoder.SetEscapeHTML(false)

	if err := encoder.Encode(obj); err != nil {
		return string(data)
	}

	result := buf.String()

	// Apply syntax highlighting if enabled
	if f.colorEnabled && f.highlightText {
		result = f.highlightJSON(result)
	}

	return result
}

// FormatHTML formats HTML content
func (f *Formatter) formatHTML(data []byte) string {
	content := string(data)

	// Simple prettification - this is not a full HTML formatter
	// For a terminal UI, we just want to make it somewhat readable
	content = regexp.MustCompile(`>\s+<`).ReplaceAllString(content, ">\n<")
	content = regexp.MustCompile(`<([^>]+)>`).ReplaceAllString(content, "\033[36m<$1>\033[0m")

	return content
}

// FormatFormData formats form data
func (f *Formatter) formatFormData(data []byte) string {
	parts := strings.Split(string(data), "&")
	var formatted []string

	for _, part := range parts {
		kv := strings.SplitN(part, "=", 2)
		if len(kv) == 2 {
			key := kv[0]
			value := kv[1]

			// URL unescape
			value = html.UnescapeString(strings.ReplaceAll(value, "+", " "))

			if f.colorEnabled {
				key = lipgloss.NewStyle().Foreground(lipgloss.Color("#6C757D")).Render(key)
			}

			formatted = append(formatted, fmt.Sprintf("%s: %s", key, value))
		} else {
			formatted = append(formatted, part)
		}
	}

	return strings.Join(formatted, "\n")
}

// FormatXML formats XML content
func (f *Formatter) formatXML(data []byte) string {
	content := string(data)

	// Simple XML prettification for terminal display
	content = regexp.MustCompile(`>\s+<`).ReplaceAllString(content, ">\n<")
	content = regexp.MustCompile(`<([/\w]+)[^>]*>`).ReplaceAllString(content, "\033[36m$0\033[0m")

	return content
}

// FormatHeaders formats HTTP headers
func (f *Formatter) FormatHeaders(headers http.Header) string {
	var lines []string

	for key, values := range headers {
		value := strings.Join(values, ", ")
		if f.colorEnabled {
			key = lipgloss.NewStyle().Foreground(lipgloss.Color("#6C757D")).Render(key)
		}
		lines = append(lines, fmt.Sprintf("%s: %s", key, value))
	}

	// Sort headers alphabetically for consistent display
	return strings.Join(lines, "\n")
}

// FormatWebSocketMessage formats a WebSocket message
func (f *Formatter) FormatWebSocketMessage(data []byte) string {
	if len(data) == 0 {
		return "[Empty message]"
	}

	// Check if it's JSON
	if data[0] == '{' || data[0] == '[' {
		return f.formatJSON(data)
	}

	// Check if it's text
	if isFormatterTextContent(data) {
		return string(data)
	}

	// Binary data
	return fmt.Sprintf("[Binary data: %d bytes]", len(data))
}

// HighlightJSON provides basic JSON syntax highlighting for terminal
func (f *Formatter) highlightJSON(input string) string {
	// Simple regex-based highlighting
	// Numbers
	numPattern := regexp.MustCompile(`(\s|^|:)(-?\d+\.?\d*([eE][-+]?\d+)?)(\s|$|,|])`)
	input = numPattern.ReplaceAllString(input, "$1\033[33m$2\033[0m$4")

	// Strings
	strPattern := regexp.MustCompile(`"([^"\\]*(\\.[^"\\]*)*)"`)
	input = strPattern.ReplaceAllString(input, "\033[32m\"$1\"\033[0m")

	// Boolean and null
	boolPattern := regexp.MustCompile(`(\s|^|:)(true|false|null)(\s|$|,|])`)
	input = boolPattern.ReplaceAllString(input, "$1\033[35m$2\033[0m$3")

	// Property names
	propPattern := regexp.MustCompile(`"([^"\\]*(\\.[^"\\]*)*)"(\s*):`)
	input = propPattern.ReplaceAllString(input, "\033[36m\"$1\"\033[0m$3:")

	return input
}

// GetContentType extracts the content type from headers
func GetContentType(headers http.Header) string {
	contentType := headers.Get("Content-Type")
	if contentType == "" {
		return "application/octet-stream"
	}

	mediaType, _, err := mime.ParseMediaType(contentType)
	if err != nil {
		return contentType
	}

	return mediaType
}

// isFormatterTextContent checks if content is likely text
func isFormatterTextContent(data []byte) bool {
	if len(data) == 0 {
		return true
	}

	// Check for common text patterns
	if bytes.HasPrefix(data, []byte("{")) || bytes.HasPrefix(data, []byte("[")) {
		return true
	}

	// Check for common text characters
	textCount := 0
	for _, b := range data {
		if (b >= 32 && b <= 126) || b == '\n' || b == '\r' || b == '\t' {
			textCount++
		}
	}

	// If more than 95% is text, consider it text
	return float64(textCount)/float64(len(data)) > 0.95
}
