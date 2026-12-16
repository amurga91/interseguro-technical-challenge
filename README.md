# Reto técnico Interseguro

Solución a tres retos: traductor de endosos, rutas óptimas de grúas y rediseño de préstamos de renta particular.

**Autor:** Andrés Marcos Murga Robles

> **Estado:** API de endosos y API de rutas implementadas y probadas en local; frontend, despliegue y diagrama en curso. Actualizar esta sección antes de entregar.

## 1. Entregables

| Recurso | Enlace |
|---|---|
| Frontend | Pendiente |
| API de endosos | Pendiente |
| API de rutas | Pendiente |
| Diagrama de préstamos (draw.io) | Pendiente: `architecture/prestamos-tobe.drawio` |

Las credenciales de revisión se envían por correo y no se guardan en el repositorio.

## 2. Vista general

```mermaid
flowchart LR
    U[Evaluador] --> F[Frontend React]
    F -->|JWT| E[endorsement-service<br/>Node + Hapi]
    F -->|JWT| R[route-service<br/>Go]
    E --> DB[(PostgreSQL)]
```

| Componente | Tecnología | Despliegue previsto |
|---|---|---|
| Frontend | React + Vite | Cloud Run |
| Endosos | Node.js, Hapi, TypeORM | Cloud Run |
| Rutas | Go | Cloud Run |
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
        string endorsement_type
        int version
        boolean active
        string event_description
        json required_inputs
    }
    TEMPLATE_FIELD {
        int id PK
        int template_id FK
        string label
        string source_field
        string default_value
        boolean required
        int position
    }
    TEMPLATE_EVENT {
        int id PK
        int template_id FK
        string description
        int order_event
    }
```

Restricciones: `(product, endorsement_type, version)` único y una sola versión activa por producto y tipo.

### Reglas de transformación

Cada elemento de `dynamicData` sale de una fila de `template_field`, ordenada por `position`:

1. Si hay `source_field` y el dato llegó, se usa ese dato.
2. Si no, se usa `default_value`.
3. Si es obligatorio y no hay ninguno de los dos, se responde `422`.

| Etiqueta | Campo origen | Valor por defecto |
|---|---|---|
| ProductosVida | producto | |
| NombreUsuario | usuario | |
| NumeroPolizaEndoso | policyNumber | |
| TipoEndosoPol | | Endoso Simple |
| ResponsableAtencion | | SAC |
| EndososSimplesSACRumbo | | TES008 |
| FechaEfectiva | fechaEfectiva | |

La estructura externa del core (`productEntity`, `riskUnitEntities`, etc.) está en el mapper. Los campos, valores, orden y eventos están en la base de datos.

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
flowchart LR
    C[Cliente] --> F[Zona Segura]
    F -->|Idempotency-Key| B[Backend Node<br/>Cloud Run]
    B -->|solicitud + outbox| M[(MongoDB<br/>portal-db)]
    P[Publicador programado] --> M
    P --> Q[Cloud Tasks]
    Q --> W[Worker<br/>Cloud Run]
    W -->|requestId| A[admwr-api<br/>INARI]
    A --> S[(SQL Server<br/>requestId único)]
    W --> M
    J[Conciliador programado] --> M
    J --> A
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
```

| Variable | Servicio | Uso |
|---|---|---|
| `DATABASE_URL` | Endosos | Conexión a PostgreSQL |
| `JWT_SECRET` | Ambos | Firma y validación de tokens |
| `DEMO_USER`, `DEMO_PASSWORD` | Endosos | Acceso de revisión |
| `CORS_ORIGIN` | Endosos | URL del frontend |
| `PORT`, `ALLOWED_ORIGIN` | Rutas | Puerto y origen CORS permitido |

Pruebas: `npm test` (endosos) y `go test ./...` (rutas).

## 9. Pruebas previstas

- **Endosos:** ejemplo completo, orden, valores por defecto, plantilla inexistente y campo faltante.
- **Rutas:** ruta directa, con nodos intermedios, varias bases, destino inalcanzable y distancia negativa.
- **Seguridad:** solicitud sin token o con token vencido.

## 10. Plan de desarrollo

- [x] API de endosos, migraciones y datos iniciales
- [x] API de rutas
- [ ] Frontend
- [x] Pruebas unitarias (endosos y rutas)
- [ ] Docker y despliegue
- [ ] Diagrama en draw.io
- [ ] Verificar enlaces y credenciales
