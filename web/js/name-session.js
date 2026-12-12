'use strict';

(function () {
  const state = { actor: null, users: [] };
  let root = null;
  let dialog = null;
  let select = null;
  let dialogError = null;
  let dialogSave = null;

  async function request(path, options = {}) {
    const headers = new Headers(options.headers || {});
    headers.set('Accept', 'application/json');
    if (options.body && !headers.has('Content-Type')) {
      headers.set('Content-Type', 'application/json');
    }
    const method = (options.method || 'GET').toUpperCase();
    if (state.actor?.csrf_token && method !== 'GET' && method !== 'HEAD') {
      headers.set('X-CSRF-Token', state.actor.csrf_token);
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

  function element(tag, className, text) {
    const node = document.createElement(tag);
    if (className) node.className = className;
    if (text != null) node.textContent = text;
    return node;
  }

  function render() {
    if (!root) return;
    root.replaceChildren();
    if (state.actor) {
      const kind = state.actor.kind === 'admin' ? 'Admin' : 'Name';
      root.append(element('span', 'name-session-label', `${kind}: ${state.actor.user.name}`));
      if (state.actor.kind === 'admin') {
        const link = element('a', 'button secondary small', 'Administration');
        link.href = '/admin.html';
        root.append(link);
      } else {
        const change = element('button', 'button secondary small', 'Name ändern');
        change.type = 'button';
        change.addEventListener('click', openDialog);
        const clear = element('button', 'button secondary small', 'Abmelden');
        clear.type = 'button';
        clear.addEventListener('click', clearName);
        root.append(change, clear);
      }
      return;
    }
    root.append(element('span', 'name-session-label', 'Kein Name gewählt.'));
    const choose = element('button', 'button secondary small', 'Name wählen');
    choose.type = 'button';
    choose.addEventListener('click', openDialog);
    root.append(choose);
  }

  function ensureDialog() {
    if (dialog) return;
    dialog = element('dialog', 'admin-dialog name-dialog');
    const form = document.createElement('form');
    const title = element('h2', '', 'Name wählen');
    const hint = element('p', 'muted', 'Der Name gilt für Kommentare, Bewertungen und Bearbeitungen. Es ist keine Passwortanmeldung.');
    const label = element('label', '', 'Name');
    label.htmlFor = 'name-session-select';
    select = document.createElement('select');
    select.id = 'name-session-select';
    dialogError = element('p', 'error');
    dialogError.hidden = true;
    const actions = element('div', 'dialog-actions');
    const cancel = element('button', 'button secondary', 'Abbrechen');
    cancel.type = 'button';
    cancel.addEventListener('click', () => dialog.close());
    dialogSave = element('button', 'button', 'Übernehmen');
    dialogSave.type = 'submit';
    actions.append(cancel, dialogSave);
    form.append(title, hint, label, select, dialogError, actions);
    dialog.append(form);
    document.body.append(dialog);

    form.addEventListener('submit', async (event) => {
      event.preventDefault();
      const userId = Number(select.value);
      if (!userId) {
        showDialogError('Bitte einen Namen wählen.');
        return;
      }
      dialogSave.disabled = true;
      try {
        state.actor = await request('/api/session/name', {
          method: 'POST',
          body: JSON.stringify({ user_id: userId }),
        });
        dialog.close();
        await load();
      } catch (error) {
        showDialogError(error.message);
      } finally {
        dialogSave.disabled = false;
      }
    });
  }

  function showDialogError(text) {
    dialogError.hidden = !text;
    dialogError.textContent = text || '';
  }

  function openDialog() {
    ensureDialog();
    select.replaceChildren();
    const empty = element('option', '', 'Bitte wählen');
    empty.value = '';
    select.append(empty);
    state.users
      .filter((user) => user.role !== 'admin')
      .forEach((user) => {
        const option = element('option', '', `${user.name} (${user.employee_type_label || user.role_label})`);
        option.value = String(user.id);
        select.append(option);
      });
    if (select.options.length === 1) {
      showDialogError('Noch keine Mitarbeiter oder Vorgesetzten angelegt. Ein Admin kann sie unter Administration anlegen.');
    } else {
      showDialogError('');
    }
    select.value = state.actor?.kind === 'name' ? String(state.actor.user.id) : '';
    dialog.showModal();
  }

  async function clearName() {
    try {
      await request('/api/session/name', { method: 'DELETE' });
    } catch (error) {
      // Die Anzeige wird trotzdem zurückgesetzt.
    }
    await load();
  }

  async function load() {
    const [actorData, usersData] = await Promise.all([
      request('/api/session/actor'),
      request('/api/users'),
    ]);
    state.actor = actorData.authenticated ? actorData : null;
    state.users = Array.isArray(usersData.users) ? usersData.users : [];
    render();
    document.dispatchEvent(new CustomEvent('actor-changed', { detail: state.actor }));
  }

  function init() {
    root = document.getElementById('name-session');
    if (!root) return;
    load().catch((error) => {
      root.replaceChildren();
      root.append(element('span', 'name-session-label', 'Name konnte nicht geladen werden.'));
      console.error(error);
    });
  }

  window.nameSession = {
    load,
    get actor() {
      return state.actor;
    },
    get users() {
      return state.users;
    },
    get csrf() {
      return state.actor?.csrf_token || '';
    },
    get priorityScale() {
      return state.actor?.priority_scale || { min: 1, max: 5 };
    },
  };

  if (document.readyState === 'loading') {
    document.addEventListener('DOMContentLoaded', init);
  } else {
    init();
  }
})();
