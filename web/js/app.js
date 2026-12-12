'use strict';

const modulesElement = document.getElementById('modules');
const recentElement = document.getElementById('recent-ideas');
const recentEmpty = document.getElementById('recent-empty');
const tasksElement = document.getElementById('dashboard-tasks');
const tasksEmpty = document.getElementById('dashboard-tasks-empty');
const tasksTitle = document.getElementById('dashboard-tasks-title');
const systemPill = document.getElementById('system-pill');
const systemPillText = document.getElementById('system-pill-text');
const errorElement = document.getElementById('system-error');
const fields = {
  version: document.getElementById('system-version'),
  schema: document.getElementById('system-schema'),
  uptime: document.getElementById('system-uptime'),
  database: document.getElementById('system-database'),
  users: document.getElementById('stat-users'),
  ideas: document.getElementById('stat-ideas'),
  tasks: document.getElementById('stat-tasks'),
  tasksNote: document.getElementById('stat-tasks-note'),
};

// Sofort sichtbarer Grundzustand, bevor die API geantwortet hat.
const INITIAL_MODULES = [
  { id: 'ideas', name: 'Ideenboard', description: 'Vorschläge sammeln, besprechen und priorisieren.', stage: 'aktiv', path: '/ideas.html' },
  { id: 'tasks', name: 'Aufgabenboard', description: 'Aufgaben zuweisen, Fälligkeiten behalten und abnehmen.', stage: 'aktiv', path: '/tasks.html' },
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

function formatDate(value) {
  if (!value) return '–';
  const date = new Date(value);
  if (Number.isNaN(date.getTime())) return '–';
  return date.toLocaleString('de-DE', { dateStyle: 'short', timeStyle: 'short' });
}

function formatDueDate(value) {
  const parts = String(value || '').split('-');
  if (parts.length !== 3) return value || '–';
  return `${parts[2]}.${parts[1]}.${parts[0]}`;
}

function dueText(task) {
  if (task.due_state === 'overdue') return `Überfällig seit ${formatDueDate(task.due_date)}`;
  if (task.due_state === 'today') return 'Heute fällig';
  if (task.due_state === 'soon') return `Bald fällig · ${formatDueDate(task.due_date)}`;
  return `Fällig ${formatDueDate(task.due_date)}`;
}

function moduleCard(module) {
  const card = document.createElement(module.path ? 'a' : 'article');
  card.className = 'module-card';
  if (module.path) card.href = module.path;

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

  card.append(icon, stage, title, description);
  return card;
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

function recentIdeaCard(idea) {
  const link = document.createElement('a');
  link.className = 'recent-idea';
  link.href = `/idea.html?id=${idea.id}`;

  const head = document.createElement('div');
  head.className = 'recent-idea-head';
  const title = document.createElement('h3');
  title.textContent = idea.title;
  const status = document.createElement('span');
  status.className = `recent-status status-${idea.status}`;
  status.textContent = idea.status_label;
  head.append(title, status);

  const meta = document.createElement('div');
  meta.className = 'recent-idea-meta';
  const category = document.createElement('span');
  category.textContent = idea.category;
  const updated = document.createElement('span');
  updated.textContent = `Geändert ${formatDate(idea.updated_at)}`;
  const comments = document.createElement('span');
  comments.textContent = idea.comment_count === 1 ? '1 Kommentar' : `${idea.comment_count} Kommentare`;
  meta.append(category, updated, comments);

  link.append(head, meta);
  return link;
}

function renderRecentIdeas(ideas) {
  recentElement.replaceChildren();
  const list = Array.isArray(ideas) ? ideas.slice(0, 3) : [];
  if (list.length === 0) {
    recentEmpty.hidden = false;
  } else {
    recentEmpty.hidden = true;
    list.forEach((idea) => recentElement.append(recentIdeaCard(idea)));
  }
  recentElement.setAttribute('aria-busy', 'false');
}

function taskCard(task) {
  const link = document.createElement('a');
  link.className = 'recent-idea dashboard-task';
  link.href = `/task.html?id=${task.id}`;

  const head = document.createElement('div');
  head.className = 'recent-idea-head';
  const title = document.createElement('h3');
  title.textContent = task.title;
  const status = document.createElement('span');
  status.className = `recent-status status-${task.status}`;
  status.textContent = task.status_label;
  head.append(title, status);

  const meta = document.createElement('div');
  meta.className = 'recent-idea-meta';
  const assignee = document.createElement('span');
  assignee.textContent = `${task.assignee_name} (${task.assignee_type_label})`;
  const due = document.createElement('span');
  due.className = `due-${task.due_state}`;
  due.textContent = dueText(task);
  meta.append(assignee, due);

  link.append(head, meta);
  return link;
}

function renderUpcomingTasks(tasks) {
  tasksElement.replaceChildren();
  const list = Array.isArray(tasks) ? tasks.slice(0, 3) : [];
  if (list.length === 0) {
    tasksEmpty.hidden = false;
  } else {
    tasksEmpty.hidden = true;
    list.forEach((task) => tasksElement.append(taskCard(task)));
  }
  tasksElement.setAttribute('aria-busy', 'false');
}

function dashboardEmployee() {
  const actor = window.nameSession?.actor;
  return actor?.kind === 'name' && actor.user?.role === 'mitarbeiter' ? actor : null;
}

async function dashboardTasks(fallback) {
  if (!dashboardEmployee()) {
    tasksTitle.textContent = 'Aufgaben';
    return fallback;
  }
  tasksTitle.textContent = 'Meine Aufgaben';
  try {
    const response = await fetch('/api/tasks?mine=1', {
      cache: 'no-store',
      credentials: 'same-origin',
    });
    if (!response.ok) return fallback;
    const data = await response.json();
    const tasks = Array.isArray(data.tasks) ? data.tasks : [];
    return tasks.filter((task) => task.status !== 'erledigt');
  } catch (error) {
    return fallback;
  }
}

async function loadDashboard() {
  try {
    const response = await fetch('/api/dashboard', { cache: 'no-store' });
    if (!response.ok) throw new Error(`HTTP ${response.status}`);
    const data = await response.json();
    const stats = data.stats || {};
    const system = data.system || {};

    renderModules(data.modules);
    renderRecentIdeas(data.recent_ideas);
    renderUpcomingTasks(await dashboardTasks(data.upcoming_tasks));
    setText(fields.users, stats.users != null ? String(stats.users) : '–');
    setText(fields.ideas, stats.ideas != null ? String(stats.ideas) : '–');
    setText(fields.tasks, stats.open_tasks != null ? String(stats.open_tasks) : '–');
    setText(fields.tasksNote, stats.overdue_tasks > 0 ? `${stats.overdue_tasks} überfällig` : 'keine überfällig');
    setText(fields.version, system.version || '–');
    setText(fields.schema, system.schema != null ? String(system.schema) : '–');
    setText(fields.uptime, formatUptime(system.uptime_seconds));
    const databaseName = (system.database || '').split(/[\\/]/).pop();
    setText(fields.database, databaseName || '–');
    errorElement.hidden = true;
    setPill('ok', 'Bereit');
  } catch (error) {
    setPill('error', 'Nicht erreichbar');
    errorElement.hidden = false;
    errorElement.textContent = 'Der lokale Dienst ist gerade nicht erreichbar. Bitte Seite neu laden oder den Server prüfen.';
    modulesElement.setAttribute('aria-busy', 'false');
    recentElement.setAttribute('aria-busy', 'false');
    tasksElement.setAttribute('aria-busy', 'false');
  }
}

renderModules(INITIAL_MODULES);
setText(fields.users, '–');
setText(fields.ideas, '–');
setText(fields.tasks, '–');
setText(fields.tasksNote, '–');
setText(fields.version, 'v0.2.1');
setText(fields.schema, '5');
setText(fields.uptime, '–');
setText(fields.database, 'lokal');
setPill('ok', 'Lokal');
document.addEventListener('actor-changed', loadDashboard);
loadDashboard();
window.setInterval(loadDashboard, 60000);
