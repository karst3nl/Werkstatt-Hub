'use strict';

const ideaState = {
  id: 0,
  idea: null,
  comments: [],
  can: {},
  scale: { min: 1, max: 5 },
};

const priorityPickers = { employee: null, supervisor: null };

const $ = (id) => document.getElementById(id);

async function request(path, options = {}) {
  const headers = new Headers(options.headers || {});
  headers.set('Accept', 'application/json');
  if (options.body && !headers.has('Content-Type')) {
    headers.set('Content-Type', 'application/json');
  }
  const method = (options.method || 'GET').toUpperCase();
  const actor = window.nameSession?.actor;
  if (actor?.csrf_token && method !== 'GET' && method !== 'HEAD') {
    headers.set('X-CSRF-Token', actor.csrf_token);
  }
  const response = await fetch(path, {
    ...options,
    method,
    headers,
    credentials: 'same-origin',
    cache: 'no-store',
  });
  let data = {};
  try {
    data = await response.json();
  } catch (error) {
    data = {};
  }
  if (!response.ok) {
    throw new Error(data.error || `Anfrage fehlgeschlagen (${response.status}).`);
  }
  return data;
}

function setMessage(text, isError = false) {
  const message = $('detail-message');
  message.hidden = !text;
  message.textContent = text || '';
  message.classList.toggle('is-error', isError);
}

function setError(element, text) {
  element.hidden = !text;
  element.textContent = text || '';
}

function formatDate(value) {
  if (!value) return '–';
  const date = new Date(value);
  if (Number.isNaN(date.getTime())) return '–';
  return date.toLocaleString('de-DE', { dateStyle: 'short', timeStyle: 'short' });
}

function node(tag, className, text) {
  const element = document.createElement(tag);
  if (className) element.className = className;
  if (text != null) element.textContent = text;
  return element;
}

function statusBadge(idea) {
  return node('span', `badge status-badge status-${idea.status}`, idea.status_label);
}

function initPriorityPickers() {
  const idea = ideaState.idea;
  if (!idea) return;

  if (!priorityPickers.employee) {
    priorityPickers.employee = window.priorities.picker($('employee-priority-picker'), {
      scale: ideaState.scale,
      label: 'Mitarbeiter-Priorität',
    });
  } else {
    priorityPickers.employee.setScale(ideaState.scale);
  }
  priorityPickers.employee.setValue(idea.employee_priority);

  if (!priorityPickers.supervisor) {
    priorityPickers.supervisor = window.priorities.picker($('supervisor-priority-picker'), {
      scale: ideaState.scale,
      label: 'Vorgesetzten-Priorität',
    });
  } else {
    priorityPickers.supervisor.setScale(ideaState.scale);
  }
  priorityPickers.supervisor.setValue(idea.supervisor_priority);
}

function renderContent() {
  const content = $('idea-content');
  content.replaceChildren();
  const idea = ideaState.idea;
  if (!idea) return;

  const header = node('div', 'idea-detail-head');
  const titleWrap = node('div', 'idea-detail-title');
  titleWrap.append(node('h1', '', idea.title), statusBadge(idea));
  header.append(titleWrap);

  const meta = node('div', 'idea-detail-meta');
  meta.append(
    node('span', '', `von ${idea.signature_name}`),
    node('span', '', `Kategorie: ${idea.category}`),
    node('span', '', `Eingereicht ${formatDate(idea.signed_at)}`),
    node('span', '', `Geändert ${formatDate(idea.updated_at)}`),
    node('span', '', idea.comment_count === 1 ? '1 Kommentar' : `${idea.comment_count} Kommentare`),
  );

  const description = node('p', 'idea-detail-description', idea.description);
  const priorities = node('div', 'idea-detail-priorities');
  const employee = document.createElement('div');
  const supervisor = document.createElement('div');
  window.priorities.render(employee, idea.employee_priority, ideaState.scale, 'Mitarbeiter');
  window.priorities.render(supervisor, idea.supervisor_priority, ideaState.scale, 'Vorgesetzter');
  priorities.append(employee, supervisor);

  content.append(header, meta, description, priorities);
  if (window.priorities.strongDeviation(idea.employee_priority, idea.supervisor_priority, ideaState.scale)) {
    content.append(node('span', 'deviation-badge', 'Starke Abweichung'));
  }

  document.title = `${idea.title} · Ideenboard · Werkstatt-Hub`;
}

function renderComments() {
  const list = $('comments-list');
  list.replaceChildren();
  ideaState.comments.forEach((comment) => {
    const article = node('article', 'comment');
    const head = node('div', 'comment-head');
    head.append(
      node('strong', '', comment.signature_name),
      node('span', '', formatDate(comment.signed_at)),
    );
    article.append(head, node('p', 'comment-body', comment.body));
    list.append(article);
  });
  $('comments-empty').hidden = ideaState.comments.length !== 0;
}

