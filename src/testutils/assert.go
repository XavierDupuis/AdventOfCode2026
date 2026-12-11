package testutils

import "testing"

func AssertEqual(t testing.TB, actual int, expected int) {
	t.Helper()
	if actual != expected {
		t.Errorf("got %d, expected %d", actual, expected)
	}
}
func AssertEqualString(t testing.TB, actual string, expected string) {
	t.Helper()
	if actual != expected {
		t.Errorf("got %s, expected %s", actual, expected)
	}
}
