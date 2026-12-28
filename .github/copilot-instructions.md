# Instrucciones para GitHub Copilot

## Propósito

Este repositorio implementa el backend de Ropasonline User App en Go. Mantén
los contratos HTTP, los casos de uso y las integraciones dentro de la
responsabilidad del backend.

## Arquitectura obligatoria

El proyecto usa arquitectura limpia con estas capas:

- `internal/domain`: entidades, objetos de valor, errores y reglas de negocio.
  No depende de HTTP, almacenamiento, frameworks ni otras capas.
- `internal/application`: casos de uso y puertos que estos necesitan. Puede
  depender del dominio, pero no de detalles de transporte o infraestructura.
- `internal/transport`: adaptadores de entrada, como HTTP. Valida y traduce
  contratos de transporte, y delega el trabajo a casos de uso.
- `internal/infrastructure`: adaptadores de salida, como persistencia e
  integraciones externas. Implementa los puertos definidos por la aplicación.
- `cmd/api`: punto de entrada y composición de dependencias. Conecta casos de
  uso, adaptadores y configuración; no contiene reglas de negocio.

La dirección de dependencias apunta hacia el dominio:
`transport` e `infrastructure` → `application` → `domain`. No introduzcas capas
paralelas ni hagas que el dominio o la aplicación dependan de HTTP, bases de
datos, frameworks o proveedores externos. Los handlers delegan el trabajo a
casos de uso; las implementaciones concretas se conectan en `cmd/api`.

Organiza el código por responsabilidad y funcionalidad dentro de las capas
existentes. No crees una capa nueva para resolver un detalle de organización.
Define los puertos junto al código de aplicación que los consume. Mantén las
interfaces pequeñas y enfocadas.

Los contratos HTTP pertenecen a transporte: define tipos de solicitud y
respuesta en `internal/transport/http/dto/`, no declares cuerpos JSON inline ni
expongas entidades de dominio como contratos HTTP. Valida los datos en tiempo
de ejecución; los tipos de Go no sustituyen la validación.

Los tipos propios de persistencia, como filas y parámetros de consultas,
pertenecen a infraestructura y no deben filtrarse a los contratos de dominio o
aplicación. Los repositorios implementan los puertos y mapean entre los tipos
de persistencia y los tipos internos. Mantén las consultas SQL y su ejecución
en el adaptador de persistencia, no en dominio, aplicación ni handlers.

## Controladores y validación HTTP

- Agrupa rutas relacionadas por recurso en el adaptador HTTP y delega cada
  operación a su caso de uso.
- Usa `snake_case` para nombres de campos de solicitudes y respuestas HTTP
  propios, y conserva nombres idiomáticos de Go para los identificadores
  internos. Mapea los nombres en el límite HTTP y respeta los contratos externos.
- Valida en tiempo de ejecución todas las entradas HTTP utilizadas: ruta,
  consulta, cuerpo, tipos, campos obligatorios, valores no vacíos, formatos y
  límites aplicables.
- Exige el formato UUID solamente cuando el contrato del endpoint lo requiera;
  no lo supongas por el nombre del campo.
- Reutiliza los mecanismos de validación existentes. Responde con un estado
  HTTP apropiado ante entradas inválidas y cubre los casos válidos e inválidos
  con pruebas.
- Mantén las reglas de negocio en el dominio, no en los handlers.
- Redacta en español los mensajes de validación, errores controlados y logs
  definidos por la aplicación. Conserva sin alterar los identificadores
  técnicos necesarios para diagnosticar y cumplir los contratos.

## Persistencia e integraciones

- Mantén los adaptadores de persistencia bajo
  `internal/infrastructure/` y agrúpalos por tecnología o recurso cuando el
  proyecto incorpore persistencia real.
- Si se incorpora PostgreSQL, ubica sus tipos específicos de persistencia y
  ejecución de consultas en el adaptador PostgreSQL. No declares ni ejecutes
  SQL desde handlers, casos de uso o contratos de dominio.
- Usa consultas parametrizadas para todos los valores dinámicos.
- El repositorio de infraestructura arma parámetros y mapea resultados; no
  expongas filas, clientes ni errores específicos del driver a capas internas.
- Conserva los límites de atomicidad y usa la misma conexión o transacción
  durante toda operación transaccional.
- No agregues una base de datos, proveedor ni dependencia hasta que un requisito
  lo necesite.

## Convenciones de Go

- Escribe código en inglés: nombres de paquetes, variables, funciones, tipos,
  métodos, interfaces y constantes.
- Usa nombres de paquetes breves, claros y en minúsculas; evita abreviaciones
  ambiguas.
- Sigue las convenciones idiomáticas de Go y formatea los archivos con
  `gofmt`.
- Mantén funciones pequeñas, con una responsabilidad clara, y evita código
  muerto, comentarios obvios y duplicaciones innecesarias.
