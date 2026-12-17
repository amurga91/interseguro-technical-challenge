# Reto técnico Interseguro

Solución a tres retos: traductor de endosos, rutas óptimas de grúas y rediseño de préstamos de renta particular.

**Autor:** Andrés Marcos Murga Robles

> **Estado:** APIs y frontend desplegados en Render; diseño TO-BE de préstamos documentado.

## 1. Entregables

| Recurso | Enlace |
|---|---|
| Frontend | https://reto-interseguro-amurga91.onrender.com |
| API de endosos (estado) | https://endorsement-service.onrender.com/health |
| API de rutas (estado) | https://rutas-amurga91.onrender.com/health |
| Documento de arquitectura (draw.io) | [`architecture/prestamos-tobe.drawio`](architecture/prestamos-tobe.drawio) |

Las credenciales de revisión se envían por correo y no se guardan en el repositorio.

> **Nota:** en la capa gratuita de Render los servicios web se duermen tras 15 minutos sin tráfico, por lo que la primera petición puede tardar un minuto o más.

La raíz (`/`) de cada API responde 404 porque no define ninguna ruta.

El documento de arquitectura tiene tres páginas: diseño TO-BE de préstamos, despliegue en Render de los ejercicios 1 y 2, y vista ejecutiva.

## 2. Vista general

```mermaid
flowchart LR
    U[Evaluador] --> F[Frontend React]
    F -->|JWT| E[endorsement-service<br/>Node + Hapi]
    F -->|JWT| R[route-service<br/>Go]
    E --> DB[(PostgreSQL)]
```

| Componente | Tecnología | Despliegue |
|---|---|---|
| Frontend | React + Vite | Render (Static Site) |
| Endosos | Node.js, Hapi, TypeORM | Render (Web Service, Docker) |
| Rutas | Go | Render (Web Service, Docker) |
| Base de datos | PostgreSQL | Neon (capa gratuita) |

```text
├── endorsement-service/
│   ├── src/{routes,controllers,services,repositories,entities,models,mappers}
│   └── test/
├── route-service/
│   ├── cmd/server/
│   └── internal/{httpapi,service,routing,auth}
├── frontend/
└── architecture/
```

## 3. Ejercicio 1: traductor de endosos

### Flujo

`Route → Controller → Service → Repository → Mapper → respuesta`

- **Route:** define el endpoint, valida el esquema y exige JWT.
- **Controller:** traduce entre HTTP y el servicio.
- **Service:** busca la plantilla activa y aplica las reglas.
- **Repository:** accede a la base de datos.
- **Mapper:** arma el JSON que consume el core.

No se crean las capas Integration ni Publisher porque el ejercicio no las necesita.

### Modelo de datos

```mermaid
erDiagram
    TEMPLATE ||--o{ TEMPLATE_FIELD : define
    TEMPLATE ||--o{ TEMPLATE_EVENT : aplica
    TEMPLATE {
        int id PK
        string product
        string endorsementType
        int version
        boolean active
        string eventDescription
        json requiredInputs
    }
    TEMPLATE_FIELD {
        int id PK
        int templateId FK
        string label
        string sourceField
        string defaultValue
        boolean required
        int position
    }
    TEMPLATE_EVENT {
        int id PK
        int templateId FK
        string description
        int orderEvent
    }
```

Restricciones: `(product, endorsementType, version)` único y una sola versión activa por producto y tipo.

### Reglas de transformación

Cada elemento de `dynamicData` sale de una fila de `template_field`, ordenada por `position`:

1. Si hay `sourceField` y el dato llegó, se usa ese dato.
2. Si no, se usa `defaultValue`.
3. Si es obligatorio y no hay ninguno de los dos, se responde `422`.

