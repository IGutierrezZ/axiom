// Lógica pura del formulario de alta de proyecto: normaliza los roles que el
// usuario teclea y valida en cliente lo que se puede saber sin tocar el disco.
// El servidor repite estas reglas (Initializer.ValidateInit en internal/hub) y añade las que dependen de
// la configuración generada; aquí solo se adelanta el aviso para no esperar a la
// respuesta. Sin acceso al DOM, para poder probarla con Node.

// splitList convierte «a, b ,, c» en ['a', 'b', 'c'].
export function splitList(text) {
  return String(text ?? '')
    .split(',')
    .map(s => s.trim())
    .filter(Boolean);
}

// roleKeyFor devuelve la clave con la que se enviará el rol: la que se tecleó o,
// si falta, la que se deriva del nombre (minúsculas y guiones).
export function roleKeyFor(card) {
  const key = String(card?.key ?? '').trim();
  if (key) return key;
  return String(card?.name ?? '').trim().toLowerCase().replace(/\s+/g, '-');
}

// repoPathProblem explica por qué una ruta de repositorio no es admisible, o
// devuelve '' si lo es: debe ser relativa y quedar dentro del proyecto.
export function repoPathProblem(repo) {
  const path = String(repo ?? '').trim();
  if (!path) return '';
  if (/^[\\/]/.test(path) || /^[A-Za-z]:/.test(path)) {
    return 'es una ruta absoluta: debe ser relativa a la carpeta del proyecto';
  }
  // Se normaliza antes de decidir si sale: «src/../../fuera» sale aunque empiece dentro.
  const parts = [];
  for (const part of path.split(/[\\/]+/)) {
    if (!part || part === '.') continue;
    if (part === '..') {
      if (!parts.length) return 'sale de la carpeta del proyecto: debe quedar dentro de ella';
      parts.pop();
    } else {
      parts.push(part);
    }
  }
  return '';
}

// normalizeRepoPath deja una ruta de repositorio como se envía: sin espacios, con «/», sin «./»
// inicial ni «/» final. «.» y «./» quedan en «.».
export function normalizeRepoPath(path) {
  const clean = String(path ?? '').trim().replace(/\\/g, '/').replace(/^(\.\/)+/, '').replace(/\/+$/, '');
  return clean || (String(path ?? '').trim() ? '.' : '');
}

// repoLabel es la etiqueta de un repositorio: el nombre de su carpeta. No se guarda en axiom.yaml.
export function repoLabel(path) {
  const parts = normalizeRepoPath(path).split('/').filter(part => part && part !== '.');
  return parts.length ? parts[parts.length - 1] : '.';
}

// buildRepositories convierte la lista de repositorios de código del alta multirepo en
// { repositories: [{ path, label }], violations }. Las filas vacías se ignoran; las rutas
// absolutas, las que salen del proyecto y las repetidas son violaciones.
export function buildRepositories(paths) {
  const repositories = [];
  const violations = [];
  const seen = new Set();
  for (const raw of paths || []) {
    const path = normalizeRepoPath(raw);
    if (!path) continue;
    const problem = repoPathProblem(path);
    if (problem) {
      violations.push(`El repositorio «${path}» ${problem}.`);
      continue;
    }
    const folded = path.toLowerCase();
    if (seen.has(folded)) {
      violations.push(`El repositorio «${path}» está repetido.`);
      continue;
    }
    seen.add(folded);
    repositories.push({ path, label: repoLabel(path) });
  }
  return { repositories, violations };
}

// unassignedRepositories son los repositorios de la lista que no están en ningún rol.
export function unassignedRepositories(roles, repositories) {
  const used = new Set((roles || []).flatMap(role => role.repositories.map(path => path.toLowerCase())));
  return (repositories || []).filter(repo => !used.has(repo.path.toLowerCase()));
}

