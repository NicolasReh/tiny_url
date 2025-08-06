# TinyURL Service

Un servicio simple de acortador de URLs desarrollado en Go usando el framework Fiber, con Redis como caché y PostgreSQL para persistencia.

## Características

- ✅ Acortamiento de URLs largas a formato `https://me.li/XXYYZZ`
- ✅ Redirección desde URLs cortas a URLs originales
- ✅ Caché con Redis para alta performance
- ✅ Persistencia con PostgreSQL
- ✅ API REST con Fiber
- ✅ Dockerizado completamente
- ✅ Contador de clicks
- ✅ Estadísticas de URLs

## Estructura del Proyecto

```
tiny_url/
├── config/          # Configuración de la aplicación
├── database/        # Conexiones a PostgreSQL y Redis
├── handlers/        # Controladores HTTP
├── models/          # Modelos de datos
├── utils/           # Utilidades (generador de códigos)
├── docker-compose.yml
├── Dockerfile
├── Makefile
├── main.go
└── README.md
```

## Instalación y Configuración

### Prerrequisitos

- Go 1.21+
- Docker y Docker Compose
- Make (opcional)

### Variables de Entorno

Copia el archivo `.env.example` a `.env` y ajusta las variables según tu entorno:

```bash
cp .env.example .env
```

### Desarrollo Local

```bash
# Usando Makefile
make dev

# O manualmente
docker-compose up -d postgres redis
go mod tidy
go run main.go
```

### Despliegue con Docker

```bash
# Levantar todos los servicios
make docker-up

# O manualmente
docker-compose up -d
```

## API Endpoints

### 1. Acortar URL

**POST** `/api/v1/shorten`

```bash
curl -X POST http://localhost:3000/api/v1/shorten \
  -H "Content-Type: application/json" \
  -d '{"url": "https://www.example.com/very/long/url"}'
```

**Respuesta:**
```json
{
  "short_url": "https://me.li/aBc123",
  "original_url": "https://www.example.com/very/long/url",
  "short_code": "aBc123"
}
```

### 2. Redirección

**GET** `/:code`

```bash
curl -L http://localhost:3000/aBc123
```

Redirige automáticamente a la URL original.

### 3. Estadísticas

**GET** `/api/v1/stats/:code`

```bash
curl http://localhost:3000/api/v1/stats/aBc123
```

**Respuesta:**
```json
{
  "short_code": "aBc123",
  "original_url": "https://www.example.com/very/long/url",
  "created_at": "2024-01-15T10:30:00Z",
  "clicks": 42
}
```

### 4. Salud del Servicio

**GET** `/health`

```bash
curl http://localhost:3000/health
```

**Respuesta:**
```json
{
  "status": "ok",
  "service": "TinyURL"
}
```

## Comandos Make

```bash
make help          # Mostrar ayuda
make dev           # Desarrollo local
make build         # Compilar aplicación
make docker-up     # Levantar servicios Docker
make docker-down   # Detener servicios Docker
make test          # Ejecutar tests
make clean         # Limpiar archivos generados
make logs          # Ver logs de servicios
```

## Arquitectura

### Flujo de Acortamiento
1. Cliente envía URL larga via POST
2. Se valida la URL
3. Se genera código corto único (6 caracteres)
4. Se guarda en PostgreSQL
5. Se cachea en Redis (24h TTL)
6. Se retorna URL corta

### Flujo de Redirección
1. Cliente accede a URL corta
2. Se busca en caché Redis
3. Si no está en caché, se busca en PostgreSQL
4. Se actualiza caché para futuros accesos
5. Se incrementa contador de clicks (async)
6. Se redirige a URL original

## Base de Datos

### PostgreSQL Schema

```sql
CREATE TABLE urls (
    id SERIAL PRIMARY KEY,
    short_code VARCHAR(6) NOT NULL UNIQUE,
    original_url TEXT NOT NULL,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    clicks INTEGER DEFAULT 0
);
```

### Redis Cache

- **Key:** `short_code`
- **Value:** JSON del objeto URL
- **TTL:** 24 horas

## Configuración Docker

### Servicios

- **PostgreSQL:** Puerto 5432
- **Redis:** Puerto 6379  
- **App:** Puerto 3000

### Volúmenes Persistentes

- `postgres_data`: Datos de PostgreSQL
- `redis_data`: Datos de Redis

## Desarrollo

### Agregar Nueva Funcionalidad

1. Definir modelo en `models/`
2. Implementar lógica de base de datos en `database/`
3. Crear handler en `handlers/`
4. Agregar ruta en `main.go`

### Testing

```bash
make test
```

## Monitoreo

### Logs

```bash
# Ver logs de todos los servicios
make logs

# Ver logs específicos
docker-compose logs -f app
docker-compose logs -f postgres
docker-compose logs -f redis
```

### Métricas

- Endpoint `/health` para health checks
- Estadísticas de clicks por URL
- Logs estructurados con Fiber logger

## Licencia

MIT License