| Etiqueta | Campo origen | Valor por defecto |
|---|---|---|
| ProductosVida | producto |  |
| NombreUsuario | usuario |  |
| NumeroPolizaEndoso | policyNumber |  |
| TipoEndosoPol |  | Endoso Simple |
| ResponsableAtencion |  | SAC |
| EndosoModifPrima |  | Si |
| InicioVigenciaEndoso |  | Default |
| TipoVigenciaEndoso |  | (vacío) |
| EndososSimplesSACRumbo |  | TES008 |
| FechaSolicitud | fechaSolicitud |  |
| FechaCliente | fechaCliente |  |
| FechaEfectiva | fechaEfectiva |  |

La estructura externa del core (`productEntity`, `riskUnitEntities`, etc.) está en el mapper. Los campos, valores, orden y eventos están en la base de datos.

Para probarlo, `endorsement-service/sql/nueva-plantilla.sql` agrega el tipo de demostración `CambioMoneda` solo con datos.

**Extensibilidad:** un producto o tipo de endoso que use la misma estructura se agrega solo con datos. Una estructura externa distinta requeriría cambios en el mapper.

### API

`POST /api/v1/endorse/translate`, con cabecera `Authorization: Bearer <token>`.

```json
{
  "policyNumber": "08200000049",
  "idEnvio": 5984,
  "frecuencia": "Semestral",
  "tipoEndoso": "CambioFrecuencia",
  "producto": "Rumbo",
  "plan": "PlanRumbo",
  "moneda": "Nuevo Sol",
  "usuario": "interface.servicios",
  "fechaSolicitud": "2025-08-27",
  "fechaCliente": "2025-08-27",
  "fechaEfectiva": "2025-09-01"
}
```

| Código | Caso |
|---|---|
| 200 | Traducción correcta |
| 400 | Formato inválido |
| 401 | Token ausente o inválido |
| 404 | No existe plantilla activa |
| 422 | Falta un campo obligatorio |

## 4. Ejercicio 2: rutas óptimas

`POST /api/v1/routes/optimal`

Entrada:

```json
{
  "accidentLocation": "San Isidro",
  "depots": ["Miraflores", "Ate"],
  "graph": {
    "Miraflores": { "San Isidro": 7, "Barranco": 3 },
    "San Isidro": { "Miraflores": 7, "Lince": 4 },
    "Barranco": { "Miraflores": 3, "Surco": 5 },
    "Lince": { "San Isidro": 4, "Surco": 6 },
    "Surco": { "Barranco": 5, "Lince": 6, "Ate": 10 },
    "Ate": { "Surco": 10 }
  }
}
```

Salida:

```json
{ "fromDepot": "Miraflores", "to": "San Isidro", "path": ["Miraflores", "San Isidro"], "distance": 7 }
```

### Algoritmo

Dijkstra con cola de prioridad (`container/heap`). Todas las bases se cargan en la cola con distancia 0, lo que equivale a un nodo virtual de origen. Se ejecuta una sola vez y funciona con grafos dirigidos. Complejidad: `O((V + E) log V)`.

El grafo llega en cada solicitud, por lo que puede cambiar sin tocar el código.

| Código | Caso |
|---|---|
| 200 | Ruta encontrada |
| 400 | Sin bases, nodos inexistentes o distancias negativas |
| 401 | Token ausente o inválido |
| 404 | Destino no alcanzable desde ninguna base (`UNREACHABLE`) |

## 5. Ejercicio 3: préstamos de renta particular

### Problema

El flujo es síncrono. El proxy responde 502, pero `admwr` sigue procesando. El cliente reintenta y se desembolsa dos veces.

### Arquitectura propuesta

