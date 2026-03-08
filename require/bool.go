package require

import "testing"

func True(t *testing.T, got bool) {
	t.Helper()
	if !got {
		t.Fatal("expected true; got false")
	}
}

func False(t *testing.T, got bool) {
	t.Helper()
	if got {
		t.Fatal("expected false; got true")
	}
}
