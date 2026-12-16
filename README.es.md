<p align="center">
  <img src="assets/logo.svg" alt="Logo de Rubio-IA" width="140">
</p>

# Rubio-IA

Un acuerdo de trabajo corto para tu agente de código, en unos 490 tokens.

Rubio-IA escribe un bloque pequeño en las instrucciones globales de Claude Code, Cursor, Codex CLI, OpenCode y Gemini CLI: ser directo, verificar antes de afirmar, dimensionar el trabajo, no tocar secretos y usar [noah](https://github.com/dicapower/noah) para la memoria si está instalado. No tiene personaje ni tono propio. Para cambios grandes o de riesgo añade una skill, `sdd-plan`: planificar, aprobar, construir, verificar.

Go, solo biblioteca estándar. Sin red, sin telemetría, sin cgo. Apache-2.0, DICA POWER OÜ. [English](README.md)

## noah y Rubio-IA: qué son y cómo encajan

Dos herramientas pequeñas con trabajos distintos. Funcionan mejor juntas, y cada una funciona sola.

| | noah | Rubio-IA |
|---|---|---|
| Qué es | Una memoria: un cuaderno en tu ordenador donde el agente guarda y busca | Un acuerdo de trabajo: un bloque corto en las instrucciones de tu agente |
| Responde a | "¿Qué decidimos la semana pasada?" | "¿Cómo debo trabajar aquí y cuándo uso mi memoria?" |
| Sin la otra | Funciona. El agente guarda cuando se le ocurre | Funciona. Sus reglas de memoria se ignoran y los planes van a `docs/plans/` |

```mermaid
flowchart LR
  R["Rubio-IA<br/>cómo trabajar<br/>~490 tokens"] -->|reglas| A["Tu agente<br/>Claude Code, Cursor, Codex, OpenCode o Gemini"]
  A <-->|guardar y buscar| N["noah<br/>qué recordar<br/>archivo SQLite local"]
```

Rubio-IA le dice al agente cuándo consultar y qué merece guardarse; noah lo conserva entre sesiones. Ninguna edita los archivos de la otra y ninguna usa la red.

## Inicio rápido (unos 3 minutos)

**1. Instala las dos.** macOS y Linux:

```sh
curl -fsSL https://raw.githubusercontent.com/dicapower/noah/main/install.sh | sh
curl -fsSL https://raw.githubusercontent.com/dicapower/rubio-ia/main/install.sh | sh
```

Windows (PowerShell, sin permisos de administrador):

```powershell
irm https://raw.githubusercontent.com/dicapower/noah/main/install.ps1 | iex
irm https://raw.githubusercontent.com/dicapower/rubio-ia/main/install.ps1 | iex
```

**2. Conecta noah a tu agente.** Claude Code: `claude mcp add noah --scope user -- noah mcp`. Cursor, Codex, OpenCode, Gemini CLI, Windsurf, Copilot: ejecuta `noah setup <agente>` y sigue lo que imprime (nunca edita tu configuración).

**3. Añade el acuerdo de trabajo.** `rubio setup` (responde en el idioma en que escribes) o `rubio setup --lang es-ES` para español de España.

Abre una terminal nueva si no encuentra un comando, reinicia tu agente y comprueba con `noah doctor` y `rubio doctor`. Después, trabaja con normalidad: *"recuerda que usamos Firebase Auth para el login"*. Arrepentirse es seguro: `rubio remove` quita el acuerdo y cada cambio tiene copia de seguridad previa (`rubio restore`).

## Instalación

```sh
curl -fsSL https://raw.githubusercontent.com/dicapower/rubio-ia/main/install.sh | sh
```

Homebrew:

```sh
brew tap dicapower/rubio-ia https://github.com/dicapower/rubio-ia
brew install dicapower/rubio-ia/rubio
```

Windows sin Scoop (PowerShell):

```powershell
irm https://raw.githubusercontent.com/dicapower/rubio-ia/main/install.ps1 | iex
```

Scoop (Windows):

```sh
scoop bucket add rubio https://github.com/dicapower/rubio-ia
scoop install rubio
```

O descarga un archivo de las releases; las sumas están en `SHA256SUMS`.

## Actualizar

Dos pasos, iguales en cualquier sistema:

1. Instala la versión nueva como instalaste la primera: vuelve a ejecutar la línea de `install.sh`, o `brew upgrade rubio`, o `scoop update rubio`. Rubio-IA nunca se actualiza solo ni se conecta a internet.
2. Ejecuta `rubio setup` y reinicia tu agente. Conserva el idioma que elegiste, hace copia de lo que cambia y dice «ya está al día» cuando no hay nada que hacer.

¿No sabes si vas al día? `rubio doctor` compara lo instalado en tu agente con lo que escribiría tu `rubio`, y te avisa de ejecutar `rubio setup` si no coinciden. Los comandos de fase nuevos y los cambios del acuerdo solo llegan a tu agente en el paso 2.

## Uso

```sh
rubio setup --lang es-ES      # auto (por defecto), es-ES o en
rubio doctor                  # qué hay instalado, qué compite con ello y qué carga tu agente en cada petición
rubio setup --dry-run         # muestra los cambios sin hacerlos
rubio remove                  # quita Rubio-IA
rubio restore --list          # cada cambio tiene copia de seguridad previa
rubio restore [ID]            # deshace el último cambio, o el que indiques
```

Reinicia tu agente después de `setup` para que recargue las instrucciones.

## Qué escribe

| Dónde | Qué |
|---|---|
| `~/.claude/CLAUDE.md` | el núcleo, entre marcas `<!-- rubio-ia:core -->`; tu texto no se toca |
| `~/.cursor/rules/rubio-ia.mdc` | el mismo núcleo como regla siempre activa |
| `~/.claude/skills/sdd-*/`, `~/.cursor/skills/sdd-*/`, `~/.agents/skills/sdd-*/` (Codex), `~/.config/opencode/skills/sdd-*/`, `~/.gemini/skills/sdd-*/` | la skill de planificación y sus cinco comandos de fase (omítelos con `--no-skills`) |
| `~/.rubio-ia/backups/` | los ficheros que `rubio` tocó, los últimos diez cambios |

Una skill con el mismo nombre que hayas escrito tú nunca se sobrescribe ni se elimina.

## sdd-plan

Lo pequeño se hace sin más. Lo mediano recibe un plan de cinco líneas como máximo. Lo grande o de riesgo sigue explorar, proponer (aprobarás antes de que se construya nada), especificar y tareas, aplicar, verificar. Los cambios de alto riesgo pasan por una revisión independiente con lista de hallazgos y una sola ronda de corrección como máximo. Las notas van a noah si está disponible; si no, a `docs/plans/<cambio>.md`.

### Comandos por fase

Para ejecutar una fase cada vez, escribe el comando con el nombre del cambio:

| Comando | Fase | Se guarda en noah como |
|---|---|---|
| `/sdd-explore <cambio>` | leer el código, sin editar | `sdd/<cambio>/explore` |
| `/sdd-propose <cambio>` | objetivo, alcance, enfoque y riesgos; espera tu aprobación | `sdd/<cambio>/propose` |
| `/sdd-spec <cambio>` | criterios de aceptación y tareas ordenadas | `sdd/<cambio>/spec` |
| `/sdd-apply <cambio>` | hacer las tareas y marcar cada una | `sdd/<cambio>/spec` |
| `/sdd-verify <cambio>` | comprobar los criterios con evidencia y cerrar | `sdd/<cambio>/verify`, `sdd/<cambio>/summary` |

Cada comando hace su fase, se detiene y nombra el siguiente. Están ocultos al modelo, así que no añaden contexto en las sesiones que no los usan; `sdd-plan` sigue visible para que el agente la elija en cambios grandes.

## Si vienes de Gentle-AI

```sh
rubio doctor
rubio migrate gentle-ai            # muestra el plan, no cambia nada
rubio migrate gentle-ai --yes      # lo aplica, con copia de seguridad
```

Quita los bloques de Gentle-AI de `CLAUDE.md`, desactiva el estilo de salida Gentleman y borra su regla de Cursor. Con `--skills` elimina también las skills, agentes y comandos `sdd-*`; con `--plugins` desactiva el plugin de Engram. Las skills `sdd-*` de Rubio-IA se reconocen por su marca y se conservan. Tus otras skills se conservan. Si las `sdd-*` de Gentle-AI estorbaban, `setup` te avisó de que las omitía: tras migrar, ejecuta `rubio setup` otra vez. `~/.gentle-ai` no se toca; si contiene copias antiguas (pueden ocupar gigas e incluir historial de chats), `doctor` te dice el tamaño y decides tú.

## Límites

- Cinco agentes por ahora: Claude Code, Cursor, Codex CLI, OpenCode y Gemini CLI (el núcleo va en `~/.codex/AGENTS.md`, `~/.config/opencode/AGENTS.md` y `~/.gemini/GEMINI.md`). Windsurf y Copilot aún no.
- No puede obligar a un agente a obedecer. Hace que las instrucciones sean lo bastante cortas para que se lean.
- La memoria necesita [noah](https://github.com/dicapower/noah); sin él esa sección se ignora. Si una herramienta de memoria falla o se deniega, el acuerdo le dice al agente que lo avise una vez y siga trabajando: la memoria nunca bloquea la tarea.
- `rubio doctor` imprime, por agente, una estimación de lo que se carga en cada petición: el archivo de instrucciones entero más el nombre y la descripción de cada skill instalada (no su cuerpo), y nombra las tres más grandes cuando suman más de 1.000 tokens. No ve las definiciones de herramientas MCP, los plugins ni el prompt propio del agente, así que el total real es mayor. La estimación usa cuatro bytes por token; los tokenizadores reales difieren en decenas por ciento.

## Contribuciones

Rubio-IA lo mantiene una sola persona y no acepta pull requests ni contribuciones externas. Los informes de errores y las preguntas son bienvenidos como [issues](https://github.com/dicapower/rubio-ia/issues). El código es Apache-2.0, así que puedes hacer tu propio fork.

## Marca

Los logos, la vista previa compartida y la paleta de colores están descritos en [assets/BRAND.md](assets/BRAND.md) (en inglés).

## Desarrollo

```sh
go vet ./... && go test ./...
```

Un test mantiene el núcleo por debajo de 1.000 tokens y comprueba que solo nombra herramientas de noah que existen.
