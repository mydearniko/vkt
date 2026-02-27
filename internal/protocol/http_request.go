package protocol

import (
	"strings"

	"github.com/VKCOM/vk-tunnel-client-go/internal/core"
)

const (
	headerBodySeparatorCRLF = "\r\n\r\n"
	headerBodySeparatorLF   = "\n\n"
)

func ParseHTTPRequest(rawText string) core.ParsedRequest {
	headerText, bodyText := splitHeaderAndBody(rawText)
	headerLines := SplitLines(headerText)

	method := ""
	uri := ""
	if len(headerLines) > 0 {
		method, uri = parseStartLine(headerLines[0])
	}

	headers := core.HeaderMap{}
	if len(headerLines) > 1 {
		for _, line := range headerLines[1:] {
			colon := strings.IndexByte(line, ':')
			if colon == -1 {
				continue
			}

			name := strings.TrimSpace(line[:colon])
			value := strings.TrimSpace(line[colon+1:])
			headers.Add(name, value)
		}
	}

	return core.ParsedRequest{
		Method:  method,
		URI:     uri,
		Headers: headers,
		Body:    []byte(bodyText),
	}
}

func splitHeaderAndBody(rawText string) (header string, body string) {
	index, length := findHeaderBodySeparator(rawText)
	if index == -1 {
		return rawText, ""
	}

	return rawText[:index], rawText[index+length:]
}

func findHeaderBodySeparator(rawText string) (index int, length int) {
	index = strings.Index(rawText, headerBodySeparatorCRLF)
	length = len(headerBodySeparatorCRLF)
	if index != -1 {
		return index, length
	}

	index = strings.Index(rawText, headerBodySeparatorLF)
	length = len(headerBodySeparatorLF)
	return index, length
}

func SplitLines(value string) []string {
	if value == "" {
		return nil
	}

	return strings.FieldsFunc(value, func(r rune) bool {
		return r == '\r' || r == '\n'
	})
}

func parseStartLine(line string) (method string, uri string) {
	parts := strings.Fields(strings.TrimSpace(line))
	if len(parts) > 0 {
		method = parts[0]
	}
	if len(parts) > 1 {
		uri = parts[1]
	}

	return method, uri
}
