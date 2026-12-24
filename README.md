<!-- markdownlint-disable-next-line MD041 -->
<a id="top"></a>

<div align="center">

<img width="100%" alt="Axiom banner" src="docs/assets/brand/axiom-banner.svg" />

<h1>Axiom</h1>

<p><strong>Plataforma Determinista de Ingeniería de Software, Orquestación Multi-Agente y Spec-Driven Development (SDD).</strong></p>

<p>
<img src="https://img.shields.io/badge/go-1.27.5+-38BDF8?style=for-the-badge&labelColor=0F172A" alt="Go 1.27.5+">
<img src="https://img.shields.io/badge/agents-10-818CF8?style=for-the-badge&labelColor=0F172A" alt="10 agents">
<img src="https://img.shields.io/badge/lifecycle-SDD%20%2B%20ODD-38BDF8?style=for-the-badge&labelColor=0F172A" alt="SDD + ODD">
<img src="https://img.shields.io/badge/multi--project-Hub-C084FC?style=for-the-badge&labelColor=0F172A" alt="Multi-Project Hub">
<a href="LICENSE"><img src="https://img.shields.io/badge/MIT-818CF8?style=for-the-badge&labelColor=0F172A" alt="License: MIT"></a>
</p>

<p>
<a href="docs/manual-de-inicio.md"><strong>Manual de Inicio</strong></a> &bull;
<a href="docs/quickstart.md"><strong>Guía Rápida</strong></a> &bull;
<a href="docs/architecture.md"><strong>Arquitectura</strong></a> &bull;
<a href="docs/agents.md"><strong>Agentes</strong></a> &bull;
<a href="docs/intended-usage.md"><strong>Documentación</strong></a>
</p>

<br/>

<p>
Tus agentes de IA generan código, pero pierden contexto en cada sesión y carecen de un método determinista para validar lo que hacen.
<strong>Axiom les dota de memoria cognitiva acumulativa, un ciclo de vida SDD riguroso, arquitectura multi-proyecto y evidencia auditable.</strong>
</p>

<br/>

<sub><strong>COMPATIBLE CON EL AGENTE QUE YA UTILIZAS</strong></sub>

<strong><a href="docs/agents.md#opencode">OpenCode</a></strong> ·
<strong><a href="docs/agents.md#claude-code">Claude Code</a></strong> ·
<strong><a href="docs/agents.md#codex">Codex</a></strong> ·
<strong><a href="docs/agents.md#cursor">Cursor</a></strong> ·
<strong><a href="docs/agents.md#vs-code-copilot">VS Code Copilot</a></strong> ·
<strong><a href="docs/agents.md#github-copilot-cli">GitHub Copilot CLI</a></strong> ·
<strong><a href="docs/agents.md#gemini-cli">Gemini CLI</a></strong> ·
<strong><a href="docs/agents.md#kiro">Kiro</a></strong><br/>
<strong><a href="docs/agents.md#antigravity">Antigravity</a></strong> ·
<strong><a href="docs/agents.md#trae">Trae</a></strong>

<sub>10 integraciones · configuración no-intrusiva · <a href="docs/agents.md">comparar capacidades →</a></sub><br/>
<sub>Qwen Code: no disponible de momento (<a href="docs/agents.md#agentes-no-disponibles-de-momento">detalle</a>).</sub>

</div>

---

## Características y Capacidades

---

### Engram™ — Keep your project context

<img width="100%" src="docs/assets/diagrams/engram-memory.svg" alt="Three work sessions separated by a restart and by context compaction. Each break cuts the session layer but stops at the memory layer underneath. The first session saves a decision, the next one asks memory before asking you, and weeks later the same question is answered from memory instead of by re-reading the repository." />

The cost of a fresh session is not the tokens — it is you, re-explaining the same decisions every morning. Engram removes that: your agent writes down what it learns as it goes and reaches for it before it reaches for you, so context accumulates instead of resetting.

**[Docs →](docs/engram.md)**

---

### SDD — Give each change a clear path

<img width="100%" src="docs/assets/diagrams/sdd-cycle.svg" alt="The SDD cycle is selected only by explicit request or accepted proposal. Explore can use optional Research; Proposal, Spec, Design and Tasks create formal planning artifacts; Apply uses configured TDD. Optional Verify reports practical diagnostics, including for partial work, but does not gate Archive: a separate path leads from Apply straight to Archive when Verify is skipped. Archive records actual state and history, including unfinished work when explicitly archived. It is not shipping or approval." />

When you explicitly choose Spec-Driven Development, proposal, specification, design, and task artifacts make the plan reviewable before implementation. File-backed storage keeps them on disk; Engram-backed storage keeps them in memory. Apply follows the configured TDD mode. Research and Verify are optional: Verify can diagnose partial work and report practical findings, but it is not an archive gate. Archive records the actual state and history, including unfinished work when you explicitly archive it; it does not ship or approve the change. TDD is also available in ODD; it does not require an SDD phase.

