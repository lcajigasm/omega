package netdiag

import (
	"context"
	"crypto/tls"
	"errors"
	"fmt"
	"net"
	"os"
	"strings"
	"time"

	"github.com/lcajigasm/omega/internal/diagnostic"
)

func proxyReading(get func(string) string) diagnostic.Reading {
	r := diagnostic.New("proxy", "HTTP_PROXY, HTTPS_PROXY, ALL_PROXY y minúsculas")
	r.Observe("Sin variables de proxy")
	for _, key := range []string{"HTTP_PROXY", "HTTPS_PROXY", "ALL_PROXY", "http_proxy", "https_proxy", "all_proxy"} {
		if v := get(key); v != "" {
			r.Observe("Configurado en " + key)
			r.Active = true
			if _, err := proxyAddress(v); err != nil {
				r.Alert("Dirección de proxy inválida", "Revisar el formato de "+key, "Repetir diagnostic y comprobar que desaparece el aviso")
				break
			}
		}
	}
	return r
}

func Diagnose(ctx context.Context, online bool) []diagnostic.Reading {
	proxy := proxyReading(os.Getenv)
	vpn := diagnostic.New("vpn", "net.Interfaces")
	if interfaces, err := net.Interfaces(); err == nil {
		vpn.Observe("Sin interfaz de túnel reconocida")
		for _, i := range interfaces {
			name := strings.ToLower(i.Name)
			if i.Flags&net.FlagUp != 0 && (strings.HasPrefix(name, "utun") || strings.HasPrefix(name, "tun") || strings.HasPrefix(name, "wg") || strings.Contains(name, "vpn")) {
				vpn.Observe("Posible túnel activo")
				vpn.Active = true
				break
			}
		}
	}
	const target = "example.com"
	dns := diagnostic.New("dns", "resolver del sistema · "+target)
	cert := diagnostic.New("certificates", "TLS directo · "+target)
	if online {
		addresses, err := net.DefaultResolver.LookupHost(ctx, target)
		if err != nil || len(addresses) == 0 {
			dns.Evidence = "Resolución fallida"
			dns.Alert("El destino puede ser inaccesible", "Revisar conexión y DNS de la VPN si está activa", "Repetir diagnostic --online y confirmar resolución")
		} else {
			dns.Observe(fmt.Sprintf("%d direcciones", len(addresses)))
			dialer := tls.Dialer{Config: &tls.Config{ServerName: target, MinVersion: tls.VersionTLS12}}
			conn, err := dialer.DialContext(ctx, "tcp", net.JoinHostPort(addresses[0], "443"))
			var invalid *tls.CertificateVerificationError
			switch {
			case err == nil:
				leaf := conn.(*tls.Conn).ConnectionState().PeerCertificates[0]
				conn.Close()
				cert.Observe("Verificado hasta " + leaf.NotAfter.UTC().Format(time.RFC3339))
			case errors.As(err, &invalid):
				cert.Evidence = "Validación TLS fallida"
				cert.Alert("La identidad del destino no está verificada", "Revisar reloj y certificados corporativos", "Repetir diagnostic --online sin desactivar TLS")
			default:
				cert.Evidence = "Sin conexión directa al destino"
			}
		}
	} else {
		dns.Evidence = "Requiere --online"
		cert.Evidence = dns.Evidence
	}
	return []diagnostic.Reading{proxy, vpn, dns, cert}
}
