# ropasonline-user-app-backend

API REST de autenticación para la tienda en línea, integrada con Amazon Cognito y MySQL.

## Requisitos

- Go 1.23 o posterior.
- Un User Pool de Cognito con inicio de sesión por correo y verificación de correo habilitada.
- El User Pool debe permitir nombres de usuario personalizados y el correo como alias, ya que el UUID local se usa como nombre de usuario en Cognito.
- Un App Client que habilite el flujo `USER_PASSWORD_AUTH`. Si el App Client tiene un secreto, configúralo en `COGNITO_CLIENT_SECRET`.
- Una base de datos MySQL con la tabla `users` creada usando `migration/001-users`.
- Credenciales AWS disponibles mediante el proveedor estándar del SDK (por ejemplo, un rol IAM en EC2). Para crear cuentas, confirmar cuentas e iniciar sesión, el App Client debe permitir esas operaciones en el User Pool.
- El rol AWS también debe permitir `cognito-idp:AdminGetUser` y `cognito-idp:AdminDeleteUser` para comprobar correos y compensar un registro si falla la escritura en MySQL.

Cognito envía el código de confirmación de correo con la longitud definida por el propio servicio; la aplicación no genera ni modifica ese código.

## Configuración y ejecución

Copia `.env.example` a `.env` y completa `AWS_REGION`, `COGNITO_CLIENT_ID`, `COGNITO_USER_POOL_ID` y `MYSQL_DSN`. `COGNITO_CLIENT_SECRET` es opcional; déjalo vacío para un App Client sin secreto. La aplicación busca `.env` en el directorio actual y sus directorios padres; las variables de entorno ya definidas y no vacías tienen prioridad. No guardes `.env` en Git.

```powershell
go mod tidy
go run ./cmd/api
```

En producción, suministra estas variables mediante el entorno y credenciales AWS de ejecución; no se requieren claves AWS estáticas en el archivo `.env`.

## Endpoints

- `POST /api/auth/register` — cuerpo: `{"email":"usuario@ejemplo.com","password":"..."}`. Comprueba el correo en MySQL y Cognito, crea la identidad en Cognito usando el UUID generado por el backend como nombre de usuario y luego guarda el usuario en MySQL. MySQL genera automáticamente el `id` numérico; el `uuid` es distinto y se usa como nombre de usuario en Cognito. La respuesta indica `confirmation_required`. La contraseña solo se envía a Cognito y no se almacena en MySQL.
- `POST /api/auth/confirm` — cuerpo: `{"email":"usuario@ejemplo.com","code":"..."}`. Confirma la cuenta con el código que envió Cognito.
- `POST /api/auth/resend-confirmation` — cuerpo: `{"email":"usuario@ejemplo.com"}`. Reenvía el código a una cuenta pendiente de confirmación. La respuesta puede incluir el canal y destino enmascarado que informa Cognito.
- `POST /api/auth/login` — cuerpo: `{"email":"usuario@ejemplo.com","password":"..."}`. Devuelve los tokens de Cognito (`access_token`, `id_token`, `refresh_token`, `token_type`, `expires_in`).
- `GET /ping` — estado básico del proceso.

La confirmación no devuelve tokens: Cognito entrega los tokens al iniciar sesión después de confirmar la cuenta. Las contraseñas y códigos se transmiten únicamente en el cuerpo JSON y no se devuelven en las respuestas. MySQL y Cognito no comparten una transacción: si Cognito crea la cuenta pero falla la escritura en MySQL, la aplicación intenta borrar la cuenta de Cognito; si esa compensación falla, devuelve un error de inconsistencia para su reconciliación.

Ejecuta las pruebas con `go test ./...`.
