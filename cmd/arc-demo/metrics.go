package main

import (
	"io"
	"log"
	"net/http"
	"strings"
)

// Record only enumerated labels, without request URLs, payloads or visitor IDs.
func recordEvent(w http.ResponseWriter, r *http.Request) {
	source, event := r.PathValue("source"), r.PathValue("event")
	if site := r.Header.Get("Sec-Fetch-Site"); site != "" && site != "same-origin" {
		http.Error(w, "Forbidden", 403)
		return
	}
	if !member(source, "direct github instagram threads x facebook linkedin geeknews hn reddit npm other") ||
		!member(event, "view customize gallery share open-preset copy-code download github profile-copy profile-github npm-copy") || !emptyEvent(r) {
		http.Error(w, "Invalid event", 400)
		return
	}
	if r.Header.Get("DNT") != "1" && r.Header.Get("Sec-GPC") != "1" {
		log.Printf("arc_event %s %s", source, event)
	}
	w.WriteHeader(http.StatusNoContent)
}

// The tunnel can forward an empty POST using chunked transfer encoding.
func emptyEvent(r *http.Request) bool {
	if r.ContentLength >= 0 {
		return r.ContentLength == 0
	}
	var first [1]byte
	_, err := io.ReadFull(r.Body, first[:])
	return err == io.EOF
}

func member(value, options string) bool {
	for _, word := range strings.Fields(options) {
		if value == word {
			return true
		}
	}
	return false
}
