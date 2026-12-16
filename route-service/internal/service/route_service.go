package service

import (
	"strings"

	"route-service/internal/routing"
)

// RouteRequest es el DTO de entrada (contrato público de la API).
type RouteRequest struct {
	AccidentLocation string                        `json:"accidentLocation"`
	Depots           []string                      `json:"depots"`
	Graph            map[string]map[string]float64 `json:"graph"`
}

// RouteResponse es el DTO de salida.
type RouteResponse struct {
	FromDepot string   `json:"fromDepot"`
	To        string   `json:"to"`
	Path      []string `json:"path"`
	Distance  float64  `json:"distance"`
}

// ValidationError marca errores de entrada (HTTP 400).
type ValidationError struct{ Msg string }

func (e *ValidationError) Error() string { return e.Msg }

// RouteService orquesta la validación y delega el cálculo en un PathFinder.
type RouteService struct {
	finder routing.PathFinder
}

func NewRouteService(f routing.PathFinder) *RouteService { return &RouteService{finder: f} }

func (s *RouteService) Calculate(req RouteRequest) (RouteResponse, error) {
	if strings.TrimSpace(req.AccidentLocation) == "" {
		return RouteResponse{}, &ValidationError{"accidentLocation es obligatorio"}
	}
	if len(req.Depots) == 0 {
		return RouteResponse{}, &ValidationError{"depots debe tener al menos una base"}
	}
	if len(req.Graph) == 0 {
		return RouteResponse{}, &ValidationError{"graph es obligatorio"}
	}

	res, err := s.finder.NearestDepot(routing.Graph(req.Graph), req.Depots, req.AccidentLocation)
	if err != nil {
		return RouteResponse{}, err
	}
	return RouteResponse{FromDepot: res.FromDepot, To: res.To, Path: res.Path, Distance: res.Distance}, nil
}
