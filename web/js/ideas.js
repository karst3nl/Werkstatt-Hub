'use strict';

const state = {
  actor: null,
  users: [],
  ideas: [],
  categories: [],
  scale: { min: 1, max: 5 },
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
  const message = $('ideas-message');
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

function excerpt(value) {
  const text = String(value || '').trim();
  return text.length > 180 ? `${text.slice(0, 177)}…` : text;
}

function statusBadge(idea) {
  const badge = document.createElement('span');
  badge.className = `badge status-badge status-${idea.status}`;
  badge.textContent = idea.status_label;
  return badge;
}

function priorityFilter(select, scale) {
  const current = select.value;
  select.replaceChildren();
  const all = document.createElement('option');
  all.value = '';
  all.textContent = 'Alle';
  select.append(all);
  const none = document.createElement('option');
  none.value = 'none';
  none.textContent = 'Noch nicht gesetzt';
  select.append(none);
  for (let value = scale.min; value <= scale.max; value += 1) {
    const option = document.createElement('option');
    option.value = String(value);
    option.textContent = String(value);
    select.append(option);
  }
  if ([...select.options].some((option) => option.value === current)) {
    select.value = current;
  }
}

function populatePriorityFilters() {
  priorityFilter($('filter-employee'), state.scale);
  priorityFilter($('filter-supervisor'), state.scale);
}

function populateCategories() {
  const filter = $('filter-category');
  const current = filter.value;
  filter.replaceChildren();
  const all = document.createElement('option');
  all.value = '';
  all.textContent = 'Alle';
  filter.append(all);
  state.categories.forEach((category) => {
    const option = document.createElement('option');
    option.value = category;
    option.textContent = category;
    filter.append(option);
  });
  if ([...filter.options].some((option) => option.value === current)) filter.value = current;

  const list = $('category-list');
  list.replaceChildren();
  state.categories.forEach((category) => {
    const option = document.createElement('option');
    option.value = category;
    list.append(option);
  });
}

function populateAuthors(users) {
  const select = $('create-author');
  const current = select.value;
  select.replaceChildren();
  const empty = document.createElement('option');
  empty.value = '';
  empty.textContent = 'Bitte wählen';
  select.append(empty);
  users.forEach((user) => {
    const option = document.createElement('option');
    option.value = String(user.id);
    option.textContent = `${user.name} (${user.role_label})`;
    select.append(option);
  });
  if ([...select.options].some((option) => option.value === current)) select.value = current;
}

function ideaCard(idea) {
  const card = document.createElement('a');
  card.className = 'idea-card';
  card.href = `/idea.html?id=${idea.id}`;

  const header = document.createElement('div');
  header.className = 'idea-card-head';
  const category = document.createElement('span');
  category.className = 'idea-category';
  category.textContent = idea.category;
  header.append(category, statusBadge(idea));

  const title = document.createElement('h2');
  title.textContent = idea.title;

  const description = document.createElement('p');
  description.className = 'idea-description';
  description.textContent = excerpt(idea.description);

  const priorities = document.createElement('div');
  priorities.className = 'idea-priorities';
  const employee = document.createElement('div');
  const supervisor = document.createElement('div');
  window.priorities.render(employee, idea.employee_priority, state.scale, 'Mitarbeiter');
  window.priorities.render(supervisor, idea.supervisor_priority, state.scale, 'Vorgesetzter');
  priorities.append(employee, supervisor);

  const footer = document.createElement('div');
  footer.className = 'idea-card-foot';
  const author = document.createElement('span');
  author.textContent = idea.signature_name;
  const updated = document.createElement('span');
  updated.textContent = `Geändert ${formatDate(idea.updated_at)}`;
  const comments = document.createElement('span');
  comments.textContent = idea.comment_count === 1 ? '1 Kommentar' : `${idea.comment_count} Kommentare`;
  footer.append(author, updated, comments);

  card.append(header, title, description);
  if (window.priorities.strongDeviation(idea.employee_priority, idea.supervisor_priority, state.scale)) {
    const deviation = document.createElement('span');
    deviation.className = 'deviation-badge';
    deviation.textContent = 'Starke Abweichung';
    card.append(deviation);
  }
  card.append(priorities, footer);
  return card;
}

function renderIdeas() {
  const list = $('ideas-list');
  list.replaceChildren();
  state.ideas.forEach((idea) => list.append(ideaCard(idea)));
  $('ideas-empty').hidden = state.ideas.length !== 0;
  list.setAttribute('aria-busy', 'false');
}

async function loadIdeas() {
  setError($('ideas-error'), '');
  $('ideas-list').setAttribute('aria-busy', 'true');
  const params = new URLSearchParams();
  const category = $('filter-category').value;
  const status = $('filter-status').value;
  const employee = $('filter-employee').value;
  const supervisor = $('filter-supervisor').value;
  if (category) params.set('category', category);
  if (status) params.set('status', status);
  if (employee) params.set('employee_priority', employee);
  if (supervisor) params.set('supervisor_priority', supervisor);
  if ($('filter-deviation').checked) params.set('deviation', '1');
  params.set('sort', $('filter-sort').value || 'updated');

  try {
    const data = await request(`/api/ideas?${params.toString()}`);
    state.ideas = Array.isArray(data.ideas) ? data.ideas : [];
    state.categories = Array.isArray(data.categories) ? data.categories : [];
    state.scale = data.priority_scale || state.scale;
    populatePriorityFilters();
    populateCategories();
    renderIdeas();
  } catch (error) {
    $('ideas-list').setAttribute('aria-busy', 'false');
    setError($('ideas-error'), error.message);
  }
}

$('toggle-create').addEventListener('click', () => {
  const panel = $('create-panel');
  panel.hidden = !panel.hidden;
  $('toggle-create').textContent = panel.hidden ? 'Neue Idee' : 'Schließen';
  if (!panel.hidden) $('create-title-input').focus();
});

$('create-idea-form').addEventListener('submit', async (event) => {
  event.preventDefault();
  const button = event.submitter || $('create-idea-form').querySelector('button[type="submit"]');
  const authorID = Number($('create-author').value);
  if (!authorID) {
    setError($('create-error'), 'Bitte einen Ersteller auswählen.');
    return;
  }
  button.disabled = true;
  setError($('create-error'), '');
  try {
    const data = await request('/api/ideas', {
      method: 'POST',
      body: JSON.stringify({
        title: $('create-title-input').value.trim(),
        description: $('create-description').value.trim(),
        category: $('create-category').value.trim(),
        author_id: authorID,
      }),
    });
    window.location.href = `/idea.html?id=${data.idea.id}`;
  } catch (error) {
    setError($('create-error'), error.message);
  } finally {
    button.disabled = false;
  }
});

$('filter-form').addEventListener('submit', (event) => {
  event.preventDefault();
  loadIdeas();
});

$('reset-filters').addEventListener('click', () => {
  $('filter-form').reset();
  loadIdeas();
});

document.addEventListener('actor-changed', (event) => {
  state.actor = event.detail || null;
  const users = window.nameSession?.users || [];
  state.users = users;
  populateAuthors(users);
  const scale = event.detail?.priority_scale;
  if (scale) {
    state.scale = scale;
    populatePriorityFilters();
  }
});

if (window.nameSession?.users?.length) {
  state.users = window.nameSession.users;
  populateAuthors(state.users);
}
loadIdeas();
