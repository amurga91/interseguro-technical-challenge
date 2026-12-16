package routing

import (
	"errors"
	"fmt"
	"math"
)

// Graph es una lista de adyacencia dirigida: distrito -> vecino -> distancia.
// Los distritos son nodos libres (strings) y las distancias son los pesos,
// por lo que el grafo de Lima puede cambiar en cada solicitud sin tocar la lógica.
type Graph map[string]map[string]float64

// Result es la ruta más corta desde la base más cercana hasta el siniestro.
type Result struct {
	FromDepot string
	To        string
	Path      []string
	Distance  float64
}

// Errores controlados del dominio.
var (
	ErrNoDepots        = errors.New("debe indicar al menos una base de grúas")
	ErrUnknownLocation = errors.New("ubicación no encontrada en el grafo")
	ErrInvalidGraph    = errors.New("grafo inválido")
	ErrUnreachable     = errors.New("la ubicación del accidente no es alcanzable desde ninguna base")
)

// PathFinder abstrae el algoritmo de camino mínimo (principio de inversión de dependencias).
type PathFinder interface {
	NearestDepot(g Graph, depots []string, target string) (Result, error)
}

// Validate comprueba que los pesos sean números finitos y no negativos
// (requisito de Dijkstra).
func (g Graph) Validate() error {
	for from, edges := range g {
		for to, w := range edges {
			if math.IsNaN(w) || math.IsInf(w, 0) || w < 0 {
				return fmt.Errorf("%w: distancia inválida entre %q y %q", ErrInvalidGraph, from, to)
			}
		}
	}
	return nil
}

// nodes devuelve todos los nodos, incluidos los que solo aparecen como destino.
func (g Graph) nodes() map[string]struct{} {
	set := make(map[string]struct{}, len(g))
	for from, edges := range g {
		set[from] = struct{}{}
		for to := range edges {
			set[to] = struct{}{}
		}
	}
	return set
}
