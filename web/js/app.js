'use strict';

const modulesElement = document.getElementById('modules');
const systemPill = document.getElementById('system-pill');
const systemPillText = document.getElementById('system-pill-text');
const errorElement = document.getElementById('system-error');
const fields = {
  version: document.getElementById('system-version'),
  schema: document.getElementById('system-schema'),
  users: document.getElementById('system-users'),
  uptime: document.getElementById('system-uptime'),
  database: document.getElementById('system-database'),
};

// Sofort sichtbarer Grundzustand, bevor die API geantwortet hat. Die Werte
// werden direkt nach dem ersten Abruf durch die echten Daten ersetzt.
const INITIAL_MODULES = [
  { id: 'ideas', name: 'Ideenboard', description: 'Vorschläge sammeln, besprechen und priorisieren.', stage: 'geplant' },
  { id: 'tasks', name: 'Aufgabenboard', description: 'Aufgaben zuweisen, Fälligkeiten behalten und abnehmen.', stage: 'geplant' },
  { id: 'tools', name: 'Werkzeugbestand', description: 'Zustand, Meldungen und Anschaffungen im Blick behalten.', stage: 'geplant' },
  { id: 'materials', name: 'Verbrauchsmaterial', description: 'Bestand prüfen und rechtzeitig nachbestellen.', stage: 'geplant' },
  { id: 'maintenance', name: 'Werkstattwartung', description: 'Wiederkehrende Wartungen planen und dokumentieren.', stage: 'geplant' },
  { id: 'suggestions', name: 'Kummerkasten', description: 'Anliegen vertraulich an Vorgesetzte richten.', stage: 'geplant' },
];

function setPill(kind, text) {
  systemPill.classList.toggle('is-ok', kind === 'ok');
  systemPill.classList.toggle('is-error', kind === 'error');
  systemPillText.textContent = text;
}

function setText(element, value) {
  if (element) element.textContent = value;
}

function formatUptime(seconds) {
  const total = Math.max(0, Number(seconds) || 0);
  const days = Math.floor(total / 86400);
  const hours = Math.floor((total % 86400) / 3600);
  const minutes = Math.floor((total % 3600) / 60);
  if (days > 0) return `${days} Tag${days === 1 ? '' : 'e'} ${hours} Std.`;
  if (hours > 0) return `${hours} Std. ${minutes} Min.`;
  return `${minutes} Min.`;
}

function moduleCard(module) {
  const article = document.createElement('article');
  article.className = 'module-card';

  const icon = document.createElement('span');
  icon.className = 'module-icon';
  icon.setAttribute('aria-hidden', 'true');
  const svg = document.createElementNS('http://www.w3.org/2000/svg', 'svg');
  const use = document.createElementNS('http://www.w3.org/2000/svg', 'use');
  use.setAttribute('href', `#icon-${module.id}`);
  svg.append(use);
  icon.append(svg);

  const stage = document.createElement('span');
  stage.className = 'stage';
  if (module.stage === 'aktiv') {
    stage.classList.add('is-active');
    stage.textContent = 'Aktiv';
  } else {
    stage.textContent = module.stage || 'Geplant';
  }

  const title = document.createElement('h3');
  title.textContent = module.name;

  const description = document.createElement('p');
  description.textContent = module.description;

  article.append(icon, stage, title, description);
  return article;
}

function renderModules(modules) {
  modulesElement.replaceChildren();
  if (!Array.isArray(modules) || modules.length === 0) {
    const empty = document.createElement('p');
    empty.className = 'loading';
    empty.textContent = 'Noch keine Bereiche hinterlegt.';
    modulesElement.append(empty);
  } else {
    modules.forEach((module) => modulesElement.append(moduleCard(module)));
  }
  modulesElement.setAttribute('aria-busy', 'false');
}

async function loadDashboard() {
  try {
    const response = await fetch('/api/dashboard', { cache: 'no-store' });
    if (!response.ok) throw new Error(`HTTP ${response.status}`);
    const data = await response.json();

    if (data.version) setText(document.getElementById('hero-version'), data.version);
    if (data.next_step) setText(document.getElementById('next-step'), data.next_step);
    renderModules(data.modules);

    const system = data.system || {};
    setText(fields.version, system.version || '–');
    setText(fields.schema, system.schema != null ? String(system.schema) : '–');
    setText(fields.users, system.users != null ? String(system.users) : '–');
    setText(fields.uptime, formatUptime(system.uptime_seconds));
    setText(fields.database, system.database || '–');
    errorElement.hidden = true;
    setPill('ok', 'Bereit');
  } catch (error) {
    setPill('error', 'Nicht erreichbar');
    errorElement.hidden = false;
    errorElement.textContent = 'Der lokale Dienst ist gerade nicht erreichbar. Bitte Seite neu laden oder den Server prüfen.';
    modulesElement.setAttribute('aria-busy', 'false');
  }
}

renderModules(INITIAL_MODULES);
setText(document.getElementById('hero-version'), 'v0.1.1');
setText(fields.version, 'v0.1.1');
setText(fields.schema, '1');
setText(fields.users, '0');
setText(fields.uptime, '–');
setText(fields.database, 'lokal');
setPill('ok', 'Lokal');
loadDashboard();
window.setInterval(loadDashboard, 60000);
