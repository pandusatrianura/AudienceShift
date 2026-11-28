package main

import (
	"crypto/tls"
	"flag"
	"fmt"
	"log"
	"net/http"
	"os"
	"strings"

	"golang.org/x/crypto/acme/autocert"

	"github.com/pandusatrianura/AudienceShift/internal/features/tunnel"
)

func runServer(args []string) {
	fs := flag.NewFlagSet("server", flag.ExitOnError)
	addr := fs.String("addr", ":8080", "TCP address for HTTP/HTTPS ingress and tunnel connection")
	domain := fs.String("domain", "", "Base domain name for subdomain routing (e.g. tunnel.mycompany.com)")
	token := fs.String("token", "", "Shared authentication secret required for tunnel clients")
	certFile := fs.String("cert", "", "Path to custom TLS certificate file")
	keyFile := fs.String("key", "", "Path to custom TLS private key file")
	acme := fs.Bool("acme", false, "Enable automatic Let's Encrypt TLS certificate provisioning")
	acmeEmail := fs.String("acme-email", "", "Contact email for Let's Encrypt registration and notifications")
	acmeCache := fs.String("acme-cache", "./certs", "Directory path to cache issued TLS certificates")
	acmeHosts := fs.String("acme-hosts", "", "Allowed hostnames for ACME certificates, comma-separated (default: domain)")
	rateLimit := fs.Float64("rate-limit", 60.0, "Ingress rate limit in requests per second per tunnel subdomain (0 to disable)")
	rateBurst := fs.Float64("rate-burst", 120.0, "Ingress rate burst capacity per tunnel subdomain")

	_ = fs.Parse(args)

	tunnelServer := tunnel.NewServer(*domain, *token)
	if *rateLimit > 0 {
		tunnelServer.RateLimit = *rateLimit
	}
	if *rateBurst > 0 {
		tunnelServer.RateBurst = *rateBurst
	}

	fmt.Println("──────────────────────────────────────────────────────────")
	fmt.Printf("🚀 AudienceShift Tunnel Relay Server running on %s\n", *addr)
	if *domain != "" {
		fmt.Printf("🌐 Subdomain Base: *.%s\n", *domain)
	}
	if *token != "" {
		fmt.Println("🔒 Client authentication enabled (token required)")
	}
	fmt.Println("──────────────────────────────────────────────────────────")

	var err error
	if *acme {
		if *domain == "" && *acmeHosts == "" {
			log.Fatalf("Error: --domain or --acme-hosts must be specified when using --acme")
		}

		if err := os.MkdirAll(*acmeCache, 0700); err != nil {
			log.Fatalf("Failed to create ACME cache directory %s: %v", *acmeCache, err)
		}

		allowedHosts := []string{*domain}
		if *acmeHosts != "" {
			allowedHosts = strings.Split(*acmeHosts, ",")
			for i := range allowedHosts {
				allowedHosts[i] = strings.TrimSpace(allowedHosts[i])
			}
		}

		certManager := &autocert.Manager{
			Prompt:     autocert.AcceptTOS,
			HostPolicy: autocert.HostWhitelist(allowedHosts...),
			Cache:      autocert.DirCache(*acmeCache),
			Email:      *acmeEmail,
		}

		// Stand up HTTP-01 challenge responder & HTTP->HTTPS redirect on port 80
		go func() {
			log.Println("Starting HTTP-to-HTTPS redirect & ACME HTTP-01 responder on :80...")
			fallback := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if r.URL.Path == "/healthz" || r.URL.Path == "/status" {
					tunnelServer.ServeHTTP(w, r)
					return
				}
				target := "https://" + r.Host + r.URL.RequestURI()
				http.Redirect(w, r, target, http.StatusMovedPermanently)
			})
			httpServer := &http.Server{
				Addr:    ":80",
				Handler: certManager.HTTPHandler(fallback),
			}
			if err := httpServer.ListenAndServe(); err != nil && err != http.ErrServerClosed {
				log.Printf("ACME HTTP listener error: %v", err)
			}
		}()

		httpsServer := &http.Server{
			Addr:    *addr,
			Handler: tunnelServer,
			TLSConfig: &tls.Config{
				GetCertificate: certManager.GetCertificate,
				NextProtos:     []string{"h2", "http/1.1", "acme-tls/1"},
			},
		}

		fmt.Printf("🔒 Let's Encrypt TLS enabled for %v (cache: %s)\n", allowedHosts, *acmeCache)
		err = httpsServer.ListenAndServeTLS("", "")
	} else if *certFile != "" && *keyFile != "" {
		err = http.ListenAndServeTLS(*addr, *certFile, *keyFile, tunnelServer)
	} else {
		err = http.ListenAndServe(*addr, tunnelServer)
	}

	if err != nil && err != http.ErrServerClosed {
		log.Fatalf("Server exited with error: %v", err)
	}
}
