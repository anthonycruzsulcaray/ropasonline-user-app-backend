# Ropasonline User App Backend

Backend en Go con Gin para registrar usuarios y compras de prendas en PostgreSQL.

## Requisitos

- Go 1.24 o superior.
- PostgreSQL local y las herramientas `createdb` y `psql`.

## Configuración y ejecución

1. Crea una base de datos vacía usando un usuario con permisos:

   ```powershell
   createdb -U postgres ropasonline
   ```

2. Ejecuta el esquema inicial:

   ```powershell
   psql -U postgres -d ropasonline -v ON_ERROR_STOP=1 -f internal\infrastructure\postgres\schema.sql
   ```

   Para una base existente, aplica primero las migraciones pendientes desde
   la carpeta raíz `migration/`:

   ```powershell
   psql -U postgres -d ropasonline -v ON_ERROR_STOP=1 -f migration\001_uuid_identifiers.sql
   ```

3. Copia `.env.example` a `.env` y configura tus credenciales locales:

   ```powershell
   Copy-Item .env.example .env
   ```

4. Desde la raíz del proyecto ejecuta:

   ```powershell
   go run ./cmd/api
   ```

El servidor escucha en todas las interfaces en el puerto `8080` por defecto. Las
conexiones a PostgreSQL se abren al ejecutar la primera operación en cada base.
El esquema se aplica manualmente y el script
inicial no sustituye las migraciones. Las migraciones futuras deben alojarse
en la carpeta raíz `migration/` y aplicarse en orden antes de iniciar la API.

| Variable | Descripción |
| --- | --- |
| `PORT` | Puerto HTTP, predeterminado `8080`. |
| `DB_HOST` | Host PostgreSQL, por ejemplo `localhost`. |
| `DB_PORT` | Puerto PostgreSQL, normalmente `5432`. |
| `TEST_DB_NAME` | Nombre de una base de datos independiente, utilizada únicamente por las pruebas de integración. |
| `DB_USER` | Usuario de la base de datos. |
| `DB_PASSWORD` | Contraseña de la base de datos; puede quedar vacía si el servidor permite ese método de autenticación. |
| `DB_SSLMODE` | `disable`, `require`, `verify-ca` o `verify-full`. El ejemplo desactiva TLS solo para desarrollo local. |
| `DB_MAX_OPEN_CONNS` | Máximo de conexiones de esta instancia, entre 1 y 100. Ajustar considerando el límite de PostgreSQL y el número de instancias. |

Todas las variables `DB_*` salvo `DB_PASSWORD` son obligatorias. `TEST_DB_NAME`
solo es obligatoria para las pruebas de integración. Las
variables ya definidas en el entorno tienen prioridad sobre `.env`. No
compartas ni subas `.env`; el archivo está excluido por Git. En un entorno
remoto usa TLS apropiado y gestiona las credenciales de forma segura.

La aplicación busca hacia arriba el `go.mod` más cercano y carga únicamente el
`.env` de ese directorio. Por ejemplo, también puedes ejecutar `go run main.go`
desde `cmd\api`. Si no encuentra `go.mod` o el archivo `.env`, utiliza las
variables del entorno.

Los usuarios y compras creados se guardan en PostgreSQL.
Los identificadores de usuarios y compras son UUID y se generan en formato
texto UUID con guiones.

Ambos repositorios utilizan la base `ropasonline`, definida en la
constante `DBRopasOnline` de `internal/infrastructure/constants`. La variable
anterior `DB_NAME` ya no selecciona la base de la API.
Cada repositorio solicita la conexión indicando el nombre de la base; el
administrador abre y reutiliza un pool por nombre. Un futuro repositorio de
logs podrá solicitar otra base sin cambiar `main.go`. Los pools se cierran al
apagar la aplicación; `DB_MAX_OPEN_CONNS` se aplica a cada uno. La base
seleccionada debe contener las tablas requeridas por el repositorio; las
operaciones de compras y usuarios relacionadas deben usar la misma base de
datos. No se implementa registro de logs en otra base de datos.

## API

- `GET /healthz`: estado del proceso; no comprueba PostgreSQL.
- `POST /users`: crea un usuario con `{"name":"Ana","email":"ana@example.com"}`.
- `GET /users/{user_uuid}`: consulta un usuario.
- `POST /users/{user_uuid}/purchases`: registra una compra para un usuario existente.
- `GET /users/{user_uuid}/purchases`: lista compras, ordenadas por fecha de creación
  descendente y, en caso de empate, por identificador descendente.
- `GET /users/{user_uuid}/purchases/{purchase_uuid}`: consulta una compra.
- `PUT /users/{user_uuid}/purchases/{purchase_uuid}`: reemplaza completamente la
  moneda y las prendas de la compra, conservando su fecha de creación.
- `DELETE /users/{user_uuid}/purchases/{purchase_uuid}`: elimina la compra y sus
  prendas; responde `204` sin cuerpo.

Ejemplo de cuerpo para `POST` y `PUT`:

```json
{
  "currency": "PEN",
  "items": [
    {"name": "Camisa", "size": "M", "color": "Azul", "quantity": 2, "unit_price_minor": 4500},
    {"name": "Pantalón", "size": "L", "color": "Negro", "quantity": 1, "unit_price_minor": 8000}
  ]
}
```

`unit_price_minor` es un entero en la unidad monetaria menor; por ejemplo, 4500
centavos equivalen a 45,00 en una moneda con dos decimales. `currency` debe
contener tres letras ASCII mayúsculas; no se verifica contra una lista de monedas.
La respuesta contiene `uuid`, `user_uuid`, `currency`, `items`, `total_minor`
(suma de cantidad por precio unitario) y `created_at` en UTC. Las prendas se
devuelven en el orden enviado.

Cada compra admite de 1 a 100 prendas; nombre, talla y color son obligatorios
y admiten como máximo 200, 50 y 50 caracteres respectivamente. La cantidad
de cada prenda debe estar entre 1 y 10000 y su precio entre 0 y 1000000000
unidades menores. El cuerpo JSON admite hasta 1 MiB. Entradas inválidas devuelven
`400`; un usuario inexistente al crear, o una compra inexistente o perteneciente
a otro usuario, devuelve `404`.

El listado admite `limit` (1–100, predeterminado 20) y `offset` (0–10000,
predeterminado 0), por ejemplo `?limit=20&offset=0`. Un usuario sin compras,
incluso si no existe, obtiene `[]`.

**Seguridad:** esta API todavía no implementa autenticación ni autorización.
Cualquier cliente con acceso puede crear usuarios y consultar o modificar
compras de cualquier usuario. No la expongas en una red no confiable ni la uses
con datos reales hasta implementar controles de acceso. El identificador de
usuario no verifica la identidad. El CRUD registra compras; no procesa pagos ni
controla inventario.

## Arquitectura

`internal/domain` contiene reglas de negocio, `internal/application` los casos
de uso y sus puertos, `internal/transport/http` los contratos HTTP y las rutas Gin, y
`internal/infrastructure` contiene la configuración de entorno y los adaptadores
de persistencia, incluido PostgreSQL. `cmd/api` compone las dependencias.

## Validar

```powershell
go test ./...
go vet ./...
go build ./...
```

`go test ./...` incluye pruebas reales de PostgreSQL. Configura primero
`TEST_DB_NAME` en `.env` con una base de datos de pruebas independiente y un
usuario con permisos para crear y
eliminar esquemas. La prueba crea un esquema temporal independiente y lo
elimina al finalizar.