**[Docs →](docs/intended-usage.md)**

---

### Deterministic by design — Know the next valid step

<img width="100%" src="docs/assets/diagrams/deterministic.svg" alt="Agentes, modelos y sesiones distintas convergen en la CLI de Axiom. Lee el estado del cambio desde ficheros y devuelve la siguiente transición válida sin delegar la decisión en el modelo. Sus estados públicos son Working, Checking, Ready y Needs your decision." />

Si el modelo tiene que adivinar el siguiente paso, mañana puede proponer uno distinto, y otro diferente a tu compañero. Esa es la diferencia entre un flujo determinista y una sugerencia. El ejecutable **`axiom`** resuelve las transiciones nativas de SDD leyendo el estado persistido, no el contexto efímero de una conversación; así, el siguiente paso válido no depende de quién pregunte ni de cuándo.

**[Docs →](docs/trigger-rules.md)**

---

### Interfaz de Axiom — Operación local del proyecto

**Axiom incluye interfaces locales para trabajar con el proyecto.** `axiom` (o `axiom ui`) abre el panel web local; sin terminal interactiva, `axiom` devuelve un error. El panel escucha siempre en `http://127.0.0.1:47700`, se puede instalar como aplicación (PWA) desde Edge o Chrome y, en Windows, el instalador crea el acceso directo `Axiom` en el menú Inicio y una tarea programada que arranca el servidor al iniciar sesión ([guía](docs/usage.md#ui)).

**[Docs →](docs/usage.md#ui)**

---

### 10 agents — Keep the agent you already use

<img width="100%" src="docs/assets/features/agents.png" alt="The installer configuring multiple agents" />

Axiom lleva sus flujos a OpenCode, Claude Code, Codex y otras integraciones. Cada adaptador usa las capacidades nativas del agente, por lo que funciones como la delegación pueden variar.

**[Docs →](docs/agents.md)**

---

### Also in the box

| Componente | Función |
| :--- | :--- |
| **Biblioteca de skills** | Carga las skills cuando coinciden con la tarea |
| **Context7 MCP** | Documentación actualizada y opcional de frameworks y bibliotecas |
| **CodeGraph** | Grafo de símbolos de solo lectura del código |
| **Lista de denegación de seguridad** | Bloquea el acceso a `~/.ssh`, `.env` y ficheros de credenciales |
| **Copias de configuración** | Crea respaldos antes de escribir |
| **Diagnóstico** | `axiom doctor` — comprobación de solo lectura |
| **Persona** | La persona de Axiom, si se selecciona el componente `persona` |
| **Asignación de modelos por fase** | Permite asignar modelos por fase en OpenCode |

> **Every component and skill: [Full breakdown →](docs/components.md)**

<div align="right"><a href="#top">Back to top</a></div>

<div align="center"><img src="docs/assets/brand/rose.png" width="28" alt="" /></div>

## Get started

Un solo comando, sin clonar el repositorio:

```bash
# Linux / macOS: descarga el archivo de la release publicada
curl -fsSL https://raw.githubusercontent.com/IGutierrezZ/axiom/main/scripts/install.sh | bash
```

```powershell
# Windows (PowerShell): descarga el zip de la release publicada
irm https://raw.githubusercontent.com/IGutierrezZ/axiom/main/scripts/install.ps1 | iex
```

En Linux y macOS el instalador necesita `minisign` (`brew install minisign`, `sudo apt install minisign`): verifica la firma de `checksums.txt` con las claves fijadas en el script y el checksum del archivo, y si algo falla no instala nada.

En Windows el binario se publica sin firma Authenticode: su integridad la da `checksums.txt`, firmado con minisign, como en Linux y macOS ([`docs/release-signing.md`](docs/release-signing.md#windows-distribution-unsigned-binary)). El instalador exige `minisign.exe` (`winget install jedisct1.minisign`) y comprueba la firma y el checksum; sin minisign se detiene sin descargar nada. `axiom upgrade` verifica siempre la firma.

Para volver a una versión anterior, con la misma verificación: `axiom upgrade --to vX.Y.Z` o, si Axiom no arranca, el instalador con `AXIOM_VERSION=vX.Y.Z` (`-Version` en PowerShell). Véase [Volver a la versión anterior](docs/versionado.md#volver-a-la-versión-anterior).

```bash
axiom doctor               # diagnóstico de solo lectura
cd /ruta/al/proyecto
axiom init                 # registra el proyecto (o lo adopta si ya tiene axiom.yaml)
axiom install              # configura tus agentes en el proyecto
axiom                      # abre el panel web en una terminal interactiva
```

Después, usa el agente con normalidad. Para un recorrido visual de todo (instalación, proyecto, panel, agentes y modelos), abre el [manual interactivo](docs/manual/index.html). Axiom crea respaldos antes de modificar ficheros de configuración; algunas integraciones también pueden aprovisionar runtimes si se selecciona esa acción. Si vienes de una versión anterior, consulta las [notas de retirada](docs/releases/notas-retirada-arranque.md) para limpiar a mano lo que dejó.

**Contribuir / desarrollo.** Solo si vas a modificar Axiom necesitas Git y Go: `git clone https://github.com/IGutierrezZ/axiom.git && cd axiom && go install ./cmd/axiom`.

> **Signature verification, exact versions and per-distro prerequisites: [Quickstart →](docs/quickstart.md)**

<div align="right"><a href="#top">Back to top</a></div>

<div align="center"><img src="docs/assets/brand/rose.png" width="28" alt="" /></div>

## Documentation

| Where to go | What you'll find |
| :--- | :--- |
| **[Intended Usage](docs/intended-usage.md)** | The mental model. If you read one page, read this one. |
| **[Inicio rápido](docs/quickstart.md)** | Instalación desde el repositorio, configuración inicial, sincronización y diagnóstico. |
| **[Uso y comandos](docs/usage.md)** | Guía de comandos y flujos operativos del CLI de Axiom; las opciones heredadas se identifican como tales. |
| **[Migrar desde un SDD propio](docs/migracion-sdd-propio.md)** | Cómo pasar a Axiom un proyecto con su propio SDD: alta multirepo, qué se versiona, adopción de la spec por áreas y conversión del trabajo en vuelo al retomarlo. |
| **[Agents](docs/agents.md)** | Feature matrix and per-agent notes for all 10 |
| **[Routing](docs/trigger-rules.md)** | How the agent picks direct, delegated or SDD |
| **[Versionado](docs/versionado.md)** | Qué rompe una versión mayor, cómo se agrupan las notas de cada release, cómo se retira algo y qué versiones reciben correcciones. |
| **[Autorizar el ejecutable](docs/autorizar-ejecutable.md)** | Para administradores: dónde publica cada release el SHA-256 de `axiom.exe` y cómo comprobarlo antes de autorizarlo en un EDR. |
| **[Pipeline en GitLab](docs/pipeline-gitlab.md)** | Borrador de la distribución corporativa: qué hace la pipeline, cómo preparar el proyecto y qué falta por decidir |
| **[Retirada de RDD](docs/releases/notas-retirada-rdd.md)** | Notas de migración: qué limpiar a mano antes de instalar la versión que retira `axiom review` y `bench/`. |
| **[Engram](docs/engram.md)** · **[Components](docs/components.md)** | Memory commands, components and skills |
| **[Codebase Guide](docs/CODEBASE-GUIDE.md)** | How the codebase is organised and how to extend it |
| **[Telemetry](docs/telemetry.md)** | Axiom sends no telemetry; what was removed and what to clean up by hand |
| **[Privacidad](docs/privacidad.md)** | Qué datos guarda Axiom en local, qué sale del equipo, cómo apagar la captura de prompts y cómo borrar cada dato |

<div align="right"><a href="#top">Back to top</a></div>

<div align="center"><img src="docs/assets/brand/rose.png" width="28" alt="" /></div>

## Community

<div align="center">

<a href="CONTRIBUTORS.md"><img src="https://img.shields.io/badge/Contributors-D7A0B8?style=for-the-badge&labelColor=1A1218&logo=github&logoColor=D7A0B8" alt="Contributors"></a>

<br/><br/>

<a href="CONTRIBUTORS.md">
  <img width="100%" src="https://contrib.rocks/image?repo=IGutierrezZ/axiom&columns=16" alt="Contribuidores del historial compartido de Axiom y Gentle AI" />
</a>

<p><sub>Axiom evolucionó a partir de una bifurcación de <em>Gentle AI</em>. Estas personas contribuyeron al historial que comparten ambos proyectos. Véanse <a href="CONTRIBUTORS.md">CONTRIBUTORS.md</a> y <a href="#origen-y-evolución">Origen y Evolución</a>.</sub></p>

</div>

<div align="right"><a href="#top">Back to top</a></div>

---

## Origen y Evolución

**Axiom** es una plataforma independiente de ingeniería aumentada que evolucionó a partir de una bifurcación de *Gentle AI*. Conserva la atribución al proyecto original y desarrolla por separado su producto, su CLI y su gobernanza multi-rol y multi-repositorio.

<div align="center">

<br/>

<h3>Axiom: Deterministic Multi-Agent Engineering</h3>

<br/>

<a href="LICENSE"><img src="https://img.shields.io/badge/License-MIT-38BDF8?style=for-the-badge&labelColor=0F172A" alt="License: MIT"></a>

</div>

> **Nota de marca y atribución:** Axiom respeta los derechos y marcas originales de sus componentes base (Gentle AI™, Engram™). El código se distribuye bajo licencia de código abierto MIT. Véase [LICENSE](LICENSE).
