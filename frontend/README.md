# frontend (React + Vite)

Dos pantallas (endosos y rutas de grúas) con login contra el servicio de endosos.

## Desarrollo
    npm install
    npm run dev          # http://localhost:5173
Requiere `endorsement-service` (3000) y `route-service` (8080) en ejecución. En desarrollo las llamadas pasan por el proxy de Vite.

## Producción
Las URLs se definen al compilar: `VITE_ENDORSEMENT_API_URL` y `VITE_ROUTE_API_URL` (ver `.env.example`).
El `Dockerfile` las recibe como `--build-arg` y sirve el sitio con nginx en el puerto 8080.
