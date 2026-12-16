package httpapi

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"route-service/internal/auth"
	"route-service/internal/routing"
	"route-service/internal/service"
)

const example = `{
 "accidentLocation": "San Isidro",
 "depots": ["Miraflores", "Ate"],
 "graph": {
  "Miraflores": {"San Isidro": 7, "Barranco": 3},
  "San Isidro": {"Miraflores": 7, "Lince": 4},
  "Barranco": {"Miraflores": 3, "Surco": 5},
  "Lince": {"San Isidro": 4, "Surco": 6},
  "Surco": {"Barranco": 5, "Lince": 6, "Ate": 10},
  "Ate": {"Surco": 10}
 }
}`

func setup() (http.Handler, string) {
	v := auth.NewVerifier("secreto-de-prueba")
	h := New(service.NewRouteService(routing.NewDijkstra()), v, "*")
	return h, v.Issue("evaluador", time.Hour)
}

func do(h http.Handler, token, body string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(http.MethodPost, "/api/v1/routes/optimal", strings.NewReader(body))
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	return rec
}

func TestEjemploDelEnunciado(t *testing.T) {
	h, tok := setup()
	rec := do(h, tok, example)
	if rec.Code != 200 {
		t.Fatalf("status %d: %s", rec.Code, rec.Body)
	}
	var got map[string]any
	_ = json.Unmarshal(rec.Body.Bytes(), &got)
	if got["fromDepot"] != "Miraflores" || got["to"] != "San Isidro" || got["distance"] != float64(7) {
		t.Fatalf("respuesta inesperada: %v", got)
	}
	if p := got["path"].([]any); len(p) != 2 || p[0] != "Miraflores" || p[1] != "San Isidro" {
		t.Fatalf("path inesperado: %v", p)
	}
}

func TestSinTokenDevuelve401(t *testing.T) {
	h, _ := setup()
	if rec := do(h, "", example); rec.Code != 401 {
		t.Fatalf("status %d", rec.Code)
	}
}

func TestTokenInvalidoDevuelve401(t *testing.T) {
	h, _ := setup()
	if rec := do(h, "abc.def.ghi", example); rec.Code != 401 {
		t.Fatalf("status %d", rec.Code)
	}
}

func TestNoAlcanzableDevuelve404Controlado(t *testing.T) {
	h, tok := setup()
	body := `{"accidentLocation":"D","depots":["A"],"graph":{"A":{"B":1},"C":{"D":2}}}`
	rec := do(h, tok, body)
	if rec.Code != 404 || !strings.Contains(rec.Body.String(), "UNREACHABLE") {
		t.Fatalf("status %d: %s", rec.Code, rec.Body)
	}
}

func TestEntradasInvalidasDevuelven400(t *testing.T) {
	h, tok := setup()
	cases := []string{
		`no es json`,
		`{"depots":["A"],"graph":{"A":{"B":1}}}`,
		`{"accidentLocation":"B","depots":[],"graph":{"A":{"B":1}}}`,
		`{"accidentLocation":"B","depots":["A"],"graph":{}}`,
		`{"accidentLocation":"Cusco","depots":["A"],"graph":{"A":{"B":1}}}`,
		`{"accidentLocation":"B","depots":["A"],"graph":{"A":{"B":-3}}}`,
	}
	for _, c := range cases {
		if rec := do(h, tok, c); rec.Code != 400 {
			t.Fatalf("caso %q: status %d (%s)", c, rec.Code, rec.Body)
		}
	}
}

func TestHealthSinToken(t *testing.T) {
	h, _ := setup()
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/health", nil))
	if rec.Code != 200 {
		t.Fatalf("status %d", rec.Code)
	}
}
