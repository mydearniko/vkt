package protocol

import "testing"

func TestParseHTTPRequestPreservesDuplicateHeaders(t *testing.T) {
	rawRequest := "GET / HTTP/1.1\nHost: example.com\nCookie: a=1\nCookie: b=2\nUser-Agent: test\n\nbody content"

	result := ParseHTTPRequest(rawRequest)

	cookies := result.Headers.Values("Cookie")
	if len(cookies) != 2 || cookies[0] != "a=1" || cookies[1] != "b=2" {
		t.Fatalf("unexpected cookies: %#v", cookies)
	}
	if got := result.Headers.Get("Host"); got != "example.com" {
		t.Fatalf("unexpected host %q", got)
	}
}

func TestParseHTTPRequestPreservesBody(t *testing.T) {
	body := "line1\r\nline2\r\nline3"
	rawRequest := "POST /submit HTTP/1.1\nHost: example.com\nContent-Type: text/plain\n\n" + body

	result := ParseHTTPRequest(rawRequest)

	if got := string(result.Body); got != body {
		t.Fatalf("unexpected body %q", got)
	}
}

func TestParseHTTPRequestSupportsCRLFAndLF(t *testing.T) {
	crlf := "GET / HTTP/1.1\r\nHost: test\r\n\r\nbody"
	lf := "GET / HTTP/1.1\nHost: test\n\nbody"

	if got := string(ParseHTTPRequest(crlf).Body); got != "body" {
		t.Fatalf("unexpected CRLF body %q", got)
	}
	if got := string(ParseHTTPRequest(lf).Body); got != "body" {
		t.Fatalf("unexpected LF body %q", got)
	}
}

func TestParseHTTPRequestAllowsEmptyInput(t *testing.T) {
	result := ParseHTTPRequest("")

	if result.Method != "" || result.URI != "" {
		t.Fatalf("unexpected parsed request %#v", result)
	}
	if len(result.Headers) != 0 {
		t.Fatalf("expected empty headers, got %#v", result.Headers)
	}
	if len(result.Body) != 0 {
		t.Fatalf("expected empty body, got %q", string(result.Body))
	}
}
