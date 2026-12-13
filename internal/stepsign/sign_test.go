package stepsign

import "testing"

func TestSignRoundTrip(t *testing.T) {
	key := []byte("test-key-not-a-secret")
	sig := Sign(key, "echo-step", "echo hi")
	if !Verify(key, "echo-step", "echo hi", sig) {
		t.Fatal("a signature omega just made did not verify")
	}
	if Verify(key, "echo-step", "echo hi", sig+"aa") {
		t.Fatal("a longer signature verified")
	}
	if Verify([]byte("other"), "echo-step", "echo hi", sig) {
		t.Fatal("another key verified")
	}
	if Verify(key, "echo-step", "echo no", sig) {
		t.Fatal("another command verified")
	}
}
