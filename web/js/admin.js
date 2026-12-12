'use strict';

const state = {
  session: null,
  users: [],
  editingID: null,
};

const $ = (id) => document.getElementById(id);
const views = {
  login: $('login-view'),
  password: $('password-view'),
  admin: $('admin-view'),
};

class ApiError extends Error {
  constructor(message, code = '', status = 0) {
    super(message);
    this.code = code;
    this.status = status;
  }
}

function setStatus(kind, text) {
  const pill = $('admin-status');
  pill.classList.toggle('is-ok', kind === 'ok');
  pill.classList.toggle('is-error', kind === 'error');
  $('admin-status-text').textContent = text;
}

function setMessage(element, text, isError = false) {
  element.hidden = !text;
  element.textContent = text || '';
  element.classList.toggle('is-error', isError);
}

function showMessage(text, isError = false) {
  setMessage($('admin-message'), text, isError);
}

function showView(name) {
  Object.entries(views).forEach(([key, element]) => {
    element.hidden = key !== name;
  });
}

function showLogin(text = '') {
  state.session = null;
  state.editingID = null;
  const dialog = $('edit-dialog');
  if (dialog.open) dialog.close();
  showView('login');
  setStatus('', 'Nicht angemeldet');
  $('login-password').value = '';
  setMessage($('login-error'), text, Boolean(text));
  if (!$('login-name').value.trim()) $('login-name').value = 'Admin';
}

function showPasswordView(forced = false) {
  const dialog = $('edit-dialog');
  if (dialog.open) dialog.close();
  showView('password');
  setStatus('warn', 'Passwort ändern');
  $('password-help').textContent = forced
    ? 'Das Startpasswort muss vor der Benutzerverwaltung geändert werden.'
    : 'Bitte bestätige dein aktuelles Passwort und lege ein neues fest.';
  $('password-back').hidden = forced;
  $('password-error').hidden = true;
  $('current-password').value = '';
  $('new-password').value = '';
  $('repeat-password').value = '';
  $('current-password').focus();
}

function showAdminView() {
  showView('admin');
  setStatus('ok', `Angemeldet: ${state.session.user.name}`);
  showMessage('');
  loadUsers().catch((error) => handleError($('users-error'), error));
}

function applySession(data) {
  state.session = data && data.authenticated ? data : null;
  if (!state.session) {
    showLogin();
    return;
  }
  if (state.session.must_change_password) {
    showPasswordView(true);
    return;
  }
  showAdminView();
}

async function api(path, options = {}) {
  const headers = new Headers(options.headers || {});
  headers.set('Accept', 'application/json');
  if (options.body && !headers.has('Content-Type')) {
    headers.set('Content-Type', 'application/json');
  }
  const method = (options.method || 'GET').toUpperCase();
  if (state.session?.csrf_token && method !== 'GET' && method !== 'HEAD') {
    headers.set('X-CSRF-Token', state.session.csrf_token);
  }

  let response;
  try {
    response = await fetch(path, {
      ...options,
      method,
      headers,
      credentials: 'same-origin',
      cache: 'no-store',
    });
  } catch (error) {
    throw new ApiError('Der lokale Dienst ist nicht erreichbar.', 'network', 0);
  }

  if (response.status === 401 && path !== '/api/admin/login') {
    showLogin('Die Sitzung ist abgelaufen. Bitte erneut anmelden.');
    setStatus('error', 'Anmeldung erforderlich');
    throw new ApiError('Anmeldung erforderlich.', 'unauthorized', 401);
  }
  if (response.status === 204) return null;

  let data = {};
  try {
    data = await response.json();
  } catch (error) {
    data = {};
  }
  if (!response.ok) {
    if (data.code === 'password_change_required') {
      showPasswordView(true);
    }
    throw new ApiError(data.error || `Anfrage fehlgeschlagen (${response.status}).`, data.code, response.status);
  }
  return data;
}

function handleError(element, error) {
  if (error instanceof ApiError && error.code === 'unauthorized') return;
  setMessage(element, error.message || 'Unbekannter Fehler.', true);
}

