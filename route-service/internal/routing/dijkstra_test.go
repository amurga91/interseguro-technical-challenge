package routing

import (
	"errors"
	"reflect"
	"testing"
)

func limaGraph() Graph {
	return Graph{
		"Miraflores": {"San Isidro": 7, "Barranco": 3},
		"San Isidro": {"Miraflores": 7, "Lince": 4},
		"Barranco":   {"Miraflores": 3, "Surco": 5},
		"Lince":      {"San Isidro": 4, "Surco": 6},
		"Surco":      {"Barranco": 5, "Lince": 6, "Ate": 10},
		"Ate":        {"Surco": 10},
	}
}

func TestEjemploDelEnunciado(t *testing.T) {
	got, err := NewDijkstra().NearestDepot(limaGraph(), []string{"Miraflores", "Ate"}, "San Isidro")
	if err != nil {
		t.Fatal(err)
	}
	want := Result{FromDepot: "Miraflores", To: "San Isidro", Path: []string{"Miraflores", "San Isidro"}, Distance: 7}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("got %+v, want %+v", got, want)
	}
}

func TestEligeLaBaseMasCercana(t *testing.T) {
	got, err := NewDijkstra().NearestDepot(limaGraph(), []string{"Ate", "Barranco"}, "Lince")
	if err != nil {
		t.Fatal(err)
	}
	// Barranco -> Surco -> Lince = 11; Ate -> Surco -> Lince = 16
	if got.FromDepot != "Barranco" || got.Distance != 11 {
		t.Fatalf("got %+v", got)
	}
	if !reflect.DeepEqual(got.Path, []string{"Barranco", "Surco", "Lince"}) {
		t.Fatalf("ruta inesperada: %v", got.Path)
	}
}

func TestRutaDeVariosSaltos(t *testing.T) {
	got, err := NewDijkstra().NearestDepot(limaGraph(), []string{"Ate"}, "Barranco")
	if err != nil {
		t.Fatal(err)
	}
	if got.Distance != 15 || !reflect.DeepEqual(got.Path, []string{"Ate", "Surco", "Barranco"}) {
		t.Fatalf("got %+v", got)
	}
}

func TestRespetaElSentidoDeLasAristas(t *testing.T) {
	g := Graph{"A": {"B": 1}} // B no llega a A
	_, err := NewDijkstra().NearestDepot(g, []string{"B"}, "A")
	if !errors.Is(err, ErrUnreachable) {
		t.Fatalf("se esperaba ErrUnreachable, got %v", err)
	}
}

func TestNoAlcanzable(t *testing.T) {
	g := Graph{"A": {"B": 1}, "C": {"D": 2}}
	_, err := NewDijkstra().NearestDepot(g, []string{"A"}, "D")
	if !errors.Is(err, ErrUnreachable) {
		t.Fatalf("se esperaba ErrUnreachable, got %v", err)
	}
}

func TestAccidenteEnUnaBase(t *testing.T) {
	got, err := NewDijkstra().NearestDepot(limaGraph(), []string{"Miraflores", "Ate"}, "Ate")
	if err != nil {
		t.Fatal(err)
	}
	if got.FromDepot != "Ate" || got.Distance != 0 || !reflect.DeepEqual(got.Path, []string{"Ate"}) {
		t.Fatalf("got %+v", got)
	}
}

func TestEmpateGanaLaPrimeraBase(t *testing.T) {
	g := Graph{"A": {"X": 5}, "B": {"X": 5}}
	got, err := NewDijkstra().NearestDepot(g, []string{"B", "A"}, "X")
	if err != nil {
		t.Fatal(err)
	}
	if got.FromDepot != "B" {
		t.Fatalf("got %+v", got)
	}
}

func TestNodoSoloDestino(t *testing.T) {
	g := Graph{"A": {"B": 2}} // B no tiene entrada propia
	got, err := NewDijkstra().NearestDepot(g, []string{"A"}, "B")
	if err != nil || got.Distance != 2 {
		t.Fatalf("got %+v, err %v", got, err)
	}
}

func TestErroresDeValidacion(t *testing.T) {
	d := NewDijkstra()
	if _, err := d.NearestDepot(limaGraph(), nil, "Ate"); !errors.Is(err, ErrNoDepots) {
		t.Fatalf("sin bases: %v", err)
	}
	if _, err := d.NearestDepot(limaGraph(), []string{"Miraflores"}, "Cusco"); !errors.Is(err, ErrUnknownLocation) {
		t.Fatalf("destino desconocido: %v", err)
	}
	if _, err := d.NearestDepot(limaGraph(), []string{"Cusco"}, "Ate"); !errors.Is(err, ErrUnknownLocation) {
		t.Fatalf("base desconocida: %v", err)
	}
	neg := Graph{"A": {"B": -1}}
	if _, err := d.NearestDepot(neg, []string{"A"}, "B"); !errors.Is(err, ErrInvalidGraph) {
		t.Fatalf("peso negativo: %v", err)
	}
}
