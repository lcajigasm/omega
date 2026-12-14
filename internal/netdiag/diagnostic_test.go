package netdiag

import (
	"context"
	"fmt"
	"strings"
	"testing"
)

func TestProxyPrivacy(t *testing.T) {
	r := proxyReading(func(string) string { return "http://secret:password@" })
	if r.Status != "alert" || strings.Contains(fmt.Sprint(r), "secret") || r.Verify == "" {
		t.Fatal(r)
	}
}
func TestOfflineDiagnosis(t *testing.T) {
	for _, r := range Diagnose(context.Background(), false) {
		if (r.Topic == "dns" || r.Topic == "certificates") && r.Status != "unavailable" {
			t.Fatal(r)
		}
	}
}
