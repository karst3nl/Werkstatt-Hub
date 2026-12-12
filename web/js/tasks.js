'use strict';

const taskState = {
  tasks: [],
  scale: { min: 1, max: 5 },
  mine: false,
  actor: null,
  createPicker: null,
};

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
  const message = $('tasks-message');
  message.hidden = !text;
  message.textContent = text || '';
  message.classList.toggle('is-error', isError);
}

function setError(element, text) {
  element.hidden = !text;
  element.textContent = text || '';
}

function node(tag, className, text) {
  const element = document.createElement(tag);
  if (className) element.className = className;
  if (text != null) element.textContent = text;
  return element;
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

function statusBadge(task) {
  return node('span', `badge status-badge status-${task.status}`, task.status_label);
}

function taskCard(task) {
  const link = document.createElement('a');
  link.className = `task-card${task.due_state === 'overdue' ? ' is-overdue' : ''}`;
  link.href = `/task.html?id=${task.id}`;

  const head = node('div', 'task-card-head');
  head.append(node('h3', '', task.title), statusBadge(task));

  const meta = node('div', 'task-card-meta');
  meta.append(
    node('span', '', `${task.assignee_name} · ${task.assignee_type_label}`),
    node('span', `task-due ${task.due_state}`, dueLabel(task)),
  );

  const priorities = node('div', 'task-card-meta');
  const employee = document.createElement('span');
  const supervisor = document.createElement('span');
  window.priorities.render(employee, task.employee_priority, taskState.scale, 'Mitarbeiter');
  window.priorities.render(supervisor, task.supervisor_priority, taskState.scale, 'Vorgesetzter');
  priorities.append(employee, supervisor);

  link.append(head, meta, priorities);
  return link;
}

function renderBoard() {
  const statuses = ['offen', 'in_arbeit', 'zur_kontrolle', 'erledigt'];
  statuses.forEach((status) => {
    const list = $(`tasks-${status}`);
    const items = taskState.tasks.filter((task) => task.status === status);
    list.replaceChildren();
    if (items.length === 0) {
      list.append(node('p', 'task-empty', 'Keine Aufgaben.'));
    } else {
      items.forEach((task) => list.append(taskCard(task)));
    }
    $(`count-${status}`).textContent = String(items.length);
  });
  $('task-board').setAttribute('aria-busy', 'false');
  $('tasks-empty').hidden = taskState.tasks.length !== 0;
}

async function loadTasks() {
  setError($('tasks-error'), '');
  $('task-board').setAttribute('aria-busy', 'true');
  try {
    const query = taskState.mine ? '?mine=1' : '';
    const data = await request(`/api/tasks${query}`);
    taskState.tasks = Array.isArray(data.tasks) ? data.tasks : [];
    taskState.scale = data.priority_scale || taskState.scale;
    renderBoard();
  } catch (error) {
    $('task-board').setAttribute('aria-busy', 'false');
    setError($('tasks-error'), error.message);
  }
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

function isSupervisor(actor) {
  const role = actor?.user?.role;
  return role === 'admin' || role === 'vorgesetzter';
}

function syncActor() {
  const actor = window.nameSession?.actor || null;
  taskState.actor = actor;
  const supervisor = isSupervisor(actor);
  $('toggle-create').hidden = !supervisor;
  if (!supervisor) $('create-panel').hidden = true;
  $('mine-toggle').hidden = actor?.user?.role !== 'mitarbeiter';
  if ($('mine-toggle').hidden && taskState.mine) {
    taskState.mine = false;
    $('mine-toggle').setAttribute('aria-pressed', 'false');
  }

  if (supervisor) {
    const users = window.nameSession?.users || [];
    const employees = users.filter((user) => user.role === 'mitarbeiter');
    const creators = users.filter(
      (user) => user.role === 'admin' || user.role === 'vorgesetzter',
    );
    fillSelect($('create-assignee'), employees, 'Bitte wählen');
    fillSelect($('create-creator'), creators, 'Bitte wählen');
    if (actor?.user?.id && creators.some((user) => user.id === actor.user.id)) {
      $('create-creator').value = String(actor.user.id);
    }
    if (!taskState.createPicker) {
      taskState.createPicker = window.priorities.picker($('create-priority-picker'), {
        scale: window.nameSession?.priorityScale || taskState.scale,
        label: 'Vorgesetzten-Priorität',
      });
    } else {
      taskState.createPicker.setScale(window.nameSession?.priorityScale || taskState.scale);
    }
  }
}

$('toggle-create').addEventListener('click', () => {
  const panel = $('create-panel');
  panel.hidden = !panel.hidden;
  if (!panel.hidden) {
    $('create-title').focus();
    syncActor();
  }
});

$('mine-toggle').addEventListener('click', () => {
  taskState.mine = !taskState.mine;
  $('mine-toggle').setAttribute('aria-pressed', taskState.mine ? 'true' : 'false');
  loadTasks();
});

$('create-task-form').addEventListener('submit', async (event) => {
  event.preventDefault();
  const button = event.submitter || $('create-task-form').querySelector('button[type="submit"]');
  button.disabled = true;
  setError($('create-error'), '');
  try {
    await request('/api/tasks', {
      method: 'POST',
      body: JSON.stringify({
        title: $('create-title').value.trim(),
        description: $('create-description').value.trim(),
        assignee_id: Number($('create-assignee').value),
        creator_id: Number($('create-creator').value),
        due_date: $('create-due').value,
        supervisor_priority: taskState.createPicker ? taskState.createPicker.getValue() : null,
      }),
    });
    $('create-task-form').reset();
    if (taskState.createPicker) taskState.createPicker.setValue(null);
    syncActor();
    $('create-panel').hidden = true;
    setMessage('Aufgabe angelegt.');
    await loadTasks();
  } catch (error) {
    setError($('create-error'), error.message);
  } finally {
    button.disabled = false;
  }
});

document.addEventListener('actor-changed', () => {
  syncActor();
  loadTasks();
});

loadTasks();
