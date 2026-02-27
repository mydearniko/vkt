package core

import (
	"net/http"
	"strings"
)

type HeaderMap map[string][]string

func (h HeaderMap) Clone() HeaderMap {
	if h == nil {
		return HeaderMap{}
	}

	cloned := make(HeaderMap, len(h))
	for key, values := range h {
		cloned[key] = append([]string(nil), values...)
	}

	return cloned
}

func (h HeaderMap) Get(name string) string {
	values := h.Values(name)
	if len(values) == 0 {
		return ""
	}

	return values[0]
}

func (h HeaderMap) Values(name string) []string {
	for key, values := range h {
		if strings.EqualFold(key, name) {
			return append([]string(nil), values...)
		}
	}

	return nil
}

func (h *HeaderMap) Add(name, value string) {
	if *h == nil {
		*h = HeaderMap{}
	}

	for key := range *h {
		if strings.EqualFold(key, name) {
			(*h)[key] = append((*h)[key], value)
			return
		}
	}

	(*h)[name] = []string{value}
}

func (h *HeaderMap) Set(name, value string) {
	h.Delete(name)
	h.Add(name, value)
}

func (h *HeaderMap) Delete(name string) {
	if *h == nil {
		return
	}

	for key := range *h {
		if strings.EqualFold(key, name) {
			delete(*h, key)
		}
	}
}

func (h HeaderMap) HTTPHeader() http.Header {
	headers := make(http.Header, len(h))
	for key, values := range h {
		for _, value := range values {
			headers.Add(key, value)
		}
	}

	return headers
}