// buildRoles convierte las tarjetas del formulario en el cuerpo `roles` de la
// petición y reúne las violaciones. Una tarjeta del todo vacía se ignora; una
// con repositorios o tecnologías pero sin identificador ni nombre es un error.
//
// card: { key, name, repos, tech, nonBlocking } con los textos tal como están en
// los campos; repos también puede ser la lista de rutas marcadas. declared son las
// rutas de la lista de repositorios del alta: si hay alguna, cada rol debe elegir al
// menos una de ellas y no se toma «.» por defecto. Devuelve { roles, violations }.
export function buildRoles(cards, declared = []) {
  const roles = [];
  const violations = [];
  const seen = new Map();
  const known = new Map(declared.map(path => [path.toLowerCase(), path]));

  for (const card of cards || []) {
    const key = roleKeyFor(card);
    const name = String(card?.name ?? '').trim();
    let repos = Array.isArray(card?.repos) ? card.repos.map(normalizeRepoPath).filter(Boolean) : splitList(card?.repos);
    if (known.size) repos = repos.filter(path => known.has(path.toLowerCase())).map(path => known.get(path.toLowerCase()));
    const tech = splitList(card?.tech);

    if (!key) {
      if (repos.length || tech.length) {
        violations.push('Hay un rol sin identificador ni nombre: rellena al menos uno de los dos o quítalo.');
      }
      continue;
    }

    const folded = key.toLowerCase();
    if (seen.has(folded)) {
      const first = seen.get(folded);
      violations.push(first === key
        ? `El identificador de rol «${key}» está repetido.`
        : `Los identificadores «${first}» y «${key}» solo se distinguen por las mayúsculas.`);
      continue;
    }
    seen.set(folded, key);

    if (known.size && !repos.length) {
      violations.push(`El rol «${key}» no tiene repositorios: marca al menos uno de la lista.`);
      continue;
    }
    const repositories = repos.length ? repos : ['.'];
    for (const repo of repositories) {
      const problem = repoPathProblem(repo);
      if (problem) violations.push(`El repositorio «${repo}» del rol «${key}» ${problem}.`);
    }

    const role = { key, name: name || key, repositories, non_blocking: !!card?.nonBlocking };
    if (tech.length) role.tech = tech;
    roles.push(role);
  }
  return { roles, violations };
}

// specsRepositoryProblem explica por qué el repositorio de especificaciones de un
// alta multirepo no es admisible, o devuelve '' si lo es: obligatorio, relativo a
// la carpeta del proyecto, dentro de ella y distinto de ella.
export function specsRepositoryProblem(specs) {
  const value = String(specs ?? '').trim();
  if (!value) return 'Indica el repositorio de especificaciones: en multirepo es obligatorio.';
  const normalized = value.split(/[\\/]+/).filter(part => part && part !== '.');
  if (!normalized.length) {
    return 'El repositorio de especificaciones no puede ser la propia carpeta del proyecto: debe ser un repositorio aparte dentro de ella.';
  }
  const problem = repoPathProblem(value);
  return problem ? `El repositorio de especificaciones «${value}» ${problem}.` : '';
}

// validateProjectForm valida el formulario completo antes de enviarlo y devuelve
// { roles, specsRepository, violations, warnings }; con violaciones no debe hacerse la
// petición y los avisos no la impiden. specsRepository solo se rellena en multirepo.
// repositories es, en multirepo, la lista de rutas de los repositorios de código: sin
// roles, todos van al rol fullstack (con el nombre del proyecto, o el de su carpeta);
// con roles, los que no están en ninguno son avisos. Vacía, nada cambia.
export function validateProjectForm({ path, cards, topology, specsRepository, repositories, name }) {
  const violations = [];
  const warnings = [];
  if (!String(path ?? '').trim()) {
    violations.push('Debes indicar la ruta del proyecto en disco.');
  }
  let specs = '';
  if (topology === 'multirepo') {
    const problem = specsRepositoryProblem(specsRepository);
    if (problem) violations.push(problem);
    else specs = String(specsRepository).trim();
  }
  // monorepo-embedded solo admite el rol fullstack: no se envían roles y el
  // servidor escribe el fullstack canónico (RF-HUB-12). Las tarjetas no se ven.
  if (topology === 'monorepo-embedded') {
    return { roles: [], specsRepository: specs, violations, warnings };
  }
  const repos = buildRepositories(topology === 'multirepo' ? repositories : []);
  violations.push(...repos.violations);
  const paths = repos.repositories.map(repo => repo.path);
  const built = buildRoles(cards, paths);
  violations.push(...built.violations);
  let roles = built.roles;
  if (paths.length && !roles.length && !built.violations.length) {
    const project = String(name ?? '').trim() || repoLabel(path);
    roles = [{ key: 'fullstack', name: `${project} Fullstack`, repositories: paths, non_blocking: false }];
  } else if (roles.length) {
    for (const repo of unassignedRepositories(roles, repos.repositories)) {
      const where = repo.label === repo.path ? '' : ` (${repo.path})`;
      warnings.push(`El repositorio «${repo.label}»${where} no está en ningún rol: Axiom no lo gestionará.`);
    }
  }
  return { roles, specsRepository: specs, violations, warnings };
}

// violationsFromError extrae la lista de violaciones de un error de la API. El
// servidor responde 400 con `violations` cuando la configuración no es válida;
// ante cualquier otro fallo devuelve el mensaje como única entrada.
export function violationsFromError(err) {
  const list = err?.data?.violations;
  if (Array.isArray(list) && list.length) return list.map(String);
  return [`Error: ${err?.message ?? 'fallo desconocido'}`];
}

// adapterOptions normaliza el catálogo de /api/adapters para pintarlo: los que no
// admiten el modo workspace y los que no están en el equipo salen deshabilitados, con
// el motivo.
export function adapterOptions(list) {
  return (Array.isArray(list) ? list : []).map(item => {
    let reason = '';
    if (!item.workspace) reason = String(item.reason || 'no admite el modo workspace');
    else if (item.detected === false) reason = 'no se detecta en este equipo';
    return { id: String(item.id), name: String(item.name || item.id), disabled: reason !== '', reason };
  });
}