function formatDate(value) {
  if (!value) return '–';
  const date = new Date(value);
  if (Number.isNaN(date.getTime())) return '–';
  return date.toLocaleString('de-DE', { dateStyle: 'short', timeStyle: 'short' });
}

function randomPassword() {
  const alphabet = 'ABCDEFGHJKLMNPQRSTUVWXYZabcdefghijkmnopqrstuvwxyz23456789';
  const values = new Uint32Array(20);
  crypto.getRandomValues(values);
  return Array.from(values, (value) => alphabet[value % alphabet.length]).join('');
}

function badge(text, kind = '') {
  const element = document.createElement('span');
  element.className = `badge${kind ? ` ${kind}` : ''}`;
  element.textContent = text;
  return element;
}

function passwordBadge(user) {
  if (user.role !== 'admin') return badge('Namenssitzung');
  if (!user.has_password) return badge('Kein Passwort', 'warn');
  if (user.must_change_password) return badge('Startpasswort offen', 'warn');
  return badge('Passwort gesetzt', 'ok');
}

function userRow(user) {
  const row = document.createElement('tr');

  const name = document.createElement('td');
  const strong = document.createElement('strong');
  strong.textContent = user.name;
  name.append(strong);

  const role = document.createElement('td');
  role.textContent = user.role_label;

  const type = document.createElement('td');
  type.textContent = user.employee_type_label || '–';

  const status = document.createElement('td');
  status.append(badge(user.active ? 'Aktiv' : 'Inaktiv', user.active ? 'ok' : 'off'));

  const password = document.createElement('td');
  password.append(passwordBadge(user));

  const lastLogin = document.createElement('td');
  lastLogin.textContent = formatDate(user.last_login_at);

  const actions = document.createElement('td');
  const actionWrap = document.createElement('div');
  actionWrap.className = 'row-actions';

  const edit = document.createElement('button');
  edit.type = 'button';
  edit.className = 'button secondary small';
  edit.textContent = 'Bearbeiten';
  edit.dataset.action = 'edit';
  edit.dataset.id = String(user.id);
  actionWrap.append(edit);

  if (user.id !== state.session.user.id) {
    const remove = document.createElement('button');
    remove.type = 'button';
    remove.className = 'button danger small';
    remove.textContent = 'Löschen';
    remove.dataset.action = 'delete';
    remove.dataset.id = String(user.id);
    actionWrap.append(remove);
  }

  actions.append(actionWrap);
  row.append(name, role, type, status, password, lastLogin, actions);
  return row;
}

function renderUsers() {
  const rows = $('user-rows');
  rows.replaceChildren();
  state.users.forEach((user) => rows.append(userRow(user)));
  $('users-empty').hidden = state.users.length !== 0;
}

async function loadUsers() {
  setMessage($('users-error'), '');
  const data = await api('/api/admin/users');
  state.users = Array.isArray(data.users) ? data.users : [];
  renderUsers();
}

function typeOptions(role) {
  if (role === 'mitarbeiter') {
    return [['azubi', 'Azubi'], ['geselle', 'Geselle']];
  }
  return [['buero', 'Büro']];
}

function syncTypeSelect(select, role, selected) {
  const current = selected || select.value;
  const options = typeOptions(role);
  select.replaceChildren();
  options.forEach(([value, label]) => {
    const option = document.createElement('option');
    option.value = value;
    option.textContent = label;
    select.append(option);
  });
  const fallback = role === 'mitarbeiter' ? 'geselle' : 'buero';
  select.value = options.some(([value]) => value === current) ? current : fallback;
}

function syncCreatePassword() {
  const isAdmin = $('create-role').value === 'admin';
  $('create-password-wrap').hidden = !isAdmin;
  $('create-password').required = isAdmin;
  syncTypeSelect($('create-type'), $('create-role').value, $('create-type').value);
}

