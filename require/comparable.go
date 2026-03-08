package require

import "testing"

func Equal[E comparable](t *testing.T, expected, actual E) {
	t.Helper()
	if expected != actual {
		t.Errorf("expected value: %v, got: %v", expected, actual)
	}
}
