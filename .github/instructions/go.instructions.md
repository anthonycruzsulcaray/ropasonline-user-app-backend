---
applyTo: "**/*.go"
---

# Reglas para Go

- Usa `gofmt` y sigue las convenciones idiomáticas de Go.
- Usa `context.Context` como primer argumento en operaciones que puedan bloquear
  o depender de una petición.
- Devuelve errores con contexto usando `%w` cuando deban conservar su identidad;
  compruébalos con `errors.Is` o `errors.As`.
- Mantén el dominio independiente de HTTP, bases de datos y librerías externas.
- Define interfaces junto al código que las consume y evita interfaces
  innecesariamente amplias.
- Protege el estado compartido y comprueba la cancelación del contexto en
  operaciones de infraestructura.
- No ignores errores salvo que sea deliberado y seguro.
- Coloca los archivos de pruebas en la carpeta `test/` de la raíz del módulo;
  usa el sufijo `_test.go` y comprueba que `go test ./...` los descubra.
- Escribe pruebas de tabla para validaciones con varios casos y usa `t.Fatal`
  o `t.Errorf` con mensajes que indiquen la expectativa.

## Convenciones

- Escribe el código en inglés y usa nombres descriptivos para paquetes,
  variables, parámetros, funciones, métodos, tipos e interfaces. Mantén los
  nombres de paquetes breves, claros y en minúsculas; evita abreviaciones
  ambiguas.
- Sigue las convenciones de nombres de Go: usa `MixedCaps` para identificadores
  exportados y `mixedCaps` para los no exportados. Los nombres booleanos deben
  expresar una condición, por ejemplo `isActive`, `hasPermission` o `canEdit`.
- Conserva `snake_case` en los campos JSON propios de solicitudes y respuestas
  HTTP, y mapea esos nombres en los DTO sin cambiar las convenciones idiomáticas
  de los identificadores Go.
- Ordena las operaciones de forma legible: valida y mapea entradas, ejecuta el
  caso de uso, realiza la persistencia o integración en su adaptador y traduce
  el resultado en el límite correspondiente. Adapta el orden a la
  responsabilidad de cada capa; no lo fuerces donde no encaje.
- Escribe en español los textos descriptivos de las pruebas, incluidos los
  nombres de subpruebas; conserva en inglés los nombres técnicos del código.
- Mantén funciones pequeñas y responsabilidades claras. Evita código muerto,
  comentarios obvios, duplicaciones innecesarias, abstracciones prematuras y
  dependencias que no sean necesarias para el requisito.
- Mantén los cambios acotados al requisito y actualiza las pruebas y la
  documentación directamente relacionadas.