function openEdit(user) {
  const isSelf = user.id === state.session.user.id;
  state.editingID = user.id;
  $('edit-name').value = user.name;
  $('edit-role').value = user.role;
  syncTypeSelect($('edit-type'), user.role, user.employee_type);
  $('edit-active').checked = user.active;
  $('edit-role').disabled = isSelf;
  $('edit-active').disabled = isSelf;
  $('edit-password').value = '';
  $('edit-hint').textContent = isSelf
    ? 'Eigenes Konto: Passwort über „Passwort ändern“ bearbeiten.'
    : `${user.role_label} · ${user.has_password ? 'Passwort gesetzt' : 'kein Passwort'}`;
  syncEditPassword();
  setMessage($('edit-error'), '');
  const dialog = $('edit-dialog');
  if (typeof dialog.showModal === 'function') {
    dialog.showModal();
  } else {
    dialog.setAttribute('open', '');
  }
}

function syncEditPassword() {
  const user = state.users.find((current) => current.id === state.editingID);
  const isAdmin = $('edit-role').value === 'admin';
  const isSelf = Boolean(user) && user.id === state.session.user.id;
  $('edit-password-wrap').hidden = !isAdmin || isSelf;
  $('edit-password').required = isAdmin && !isSelf && Boolean(user) && !user.has_password;
}

async function deleteUser(user) {
  if (!window.confirm(`Benutzer „${user.name}“ wirklich löschen?`)) return;
  try {
    await api(`/api/admin/users/${user.id}`, { method: 'DELETE' });
    await loadUsers();
    showMessage(`Benutzer „${user.name}“ wurde gelöscht.`);
  } catch (error) {
    handleError($('users-error'), error);
  }
}

$('login-form').addEventListener('submit', async (event) => {
  event.preventDefault();
  const button = event.submitter || $('login-form').querySelector('button[type="submit"]');
  button.disabled = true;
  setMessage($('login-error'), '');
  try {
    const data = await api('/api/admin/login', {
      method: 'POST',
      body: JSON.stringify({
        name: $('login-name').value.trim(),
        password: $('login-password').value,
      }),
    });
    $('login-password').value = '';
    applySession(data);
  } catch (error) {
    handleError($('login-error'), error);
    setStatus('error', 'Anmeldung fehlgeschlagen');
  } finally {
    button.disabled = false;
  }
});

$('password-form').addEventListener('submit', async (event) => {
  event.preventDefault();
  const button = event.submitter || $('password-form').querySelector('button[type="submit"]');
  const next = $('new-password').value;
  const repeat = $('repeat-password').value;
  setMessage($('password-error'), '');
  if (next !== repeat) {
    setMessage($('password-error'), 'Die neuen Passwörter stimmen nicht überein.', true);
    return;
  }
  if (next.length < 12) {
    setMessage($('password-error'), 'Das neue Passwort muss mindestens 12 Zeichen haben.', true);
    return;
  }
  button.disabled = true;
  try {
    const data = await api('/api/admin/password', {
      method: 'POST',
      body: JSON.stringify({
        current_password: $('current-password').value,
        new_password: next,
      }),
    });
    $('password-form').reset();
    applySession(data);
    showMessage('Passwort geändert.');
  } catch (error) {
    handleError($('password-error'), error);
  } finally {
    button.disabled = false;
  }
});

$('password-back').addEventListener('click', () => {
  if (state.session) showAdminView();
});

$('change-own-password').addEventListener('click', () => showPasswordView(false));

$('logout').addEventListener('click', async () => {
  try {
    await api('/api/admin/logout', { method: 'POST' });
  } catch (error) {
    // Die lokale Sitzung wird trotzdem verworfen.
  }
  showLogin();
});

$('create-role').addEventListener('change', syncCreatePassword);

$('generate-create-password').addEventListener('click', () => {
  $('create-password').value = randomPassword();
  $('create-password').focus();
});