```mermaid
flowchart TD
    C[Cliente de Renta Particular] -->|Solicita préstamo| PX[Proxy]
    PX --> F[Zona Segura frontend<br/>Cloud Run]
    F -->|POST + Idempotency-Key<br/>202 + operationId, polling| B[Backend Node<br/>Cloud Run]
    B -->|tx: solicitud + outbox| M[(MongoDB portal-db)]
    B --> SM[Secret Manager]
    S1[Cloud Scheduler] --> P[Publicador del outbox<br/>Cloud Run job]
    P -->|lee eventos pendientes| M
    P -->|encola, deduplicado| Q[Cloud Tasks]
    Q -->|HTTP + OIDC| W[Worker<br/>Cloud Run + circuit breaker]
    W -->|COMPLETED / FAILED / UNKNOWN| M
    W --> L[Cloud Logging + Monitoring]
    S2[Cloud Scheduler] --> J[Conciliador<br/>Cloud Run job]
    J -->|resuelve UNKNOWN o MANUAL_REVIEW| M
    subgraph VCE[IS-VCE, red privada / VPN]
        A[admwr-api INARI]
        DB[(SQL Server Tauro<br/>requestId único)]
        U[ultimus-api]
        AD[ADMWR .NET forms]
    end
    W -->|desembolso con requestId| A
    J -->|consulta por requestId| A
    A -->|guarda / consulta| DB
    A -->|incidente de pago| U
    U --> EXT[Ultimus / Exactus y SFTP bancos]
    O[Equipo de Operaciones] -->|consulta y revisión manual| AD
```

### Estados del préstamo

```mermaid
stateDiagram-v2
    PENDING --> PROCESSING: worker toma la solicitud
    PROCESSING --> COMPLETED: admwr confirma
    PROCESSING --> FAILED: admwr rechaza
    PROCESSING --> UNKNOWN: timeout / 502
    UNKNOWN --> COMPLETED: existe desembolso
    UNKNOWN --> FAILED: no existe
    UNKNOWN --> MANUAL_REVIEW: intentos agotados
```

### Flujo

1. El frontend genera una clave de idempotencia por operación.
2. El backend valida identidad, permisos y datos.
3. En una transacción guarda la solicitud y el evento outbox.
4. Responde `202 Accepted` con el identificador de operación.
5. El publicador envía los eventos pendientes a Cloud Tasks.
6. El worker llama a `admwr` con un `requestId` estable.
7. El cliente consulta el estado.

### Control de duplicados

- Índice único por clave de idempotencia en MongoDB.
- Índice único parcial: un solo préstamo en curso por póliza.
- Restricción única de `requestId` en SQL Server, aplicada antes de desembolsar.
- El worker cambia el estado de forma atómica antes de ejecutar.

### Estados

| Estado | Significado |
|---|---|
| PENDING | Registrada |
| PROCESSING | En ejecución |
| COMPLETED | Desembolso confirmado |
| FAILED | Rechazo confirmado, sin desembolso |
| UNKNOWN | Timeout o 502; se debe consultar |
| MANUAL_REVIEW | No se pudo conciliar |

`UNKNOWN` y `MANUAL_REVIEW` siguen contando como préstamo en curso.

### Resiliencia, seguridad y costo

- Reintentos con backoff y límite; antes de reintentar se consulta el resultado en `admwr`.
- Concurrencia limitada en Cloud Tasks y circuit breaker hacia INARI.
- Al agotar intentos, la solicitud pasa a revisión manual.
- HTTPS, OIDC entre Cloud Tasks y el worker, red privada hacia INARI y secretos en Secret Manager.
- Correlation ID, métricas y alertas en Cloud Logging y Monitoring.
- Servicios administrados de pago por uso y reutilización de MongoDB.

**Supuestos:** MongoDB funciona como replica set (necesario para transacciones) y `admwr` puede modificarse para aceptar `requestId` y permitir consultar su resultado.

## 6. Decisiones

| Decisión | Motivo | Descartado |
|---|---|---|
| Cloud Tasks | Control de ritmo, concurrencia y reintentos | Kafka (sobredimensionado), Redis (más operación) |
| Plantillas en tablas | Extensibilidad y orden explícito | Reglas fijas en código |
| Respuesta 202 | Desacopla al cliente de la latencia | Flujo síncrono |
| Render (capa gratuita) | Despliegue con Docker y Git, sin tarjeta y dentro del plazo | Cloud Run (requiere facturación activa) |

