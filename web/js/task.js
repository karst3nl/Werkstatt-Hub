'use strict';

const taskDetailState = {
  id: 0,
  task: null,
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

function formatDueDate(value) {
  const parts = String(value || '').split('-');
  if (parts.length !== 3) return value || '–';
  return `${parts[2]}.${parts[1]}.${parts[0]}`;
}

function dueLabel(task) {
  if (task.due_state === 'overdue') return `Überfällig seit ${formatDueDate(task.due_date)}`;
  if (task.due_state === 'today') return 'Heute fällig';
  if (task.due_state === 'soon') return `Bald fällig · ${formatDueDate(task.due_date)}`;
  return `Fällig ${formatDueDate(task.due_date)}`;
}

function node(tag, className, text) {
  const element = document.createElement(tag);
  if (className) element.className = className;
  if (text != null) element.textContent = text;
  return element;
}

function statusBadge(task) {
  return node('span', `badge status-badge status-${task.status}`, task.status_label);
}

function renderContent() {
  const content = $('task-content');
  content.replaceChildren();
  const task = taskDetailState.task;
  if (!task) return;

  const header = node('div', 'idea-detail-head');
  const titleWrap = node('div', 'idea-detail-title');
  titleWrap.append(node('h1', '', task.title), statusBadge(task));
  header.append(titleWrap);

  const meta = node('div', 'idea-detail-meta');
  meta.append(
    node('span', '', `Zugewiesen an ${task.assignee_name} (${task.assignee_type_label})`),
    node('span', '', `von ${task.signature_name}`),
    node('span', `task-due ${task.due_state}`, dueLabel(task)),
    node('span', '', `Eingereicht ${formatDate(task.signed_at)}`),
    node('span', '', `Geändert ${formatDate(task.updated_at)}`),
    node('span', '', task.comment_count === 1 ? '1 Kommentar' : `${task.comment_count} Kommentare`),
  );
  if (task.accepted_by_name) {
    meta.append(node('span', '', `Abgenommen von ${task.accepted_by_name} am ${formatDate(task.accepted_at)}`));
  }

  const description = node('p', 'idea-detail-description', task.description || 'Keine Beschreibung.');

  const priorities = node('div', 'idea-detail-priorities');
  const employee = document.createElement('div');
  const supervisor = document.createElement('div');
  window.priorities.render(employee, task.employee_priority, taskDetailState.scale, 'Mitarbeiter');
  window.priorities.render(supervisor, task.supervisor_priority, taskDetailState.scale, 'Vorgesetzter');
  priorities.append(employee, supervisor);

  content.append(header, meta, description, priorities);
  if (window.priorities.strongDeviation(task.employee_priority, task.supervisor_priority, taskDetailState.scale)) {
    content.append(node('span', 'deviation-badge', 'Starke Abweichung'));
  }

  document.title = `${task.title} · Aufgabenboard · Werkstatt-Hub`;
}

function fillSelect(select, users, placeholder) {
  const current = select.value;
  select.replaceChildren();
  const empty = node('option', '', placeholder);
  empty.value = '';
  select.append(empty);
  users.forEach((user) => {
    const option = node('option', '', `${user.name} (${user.employee_type_label || user.role_label})`);
    option.value = String(user.id);
    select.append(option);
  });
  if (users.some((user) => String(user.id) === current)) {
    select.value = current;
  }
  if (window.AppSelect) window.AppSelect.refresh(select);
}

function renderStatusActions() {
  const task = taskDetailState.task;
  const actions = $('status-actions');
  actions.replaceChildren();
  $('status-panel').hidden = true;
  if (!task) return;

  const buttons = [];
  const add = (label, status, style = 'secondary') => {
    const button = node('button', `button ${style}`, label);
    button.type = 'button';
    button.addEventListener('click', () => changeStatus(status, button));
    buttons.push(button);
  };

  if (task.status !== 'erledigt' && taskDetailState.can.change_status) {
    if (taskDetailState.can.accept) {
      add('Abnehmen', 'erledigt');
    }
    if (task.status !== 'offen') add('Wieder öffnen', 'offen');
    if (task.status !== 'in_arbeit') add('In Arbeit', 'in_arbeit');
    if (task.status !== 'zur_kontrolle') add('Zur Kontrolle', 'zur_kontrolle');
  } else if (taskDetailState.can.reopen) {
    add('Wieder öffnen', 'offen');
  }

  if (buttons.length === 0) return;
  $('status-panel').hidden = false;
  buttons.forEach((button) => actions.append(button));
}

async function changeStatus(status, button) {
  button.disabled = true;
  setError($('status-error'), '');
  try {
    await request(`/api/tasks/${taskDetailState.id}/status`, {
      method: 'PUT',
      body: JSON.stringify({ status, version: taskDetailState.task.version }),
    });
    setMessage('Status gespeichert.');
    await loadDetail();
  } catch (error) {
    setError($('status-error'), error.message);
  } finally {
    button.disabled = false;
  }
}

function initPriorityPickers() {
  const task = taskDetailState.task;
  if (!task) return;

  if (!priorityPickers.employee) {
    priorityPickers.employee = window.priorities.picker($('employee-priority-picker'), {
      scale: taskDetailState.scale,
      label: 'Mitarbeiter-Priorität',
    });
  } else {
    priorityPickers.employee.setScale(taskDetailState.scale);
  }
  priorityPickers.employee.setValue(task.employee_priority);

  if (!priorityPickers.supervisor) {
    priorityPickers.supervisor = window.priorities.picker($('supervisor-priority-picker'), {
      scale: taskDetailState.scale,
      label: 'Vorgesetzten-Priorität',
    });
  } else {
    priorityPickers.supervisor.setScale(taskDetailState.scale);
  }
  priorityPickers.supervisor.setValue(task.supervisor_priority);
}

function renderComments() {
  const list = $('comments-list');
  list.replaceChildren();
  taskDetailState.comments.forEach((comment) => {
    const article = node('article', 'comment');
    const head = node('div', 'comment-head');
    head.append(
      node('strong', '', comment.signature_name),
      node('span', '', formatDate(comment.signed_at)),
    );
    article.append(head, node('p', 'comment-body', comment.body));
    list.append(article);
  });
  $('comments-empty').hidden = taskDetailState.comments.length !== 0;
}

function render() {
  const task = taskDetailState.task;
  if (!task) return;
  renderContent();
  renderStatusActions();
  renderComments();

  $('task-detail').setAttribute('aria-busy', 'false');
  $('edit-panel').hidden = !taskDetailState.can.edit;

  if (taskDetailState.can.edit) {
    $('edit-title-input').value = task.title;
    $('edit-due').value = task.due_date;
    $('edit-description').value = task.description;
    const users = window.nameSession?.users || [];
    const employees = users.filter((user) => user.role === 'mitarbeiter');
    if (!employees.some((user) => user.id === task.assignee_id)) {
      employees.unshift({
        id: task.assignee_id,
        name: task.assignee_name,
        employee_type_label: task.assignee_type_label,
      });
    }
    fillSelect($('edit-assignee'), employees, 'Bitte wählen');
    $('edit-assignee').value = String(task.assignee_id);
    if (window.AppSelect) window.AppSelect.refresh($('edit-assignee'));
  }

  const showPriority = taskDetailState.can.employee_priority || taskDetailState.can.supervisor_priority;
  $('priority-panel').hidden = !showPriority;
  $('employee-priority-row').hidden = !taskDetailState.can.employee_priority;
  $('supervisor-priority-row').hidden = !taskDetailState.can.supervisor_priority;
  initPriorityPickers();

  $('comment-form').hidden = !taskDetailState.can.comment;
  $('comment-hint').hidden = taskDetailState.can.comment;
}

async function loadDetail() {
  setError($('detail-error'), '');
  $('task-detail').setAttribute('aria-busy', 'true');
  try {
    const data = await request(`/api/tasks/${taskDetailState.id}`);
    taskDetailState.task = data.task;
    taskDetailState.comments = Array.isArray(data.comments) ? data.comments : [];
    taskDetailState.can = data.can || {};
    taskDetailState.scale = data.priority_scale || taskDetailState.scale;
    render();
  } catch (error) {
    $('task-detail').setAttribute('aria-busy', 'false');
    setError($('detail-error'), error.message);
    ['edit-panel', 'priority-panel', 'status-panel'].forEach((id) => {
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
    await request(`/api/tasks/${taskDetailState.id}`, {
      method: 'PUT',
      body: JSON.stringify({
        title: $('edit-title-input').value.trim(),
        description: $('edit-description').value.trim(),
        assignee_id: Number($('edit-assignee').value),
        due_date: $('edit-due').value,
        version: taskDetailState.task.version,
      }),
    });
    setMessage('Aufgabe gespeichert.');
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
    await request(`/api/tasks/${taskDetailState.id}/${employee ? 'employee' : 'supervisor'}-priority`, {
      method: 'PUT',
      body: JSON.stringify({ value, version: taskDetailState.task.version }),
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
    await request(`/api/tasks/${taskDetailState.id}/comments`, {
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
  taskDetailState.id = requestedID;
  loadDetail();
} else {
  $('task-detail').setAttribute('aria-busy', 'false');
  setError($('detail-error'), 'Diese Aufgabe konnte nicht gefunden werden.');
}
