// File: dnsserver/webdnsserver.go
package dnsserver

import (
	"encoding/base64"
	"io"
	"log"
	"net/http"

	"GoHole/services"

	"github.com/gorilla/mux"
	"github.com/miekg/dns"
)

func RegisterWebDNSServer(router *mux.Router, blocklistService *services.BlocklistService, reportService *services.ReportService, dnsServer *DNSServer) {
	router.HandleFunc("/dns", func(w http.ResponseWriter, r *http.Request) {
		var dnsData []byte
		var err error

		if r.Method == http.MethodGet {
			encoded := r.URL.Query().Get("dns")
			if encoded == "" {
				http.Error(w, "Missing dns parameter", http.StatusBadRequest)
				return
			}
			dnsData, err = base64.RawURLEncoding.DecodeString(encoded)
			if err != nil {
				http.Error(w, "Invalid base64 dns parameter", http.StatusBadRequest)
				return
			}
		} else if r.Method == http.MethodPost {
			dnsData, err = io.ReadAll(r.Body)
			if err != nil {
				http.Error(w, "Failed to read body", http.StatusBadRequest)
				return
			}
		} else {
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
			return
		}

		msg := new(dns.Msg)
		if err := msg.Unpack(dnsData); err != nil {
			http.Error(w, "Failed to parse DNS message", http.StatusBadRequest)
			return
		}

		response := new(dns.Msg)
		response.SetReply(msg)
		response.Authoritative = true
		response.RecursionAvailable = true
		response.Rcode = dns.RcodeSuccess

		clientIP := r.RemoteAddr

		for _, q := range msg.Question {
			rr := dnsServer.ResolveDomain(q, clientIP, "DNS-Over-HTTPS")
			response.Answer = append(response.Answer, rr...)
		}

		respData, err := response.Pack()
		if err != nil {
			http.Error(w, "Failed to pack DNS response", http.StatusInternalServerError)
			log.Printf("[DoH ERROR] Failed to pack response: %v", err)
			return
		}

		w.Header().Set("Content-Type", "application/dns-message")
		w.Write(respData)
	})
}