## 7. Seguridad de las APIs (ejercicios 1 y 2)

- `POST /api/v1/auth/login` en el servicio de endosos emite un JWT con expiración de 1 hora.
- Ambas APIs validan firma y expiración con un secreto configurado por entorno.
- El servicio de rutas valida el token emitido por el de endosos (secreto compartido).
- CORS configurable por variable de entorno; en producción se limita a la URL del frontend.

## 8. Ejecución local

```bash
# Endosos (puerto 3000)
cd endorsement-service
npm install
cp .env.example .env      # completar DATABASE_URL, JWT_SECRET y credenciales de prueba
npm run seed
npm run dev

# Rutas (puerto 8080), con el mismo JWT_SECRET
cd route-service
JWT_SECRET=<mismo valor> go run ./cmd/server

# Frontend (http://localhost:5173)
cd frontend
npm install
npm run dev
```

En desarrollo, el frontend llama a las APIs a través de un proxy de Vite, sin configurar CORS.

| Variable | Servicio | Uso |
|---|---|---|
| `DATABASE_URL` | Endosos | Conexión a PostgreSQL |
| `JWT_SECRET` | Ambos | Firma y validación de tokens |
| `DEMO_USER`, `DEMO_PASSWORD` | Endosos | Acceso de revisión |
| `CORS_ORIGIN` | Endosos | URL del frontend |
| `PORT`, `ALLOWED_ORIGIN` | Rutas | Puerto y origen CORS permitido |
| `VITE_ENDORSEMENT_API_URL`, `VITE_ROUTE_API_URL` | Frontend | URLs de las APIs (solo al compilar para producción) |

Pruebas: `npm test` (endosos) y `go test ./...` (rutas).

### Despliegue en Render

| Servicio | Tipo | Directorio raíz | Variables |
|---|---|---|---|
| API de endosos | Web Service (Docker) | `endorsement-service` | Las de su `.env.example` |
| API de rutas | Web Service (Docker) | `route-service` | `JWT_SECRET`, `ALLOWED_ORIGIN` |
| Frontend | Static Site | `frontend` | `VITE_ENDORSEMENT_API_URL`, `VITE_ROUTE_API_URL` |

- El frontend se compila con `npm ci && npm run build` y publica la carpeta `dist`.
- Los secretos de producción se configuran como variables de entorno en Render y no se guardan en el repositorio.
- `JWT_SECRET` debe ser el mismo en las dos APIs y distinto del de desarrollo.
- En producción, `ALLOWED_ORIGIN` y el CORS de endosos se limitan a la URL del frontend.

## 9. Pruebas

- **Endosos** (`npm test`): traducción del ejemplo respetando orden y valores por defecto, solicitud sin token (401), plantilla inexistente (404), campo obligatorio faltante (422) y formato inválido (400).
- **Rutas** (`go test ./...`):
  - Algoritmo: ejemplo del enunciado, elección de la base más cercana entre varias, rutas de varios saltos, respeto del sentido de las aristas, destino no alcanzable, accidente en una base, empate entre bases y validaciones (sin bases, nodos inexistentes, distancia negativa).
  - Seguridad: token válido, expirado, con firma incorrecta, malformado y con algoritmo `none`.
  - API: respuesta 200 con el ejemplo del enunciado, 401, 404 (`UNREACHABLE`) y 400.

## 10. Avance

- [x] API de endosos y datos iniciales (tablas creadas por el seed; migraciones pendientes para producción)
- [x] API de rutas
- [x] Frontend
- [x] Pruebas unitarias (endosos y rutas)
- [x] Docker y despliegue
- [x] Diagrama en draw.io
- [x] Verificar enlaces y credenciales
