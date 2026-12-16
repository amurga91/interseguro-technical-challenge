# route-service (Go)

API de rutas óptimas para asignación de grúas. Dijkstra multi-origen, JWT HS256, stdlib únicamente.

- `GET  /health`
- `POST /api/v1/routes/optimal` (Bearer JWT) — entrada/salida según el enunciado.
- Errores: 400 entrada inválida, 401 sin token o token inválido, 404 `UNREACHABLE`.

## Ejecutar
    set JWT_SECRET=<el mismo de endorsement-service>
    go run ./cmd/server        # puerto 8080 (PORT)
    go test ./...