- Usa `context.Context` como primer argumento en operaciones que puedan
  bloquear o dependan de una petición. Propaga la cancelación a los adaptadores.
- Devuelve errores explícitamente. Añade contexto con `%w` cuando debas
  conservar la identidad del error y compruébala con `errors.Is` o `errors.As`.
  No ignores errores ni uses fallbacks silenciosos.
- Define interfaces junto al código que las consume y evita interfaces
  innecesariamente amplias. Resuelve las implementaciones concretas en
  infraestructura o en el punto de composición.
- Protege el estado compartido y comprueba la cancelación del contexto en
  operaciones de infraestructura.
- Usa nombres descriptivos. Los nombres de booleanos deben expresar una
  condición, por ejemplo `isActive`, `hasPermission` o `canEdit`.
- Prefiere tipos y contratos explícitos; evita `any`, conversiones innecesarias
  y lógica condicional compleja cuando una solución clara sea suficiente.
- Escribe en español los textos descriptivos de las pruebas; conserva en inglés
  los identificadores técnicos del código.
- Coloca los archivos de pruebas en la carpeta `test/` de la raíz del módulo,
  usa el sufijo `_test.go` y comprueba que `go test ./...` los descubra.

## Configuración de entorno

- Lee variables de entorno en `internal/infrastructure/config/` y valida sus
  valores durante la carga de configuración.
- El resto de los componentes debe consumir la configuración recibida por
  inyección; evita leer `os.Getenv` fuera del paquete de configuración, salvo
  que exista una necesidad específica de arranque.
- Documenta las variables nuevas o modificadas en el `README.md` y actualiza
  las pruebas de configuración que correspondan.
- No incluyas secretos en código, documentación, pruebas ni logs.

## Buenas prácticas de desarrollo backend

- Aplica Clean Code: usa nombres precisos, responsabilidades claras, control de
  flujo simple y evita duplicaciones innecesarias.
- Aplica SOLID cuando aporte claridad y mantenibilidad:
  - **Responsabilidad única:** cada componente tiene una razón principal para
    cambiar.
  - **Abierto/cerrado:** extiende el comportamiento mediante contratos cuando
    sea adecuado, sin introducir abstracciones prematuras.
  - **Sustitución de Liskov:** las implementaciones cumplen el contrato de sus
    interfaces sin precondiciones inesperadas.
  - **Segregación de interfaces:** prefiere contratos pequeños y enfocados.
  - **Inversión de dependencias:** las capas interiores dependen de
    abstracciones y la composición conecta sus implementaciones.
- Ordena las operaciones de forma legible: valida y mapea entradas, ejecuta el
  caso de uso, realiza la persistencia o integración en su adaptador y traduce
  el resultado en el límite correspondiente. Adapta el orden a la
  responsabilidad de cada capa; no lo fuerces donde no encaje.
- Maneja los errores en la capa responsable. Traduce errores técnicos a errores
  de aplicación o respuestas HTTP únicamente en el límite correspondiente.
- Optimiza legibilidad y mantenibilidad antes que concisión. Extrae funciones
  o abstracciones solo cuando reduzcan complejidad real.
- Mantén los cambios acotados al requisito. No elimines ni reemplaces archivos
  o recursos ajenos a la tarea.
- Actualiza las pruebas y documentación directamente relacionadas con el
  cambio.

## Seguridad

- Valida entradas en los límites y define límites superiores para cargas,
  colecciones o consultas que puedan producir trabajo o escrituras grandes.
- Usa consultas parametrizadas; nunca construyas SQL concatenando entradas.
- No registres secretos ni datos sensibles. Conserva los datos técnicos
  necesarios para diagnosticar errores sin exponer credenciales o datos
  personales.
- Gestiona el cierre ordenado del servidor y de las conexiones durante el
  apagado.
- Si se incorpora un pool de conexiones, configúralo considerando los límites
  de la base de datos y el número de instancias de la API.

## Flujo de trabajo y verificación

Sigue estos pasos:

1. Lee el `README.md`, estas instrucciones, las instrucciones aplicables de
   `.github/instructions/` y el código relacionado antes de proponer cambios.
2. Identifica la capa responsable y respeta la dirección de dependencias.
3. Implementa el cambio más acotado que resuelva el requisito y añade o actualiza
   pruebas enfocadas para el comportamiento nuevo o corregido.
4. Ejecuta las validaciones pertinentes:
   - `gofmt` para los archivos Go modificados.
   - `go test ./...` para validar las pruebas.
   - `go vet ./...` para el análisis estático.
   - `go build ./...` cuando el cambio afecte compilación, wiring o estructura.
5. Antes de finalizar, revisa contratos públicos, dependencias entre capas,
   errores, pruebas y comportamiento existente. Informa cualquier validación
   que falle; no la omitas ni la presentes como exitosa.

Las validaciones locales no requieren confirmación. No agregues herramientas ni
dependencias para reemplazar validaciones que ya ofrece Go.