$('create-user-form').addEventListener('submit', async (event) => {
  event.preventDefault();
  const button = event.submitter || $('create-user-form').querySelector('button[type="submit"]');
  const role = $('create-role').value;
  const password = role === 'admin' ? $('create-password').value : '';
  if (role === 'admin' && password.length < 12) {
    setMessage($('create-error'), 'Für einen Admin ist ein temporäres Passwort mit mindestens 12 Zeichen erforderlich.', true);
    return;
  }
  button.disabled = true;
  setMessage($('create-error'), '');
  try {
    const user = await api('/api/admin/users', {
      method: 'POST',
      body: JSON.stringify({
        name: $('create-name').value.trim(),
        role,
        employee_type: $('create-type').value,
        password,
      }),
    });
    const note = role === 'admin'
      ? `Benutzer „${user.name}“ angelegt. Temporäres Passwort: ${password}`
      : `Benutzer „${user.name}“ angelegt.`;
    $('create-user-form').reset();
    syncCreatePassword();
    syncTypeSelect($('create-type'), $('create-role').value, 'geselle');
    await loadUsers();
    showMessage(note);
  } catch (error) {
    handleError($('create-error'), error);
  } finally {
    button.disabled = false;
  }
});

$('reload-users').addEventListener('click', () => {
  loadUsers().catch((error) => handleError($('users-error'), error));
});

$('user-rows').addEventListener('click', (event) => {
  const button = event.target.closest('button[data-action]');
  if (!button) return;
  const user = state.users.find((current) => current.id === Number(button.dataset.id));
  if (!user) return;
  if (button.dataset.action === 'edit') openEdit(user);
  if (button.dataset.action === 'delete') deleteUser(user);
});

$('edit-role').addEventListener('change', () => {
  syncEditPassword();
  syncTypeSelect($('edit-type'), $('edit-role').value, $('edit-type').value);
});

$('generate-edit-password').addEventListener('click', () => {
  $('edit-password').value = randomPassword();
  $('edit-password').focus();
});

$('edit-cancel').addEventListener('click', () => {
  $('edit-dialog').close();
});

$('edit-form').addEventListener('submit', async (event) => {
  event.preventDefault();
  const user = state.users.find((current) => current.id === state.editingID);
  if (!user) return;
  const role = $('edit-role').value;
  const isSelf = user.id === state.session.user.id;
  const password = role === 'admin' && !isSelf ? $('edit-password').value : '';
  if (role === 'admin' && !isSelf && !user.has_password && password.length < 12) {
    setMessage($('edit-error'), 'Für diesen Admin ist ein neues Passwort erforderlich.', true);
    return;
  }
  if (password && password.length < 12) {
    setMessage($('edit-error'), 'Ein neues Passwort muss mindestens 12 Zeichen haben.', true);
    return;
  }
  const button = event.submitter || $('edit-form').querySelector('button[type="submit"]');
  button.disabled = true;
  setMessage($('edit-error'), '');
  try {
    const updated = await api(`/api/admin/users/${user.id}`, {
      method: 'PUT',
      body: JSON.stringify({
        name: $('edit-name').value.trim(),
        role,
        employee_type: $('edit-type').value,
        active: $('edit-active').checked,
        password,
      }),
    });
    $('edit-dialog').close();
    if (updated.id === state.session.user.id) {
      state.session.user.name = updated.name;
      setStatus('ok', `Angemeldet: ${updated.name}`);
    }
    await loadUsers();
    showMessage(password
      ? `Benutzer „${updated.name}“ gespeichert. Passwort wurde zurückgesetzt.`
      : `Benutzer „${updated.name}“ gespeichert.`);
  } catch (error) {
    handleError($('edit-error'), error);
  } finally {
    button.disabled = false;
  }
});

syncCreatePassword();
syncTypeSelect($('create-type'), 'mitarbeiter', 'geselle');

api('/api/admin/session')
  .then(applySession)
  .catch((error) => {
    if (error instanceof ApiError && error.code === 'unauthorized') return;
    showLogin();
    setMessage($('login-error'), error.message, true);
    setStatus('error', 'Nicht erreichbar');
  });
