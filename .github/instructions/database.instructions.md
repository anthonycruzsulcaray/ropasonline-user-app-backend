---
applyTo: "**/*.sql"
---

# Reglas de base de datos

- Conserva las definiciones del esquema inicial en `migration/schema.sql`.
- Aloja todas las migraciones de cambio de PostgreSQL en la carpeta raíz
  `migration/`.
- Usa nombres correlativos y descriptivos para las migraciones, por ejemplo
  `001_user.sql`.
- Diseña las migraciones para poder ejecutarse de forma segura una sola vez;
  no las vuelvas a editar después de haber sido aplicadas en un entorno.
- Mantén las migraciones fuera de `internal/` y `cmd/`.
