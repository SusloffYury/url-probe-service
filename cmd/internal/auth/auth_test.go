package auth

import (
	"testing"
	"time"
)

func TestTokenLifecycle(t *testing.T) {
	m := New(1 * time.Second)

	token := m.Generate()
	if !m.Validate(token) {
		t.Fatal("token should be valid")
	}

	time.Sleep(2 * time.Second)
	if m.Validate(token) {
		t.Fatal("token should be expired")
	}
}
