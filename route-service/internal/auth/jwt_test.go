package auth

import (
	"strings"
	"testing"
	"time"
)

func TestTokenValido(t *testing.T) {
	v := NewVerifier("secreto")
	if err := v.Verify(v.Issue("evaluador", time.Hour)); err != nil {
		t.Fatal(err)
	}
}

func TestTokenExpirado(t *testing.T) {
	v := NewVerifier("secreto")
	tok := v.Issue("evaluador", -time.Minute)
	if err := v.Verify(tok); err == nil {
		t.Fatal("se esperaba error por expiración")
	}
}

func TestFirmaIncorrecta(t *testing.T) {
	tok := NewVerifier("otro").Issue("x", time.Hour)
	if err := NewVerifier("secreto").Verify(tok); err == nil {
		t.Fatal("se esperaba error por firma")
	}
}

func TestTokenMalformado(t *testing.T) {
	v := NewVerifier("secreto")
	for _, tok := range []string{"", "abc", "a.b", "a.b.c"} {
		if v.Verify(tok) == nil {
			t.Fatalf("token %q debió rechazarse", tok)
		}
	}
}

func TestRechazaAlgNone(t *testing.T) {
	v := NewVerifier("secreto")
	tok := v.Issue("x", time.Hour)
	parts := strings.Split(tok, ".")
	// header {"alg":"none","typ":"JWT"}
	parts[0] = "eyJhbGciOiJub25lIiwidHlwIjoiSldUIn0"
	if v.Verify(strings.Join(parts, ".")) == nil {
		t.Fatal("alg none debió rechazarse")
	}
}