function render() {
  const idea = ideaState.idea;
  if (!idea) return;
  renderContent();
  renderComments();

  $('edit-panel').hidden = !ideaState.can.edit;
  $('idea-detail').setAttribute('aria-busy', 'false');

  if (ideaState.can.edit) {
    $('edit-title-input').value = idea.title;
    $('edit-category').value = idea.category;
    $('edit-status').value = idea.status;
    $('edit-status').disabled = !ideaState.can.change_status;
    $('edit-description').value = idea.description;
  }

  const showPriority = ideaState.can.employee_priority || ideaState.can.supervisor_priority;
  $('priority-panel').hidden = !showPriority;
  $('employee-priority-row').hidden = !ideaState.can.employee_priority;
  $('supervisor-priority-row').hidden = !ideaState.can.supervisor_priority;
  initPriorityPickers();

  $('comment-form').hidden = !ideaState.can.comment;
  $('comment-hint').hidden = ideaState.can.comment;
}

async function loadDetail() {
  setError($('detail-error'), '');
  $('idea-detail').setAttribute('aria-busy', 'true');
  try {
    const data = await request(`/api/ideas/${ideaState.id}`);
    ideaState.idea = data.idea;
    ideaState.comments = Array.isArray(data.comments) ? data.comments : [];
    ideaState.can = data.can || {};
    ideaState.scale = data.priority_scale || ideaState.scale;
    render();
  } catch (error) {
    $('idea-detail').setAttribute('aria-busy', 'false');
    setError($('detail-error'), error.message);
    ['edit-panel', 'priority-panel'].forEach((id) => {
      $(id).hidden = true;
    });
    $('comment-form').hidden = true;
    $('comment-hint').hidden = true;
  }
}

$('edit-form').addEventListener('submit', async (event) => {
  event.preventDefault();
  const button = event.submitter || $('edit-form').querySelector('button[type="submit"]');
  button.disabled = true;
  setError($('edit-error'), '');
  try {
    await request(`/api/ideas/${ideaState.id}`, {
      method: 'PUT',
      body: JSON.stringify({
        title: $('edit-title-input').value.trim(),
        description: $('edit-description').value.trim(),
        category: $('edit-category').value.trim(),
        status: $('edit-status').value,
        version: ideaState.idea.version,
      }),
    });
    setMessage('Idee gespeichert.');
    await loadDetail();
  } catch (error) {
    setError($('edit-error'), error.message);
  } finally {
    button.disabled = false;
  }
});

async function savePriority(kind) {
  const employee = kind === 'employee';
  const picker = priorityPickers[employee ? 'employee' : 'supervisor'];
  const button = $(employee ? 'save-employee-priority' : 'save-supervisor-priority');
  const value = picker ? picker.getValue() : null;
  button.disabled = true;
  setError($('priority-error'), '');
  try {
    await request(`/api/ideas/${ideaState.id}/${employee ? 'employee' : 'supervisor'}-priority`, {
      method: 'PUT',
      body: JSON.stringify({ value, version: ideaState.idea.version }),
    });
    setMessage('Priorität gespeichert.');
    await loadDetail();
  } catch (error) {
    setError($('priority-error'), error.message);
  } finally {
    button.disabled = false;
  }
}

$('save-employee-priority').addEventListener('click', () => savePriority('employee'));
$('save-supervisor-priority').addEventListener('click', () => savePriority('supervisor'));

$('comment-form').addEventListener('submit', async (event) => {
  event.preventDefault();
  const button = event.submitter || $('comment-form').querySelector('button[type="submit"]');
  button.disabled = true;
  setError($('comment-error'), '');
  try {
    await request(`/api/ideas/${ideaState.id}/comments`, {
      method: 'POST',
      body: JSON.stringify({ body: $('comment-body').value.trim() }),
    });
    $('comment-body').value = '';
    setMessage('Kommentar gespeichert.');
    await loadDetail();
  } catch (error) {
    setError($('comment-error'), error.message);
  } finally {
    button.disabled = false;
  }
});

document.addEventListener('actor-changed', () => {
  loadDetail();
});

const requestedID = Number(new URLSearchParams(window.location.search).get('id'));
if (Number.isInteger(requestedID) && requestedID > 0) {
  ideaState.id = requestedID;
  loadDetail();
} else {
  $('idea-detail').setAttribute('aria-busy', 'false');
  setError($('detail-error'), 'Diese Idee konnte nicht gefunden werden.');
}