// adapterWarning devuelve el aviso a mostrar tras el alta cuando el proyecto se creó
// pero la instalación de los adaptadores falló (fallo parcial), o '' si todo fue bien.
export function adapterWarning(response) {
  const outcome = response?.adapters;
  if (!outcome?.error) return '';
  return `El proyecto se ha creado, pero no se pudieron instalar los adaptadores (${outcome.error}). Puedes instalarlos más tarde con «axiom install --scope workspace».`;
}

const MODE_LABELS = { maintained: 'mantenida', reference: 'de referencia' };

// adoptionPanel convierte el informe de adopción de la respuesta del alta (RF-HUB-11) en el
// modelo del panel, o null si no hay nada que mostrar. `documents` agrupa por documento las
// áreas propuestas (`adoption_areas`). La instrucción solo se ofrece si el
// informe lista algún origen de requisitos: sin orígenes no hay nada que migrar. El dashboard
// solo muestra el informe y la instrucción; no ejecuta nada.
export function adoptionPanel(response) {
  const report = response?.adoption;
  if (!report) return null;
  const sources = (Array.isArray(report.sources) ? report.sources : []).map(item => ({
    path: String(item.path),
    units: Number(item.units) || 0
  }));
  const candidates = (Array.isArray(report.context_candidates) ? report.context_candidates : []).map(item => ({
    path: String(item.path),
    mode: String(item.mode),
    modeLabel: MODE_LABELS[item.mode] || String(item.mode),
    reason: String(item.reason || '')
  }));
  if (!sources.length && !candidates.length) return null;
  // Las áreas propuestas (una por sección H2 o por documento, H-32) se agrupan por documento,
  // en el orden en que llegan.
  const documents = [];
  const byDocument = new Map();
  for (const item of Array.isArray(response?.adoption_areas) ? response.adoption_areas : []) {
    const path = String(item.document || item.source);
    let group = byDocument.get(path);
    if (!group) {
      group = { path, areas: [] };
      byDocument.set(path, group);
      documents.push(group);
    }
    group.areas.push({
      source: String(item.source),
      title: String(item.title || ''),
      units: Number(item.units) || 0,
      change: String(item.change || '')
    });
  }
  return {
    sourceCount: sources.length,
    unitCount: Number(report.unit_count) || sources.reduce((total, item) => total + item.units, 0),
    sources,
    documents,
    candidates,
    warnings: (Array.isArray(report.warnings) ? report.warnings : []).map(String),
    instruction: sources.length ? String(response?.adoption_instruction || '') : ''
  };
}

const TOPOLOGY_LABELS = { 'monorepo-embedded': 'Monorepo', multirepo: 'Multirepo' };

// topologyLabel es el nombre que el panel muestra de una topología. El valor de axiom.yaml
// (`monorepo-embedded`) no cambia: solo su presentación. Lo desconocido se muestra tal cual.
export function topologyLabel(topology) {
  const value = String(topology || '');
  return TOPOLOGY_LABELS[value] || value;
}

// joinSummary convierte la respuesta de `GET /api/projects/inspect` en el modelo del modo
// «unirse», o null si la carpeta no tiene una configuración efectiva (entonces el modal ofrece
// inicializarla). Lo compartido solo se muestra: el modo unirse no lo edita.
export function joinSummary(inspect) {
  if (!inspect || !inspect.configured) return null;
  const roles = (Array.isArray(inspect.roles) ? inspect.roles : []).map(String);
  const integrations = (Array.isArray(inspect.integrations) ? inspect.integrations : []).map(String);
  const topology = String(inspect.topology || 'monorepo-embedded');
  const rows = [['Topología', topologyLabel(topology)]];
  if (inspect.specs_repository) rows.push(['Repositorio de specs', String(inspect.specs_repository)]);
  rows.push(['Roles', roles.length ? roles.join(', ') : 'fullstack']);
  if (integrations.length) rows.push(['Integraciones', integrations.join(', ')]);
  return {
    name: String(inspect.name || ''),
    configPath: String(inspect.config_path || ''),
    rows,
    integrations,
    registered: Boolean(inspect.registered),
    problem: String(inspect.problem || '')
  };
}

// joinRequest arma el cuerpo de `POST /api/projects/add` del modo «unirse»: solo lo personal.
// prefs son los campos de worktree ya calculados (registrationPrefs); la topología no se envía
// porque la decide el axiom.yaml de la carpeta.
export function joinRequest({ path, name, prefs, autofetch, adapters }) {
  const body = { path: String(path || '').trim(), ...(prefs || {}), autofetch: Boolean(autofetch) };
  const chosenName = String(name || '').trim();
  if (chosenName) body.name = chosenName;
  const ids = (Array.isArray(adapters) ? adapters : []).map(String).filter(Boolean);
  if (ids.length) body.adapters = ids;
  return body;
}
