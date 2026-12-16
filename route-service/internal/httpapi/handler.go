package httpapi

import (
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"strings"

	"route-service/internal/auth"
	"route-service/internal/routing"
	"route-service/internal/service"
)

type Handler struct {
	svc      *service.RouteService
	verifier *auth.Verifier
	origin   string
}

func New(svc *service.RouteService, v *auth.Verifier, allowedOrigin string) http.Handler {
	h := &Handler{svc: svc, verifier: v, origin: allowedOrigin}
	mux := http.NewServeMux()
	mux.HandleFunc("GET /health", func(w http.ResponseWriter, _ *http.Request) {
		writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
	})
	mux.Handle("POST /api/v1/routes/optimal", h.requireAuth(http.HandlerFunc(h.optimal)))
	return h.cors(mux)
}

func (h *Handler) cors(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", h.origin)
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, OPTIONS")
		w.Header().Set("Vary", "Origin")
		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusNoContent)
			return
		}
		next.ServeHTTP(w, r)
	})
}

func (h *Handler) requireAuth(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hdr := r.Header.Get("Authorization")
		token, ok := strings.CutPrefix(hdr, "Bearer ")
		if !ok {
			w.Header().Set("WWW-Authenticate", "Bearer")
			writeError(w, http.StatusUnauthorized, "UNAUTHORIZED", "Missing authentication")
			return
		}
		if err := h.verifier.Verify(token); err != nil {
			w.Header().Set("WWW-Authenticate", "Bearer")
			writeError(w, http.StatusUnauthorized, "UNAUTHORIZED", "Token inválido o expirado")
			return
		}
		next.ServeHTTP(w, r)
	})
}

func (h *Handler) optimal(w http.ResponseWriter, r *http.Request) {
	r.Body = http.MaxBytesReader(w, r.Body, 1<<20)
	var req service.RouteRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "BAD_REQUEST", "JSON inválido: "+err.Error())
		return
	}

	res, err := h.svc.Calculate(req)
	if err != nil {
		var ve *service.ValidationError
		switch {
		case errors.As(err, &ve):
			writeError(w, http.StatusBadRequest, "BAD_REQUEST", ve.Msg)
		case errors.Is(err, routing.ErrNoDepots),
			errors.Is(err, routing.ErrUnknownLocation),
			errors.Is(err, routing.ErrInvalidGraph):
			writeError(w, http.StatusBadRequest, "BAD_REQUEST", err.Error())
		case errors.Is(err, routing.ErrUnreachable):
			writeError(w, http.StatusNotFound, "UNREACHABLE", err.Error())
		default:
			log.Printf("error inesperado: %v", err)
			writeError(w, http.StatusInternalServerError, "INTERNAL", "Error interno")
		}
		return
	}
	writeJSON(w, http.StatusOK, res)
}

func writeJSON(w http.ResponseWriter, status int, body any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(body)
}

func writeError(w http.ResponseWriter, status int, code, msg string) {
	writeJSON(w, status, map[string]any{"statusCode": status, "error": code, "message": msg})
}
