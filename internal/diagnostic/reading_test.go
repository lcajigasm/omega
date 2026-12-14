package diagnostic

import (
	"slices"
	"testing"
)

func TestValidate(t *testing.T) {
	r := New("battery", "test")
	if e := r.Validate(); e != nil {
		t.Fatal("absent sensor is a valid, distinct reading:", e)
	}
	r.Observe("95%")
	if e := r.Validate(); e != nil || r.Status == Unavailable {
		t.Fatal(e)
	}
	r.Alert("impact", "", "verify")
	if r.Validate() == nil {
		t.Fatal("alert without action accepted")
	}
	r.Action = "act"
	if e := r.Validate(); e != nil {
		t.Fatal(e)
	}
	bad := New("x", "s")
	bad.Action = "do something"
	if bad.Validate() == nil {
		t.Fatal("unavailable reading suggested an action")
	}
}

func TestCorrelate(t *testing.T) {
	dns, vpn, proxy, disk := New("dns", "s"), New("vpn", "s"), New("proxy", "s"), New("disk", "s")
	dns.Evidence = "fail"
	dns.Alert("i", "a", "v")
	vpn.Observe("tunnel")
	vpn.Active = true
	proxy.Observe("none")
	disk.Observe("50%")
	out := Correlate([]Reading{dns, vpn, proxy, disk})
	if !slices.Equal(out[0].Related, []string{"vpn"}) || out[1].Related != nil {
		t.Fatal(out)
	}
}
