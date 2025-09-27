# API de Feriados

API REST para consultar feriados de Chile con filtros por tipo, fecha y soporte para JSON/XML.

## Características

- Consulta de feriados con filtros opcionales
- Filtros por tipo (Civil, Religioso, etc.)
- Filtros por rango de fechas
- Estadísticas de feriados
- Endpoint de health check
- Soporte para JSON y XML
- Documentación Swagger completa

## Endpoints Disponibles

### Feriados
- `GET /api/v1/feriados` - Obtener lista de feriados
- `GET /api/v1/feriados/tipos` - Obtener tipos de feriados disponibles
- `GET /api/v1/feriados/estadisticas` - Obtener estadísticas

### Health Check
- `GET /api/v1/health` - Verificar estado del servicio

## Parámetros de Filtro

### GET /api/v1/feriados

| Parámetro | Tipo | Descripción | Ejemplo |
|-----------|------|-------------|---------|
| `tipo` | string | Tipo de feriado | `Civil`, `Religioso` |
| `fecha_inicio` | string | Fecha de inicio (YYYY-MM-DD) | `2024-01-01` |
| `fecha_fin` | string | Fecha de fin (YYYY-MM-DD) | `2024-12-31` |

### Ejemplos de Uso

```bash
# Obtener todos los feriados
curl -X GET "http://localhost:8080/api/v1/feriados"

# Filtrar por tipo Civil
curl -X GET "http://localhost:8080/api/v1/feriados?tipo=Civil"

# Filtrar por rango de fechas
curl -X GET "http://localhost:8080/api/v1/feriados?fecha_inicio=2024-01-01&fecha_fin=2024-06-30"

# Obtener en formato XML
curl -X GET "http://localhost:8080/api/v1/feriados" -H "Accept: application/xml"

# Obtener tipos disponibles
curl -X GET "http://localhost:8080/api/v1/feriados/tipos"

# Obtener estadísticas
curl -X GET "http://localhost:8080/api/v1/feriados/estadisticas"

# Health check
curl -X GET "http://localhost:8080/api/v1/health"
```

## Documentación Swagger

La documentación completa de la API está disponible en Swagger:

1. **Iniciar el servidor:**
   ```bash
   go run main.go
   ```

2. **Acceder a la documentación:**
   - URL: `http://localhost:8080/swagger/index.html`
   - JSON: `http://localhost:8080/swagger/doc.json`
   - YAML: `http://localhost:8080/swagger/swagger.yaml`

## Instalación y Ejecución

### Prerrequisitos
- Go 1.21 o superior
- Acceso a internet (para cargar datos iniciales)

### Pasos

1. **Clonar el repositorio:**
   ```bash
   git clone <repository-url>
   cd retoTecnico
   ```

2. **Instalar dependencias:**
   ```bash
   go mod tidy
   ```

3. **Ejecutar la aplicación:**
   ```bash
   go run main.go
   ```

4. **Verificar que funciona:**
   ```bash
   curl http://localhost:8080/api/v1/health
   ```

## Estructura del Proyecto

```
├── main.go                          # Punto de entrada
├── internal/
│   ├── config/
│   │   └── logger.go               # Configuración de logging
│   ├── handlers/
│   │   ├── feriados_handler.go     # Controladores HTTP
│   │   └── feriados_handler_test.go
│   ├── interfaces/
│   │   └── service.go              # Interfaces del servicio
│   ├── models/
│   │   ├── feriado.go              # Modelos de datos
│   │   └── feriado_test.go
│   ├── services/
│   │   ├── feriados_service.go     # Lógica de negocio
│   │   └── feriados_service_test.go
│   └── storage/
│       └── feriados_storage.go     # Almacenamiento de datos
├── docs/                            # Documentación Swagger generada
│   ├── docs.go
│   ├── swagger.json
│   └── swagger.yaml
├── Dockerfile                       # Imagen Docker
├── docker-compose.yml              # Orquestación Docker
└── README.md                       # Este archivo
```

## Testing

Ejecutar todos los tests:
```bash
go test ./...
```

Ejecutar tests con verbose:
```bash
go test -v ./...
```

## Docker

### Construir imagen:
```bash
docker build -t feriados-service .
```

### Ejecutar con Docker Compose:
```bash
docker-compose up
```

## Respuestas de Ejemplo

### GET /api/v1/feriados
```json
{
  "feriados": [
    {
      "fecha": "2024-01-01",
      "titulo": "Año Nuevo",
      "telefono": "+593 989872938",
      "tipo": "Civil",
      "inalienable": true,
      "extra": "Feriado nacional"
    }
  ],
  "total": 1
}
```

### GET /api/v1/feriados/tipos
```json
{
  "tipos": ["Civil", "Religioso", "Regional"],
  "total": 3
}
```

### GET /api/v1/feriados/estadisticas
```json
{
  "total_feriados": 15,
  "total_tipos": 3,
  "feriados_inalienables": 8,
  "conteo_por_tipo": {
    "Civil": 10,
    "Religioso": 4,
    "Regional": 1
  },
  "tipos_disponibles": ["Civil", "Religioso", "Regional"]
}
```

## Tecnologías Utilizadas

- **Go 1.21** - Lenguaje de programación
- **Gorilla Mux** - Router HTTP
- **Logrus** - Logging estructurado
- **Swagger** - Documentación de API
- **Docker** - Contenedores
- **JSON/XML** - Formatos de respuesta

## Licencia

Apache 2.0

## Contacto

Para soporte o consultas, contactar a: support@swagger.io
