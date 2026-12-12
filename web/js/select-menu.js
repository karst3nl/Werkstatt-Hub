'use strict';
/*
 * Werkstatt-Hub Select – einheitliches Dropdown für native <select>-Elemente.
 *
 * Ansatz (progressive enhancement):
 * - Das native <select> bleibt unverändert im Formular und ist weiterhin die
 *   einzige Datenquelle für value, name, required, disabled, Labels,
 *   Formularvalidierung und serverseitige Auswertung. Es wird NICHT durch ein
 *   verstecktes Input ersetzt.
 * - Nur die Darstellung des geschlossenen Controls wird per CSS angepasst
 *   (eigener Chevron, App-Farben/-Fokusring). Das native Popup wird bei
 *   Zeigerbedienung unterdrückt; stattdessen erscheint eine eigene Listbox.
 * - Die Listbox lebt in der Top-Layer (Popover API), damit sie nicht von
 *   Dialogen, Tabellen, overflow-Containern oder der fixen Taskleiste
 *   abgeschnitten wird. Ohne Popover-Unterstützung wird ein fixes Element am
 *   <body> verwendet; Selects in Dialogen bleiben dann bewusst nativ, damit
 *   nichts kaputt geht.
 * - Der Fokus bleibt auf dem nativen Select. Die Listbox wird über
 *   aria-activedescendant gesteuert (Combobox-Pattern), nicht per Fokuswechsel.
 *   Dadurch funktionieren Tab-Reihenfolge, Label-Zuordnung und Screenreader
 *   so nah wie möglich am nativen Verhalten.
 * - Änderungen an Optionen (new Option, replaceChildren, fillSelect, value,
 *   disabled, required, multiple/size) werden per MutationObserver erkannt.
 *   Die Listbox wird bei jedem Öffnen frisch aus dem Select aufgebaut.
 *
 * Öffentliche API:
 *   window.AppSelect.enhance(root)   – alle Selects unterhalb von root erfassen
 *   window.AppSelect.refresh(select) – ein Select neu synchronisieren
 */
(() => {
  if (window.AppSelect) return;

  const ENHANCED_CLASS = 'app-select-enhanced';
  const OPEN_CLASS = 'app-select-open';
  const MENU_CLASS = 'app-select-menu';
  const OPTION_CLASS = 'app-select-option';
  const GROUP_CLASS = 'app-select-group';
  const GROUP_LABEL_CLASS = 'app-select-group-label';
  const EMPTY_CLASS = 'app-select-empty';

  const supportsPopover = typeof HTMLElement !== 'undefined'
    && typeof HTMLElement.prototype.showPopover === 'function';

  const states = new WeakMap();      // select -> Zustand
  const enhanced = new Set();        // alle aktuell erweiterten Selects (für Aufräumen)
  let menuSeq = 0;
  let openState = null;              // höchstens eine offene Listbox
  let positionFrame = 0;
  let sweepTimer = 0;
  let suppressDialogCancelUntil = 0;

  const now = () => (typeof performance !== 'undefined' && performance.now ? performance.now() : Date.now());

  function asElement(target) {
    return target instanceof Element ? target : (target && target.parentElement) || null;
  }

  function optionIsDisabled(option) {
    if (!option || option.disabled) return true;
    const parent = option.parentElement;
    return parent instanceof HTMLOptGroupElement && parent.disabled;
  }

  function optionText(option) {
    return String(option.label || option.text || option.value || '')
      .replace(/\s+/g, ' ')
      .trim();
  }

  function navigableIndices(state) {
    const result = [];
    const options = state.select.options;
    for (let index = 0; index < options.length; index += 1) {
      const option = options[index];
      if (!option || option.hidden || optionIsDisabled(option)) continue;
      if (!state.optionEls[index]) continue;
      result.push(index);
    }
    return result;
  }

  function labelText(select) {
    const ariaLabel = select.getAttribute('aria-label');
    if (ariaLabel) return ariaLabel.replace(/\s+/g, ' ').trim();

    const labelledBy = select.getAttribute('aria-labelledby');
    if (labelledBy) {
      return labelledBy.split(/\s+/)
        .map(id => document.getElementById(id)?.textContent || '')
        .join(' ')
        .replace(/\s+/g, ' ')
        .trim();
    }

    let label = null;
    if (select.labels && select.labels.length) label = select.labels[0];
    if (!label) label = select.closest('label');
    if (!label) return '';

    // Label-Text ohne den Textinhalt des Selects (der enthält alle Optionen).
    const clone = label.cloneNode(true);
    clone.querySelectorAll('select, input, textarea, button, output').forEach(node => node.remove());
    return (clone.textContent || '').replace(/\s+/g, ' ').trim();
  }

  // ---------------------------------------------------------------- Listbox

  function createMenu(state) {
    const menu = document.createElement('div');
    menu.className = MENU_CLASS;
    menu.id = `app-select-menu-${++menuSeq}`;
    menu.setAttribute('role', 'listbox');
    menu.setAttribute('tabindex', '-1');
    if (state.popover) menu.setAttribute('popover', 'manual');
    else menu.hidden = true;

    menu.addEventListener('pointerdown', event => {
      // Maus: Fokus auf dem Select halten. Touch nicht blockieren, sonst
      // verliert der anschließende Klick seine Standardaktion.
      if (event.pointerType === 'mouse') event.preventDefault();
    });
    menu.addEventListener('pointermove', event => {
      if (event.pointerType && event.pointerType !== 'mouse') return;
      const target = asElement(event.target)?.closest(`.${OPTION_CLASS}`);
      if (!target || !menu.contains(target)) return;
      if (target.getAttribute('aria-disabled') === 'true') return;
      const index = Number(target.dataset.optionIndex);
      if (Number.isInteger(index) && index !== state.activeIndex) setActive(state, index, false);
    });
    menu.addEventListener('click', event => {
      if (openState !== state) return;
      const target = asElement(event.target)?.closest(`.${OPTION_CLASS}`);
      if (!target || !menu.contains(target)) return;
      if (target.getAttribute('aria-disabled') === 'true') return;
      const index = Number(target.dataset.optionIndex);
      if (Number.isInteger(index)) commitIndex(state, index);
    });

    state.menu = menu;
    if (document.body) document.body.append(menu);
  }

  function makeOption(state, option) {
    if (option.hidden) return null;
    const index = option.index;
    const element = document.createElement('div');
    element.className = OPTION_CLASS;
    element.id = `${state.menu.id}-opt-${index}`;
    element.dataset.optionIndex = String(index);
    element.setAttribute('role', 'option');
    element.setAttribute('aria-selected', option.selected ? 'true' : 'false');
    if (optionIsDisabled(option)) element.setAttribute('aria-disabled', 'true');
    if (option.value === '') element.classList.add('is-placeholder');
    const text = optionText(option);
    element.textContent = text || '\u00a0';
    state.optionEls[index] = element;
    return element;
  }

  function buildMenu(state) {
    const { select, menu } = state;
    const fragment = document.createDocumentFragment();
    state.optionEls = [];
    let rendered = 0;
    let groupSeq = 0;

    for (const node of select.children) {
      if (node instanceof HTMLOptGroupElement) {
        const group = document.createElement('div');
        group.className = GROUP_CLASS;
        group.setAttribute('role', 'group');
        const headingId = `${menu.id}-group-${++groupSeq}`;
        const heading = document.createElement('div');
        heading.className = GROUP_LABEL_CLASS;
        heading.id = headingId;
        heading.textContent = node.label || '';
        group.setAttribute('aria-labelledby', headingId);

        let count = 0;
        for (const child of node.children) {
          if (!(child instanceof HTMLOptionElement)) continue;
          const element = makeOption(state, child);
          if (!element) continue;
          group.append(element);
          count += 1;
          rendered += 1;
        }
        if (count > 0) {
          group.prepend(heading);
          fragment.append(group);
        }
        continue;
      }

      if (node instanceof HTMLOptionElement) {
        const element = makeOption(state, node);
        if (!element) continue;
        fragment.append(element);
        rendered += 1;
      }
    }

    if (rendered === 0) {
      const empty = document.createElement('div');
      empty.className = EMPTY_CLASS;
      empty.textContent = 'Keine Optionen';
      empty.setAttribute('aria-hidden', 'true');
      fragment.append(empty);
    }

    menu.replaceChildren(fragment);
  }

  function markSelected(state) {
    const options = state.select.options;
    for (let index = 0; index < options.length; index += 1) {
      const element = state.optionEls[index];
      if (element) element.setAttribute('aria-selected', options[index].selected ? 'true' : 'false');
    }
  }

  function setActive(state, index, scroll) {
    const { menu, select } = state;
    if (!menu) return;

    const valid = Number.isInteger(index) && state.optionEls[index];
    state.activeIndex = valid ? index : null;

    for (const element of state.optionEls) {
      if (element) element.classList.toggle('is-active', element === state.optionEls[state.activeIndex]);
    }

    if (valid) {
      select.setAttribute('aria-activedescendant', state.optionEls[index].id);
      if (scroll) scrollActiveIntoView(state);
    } else {
      select.removeAttribute('aria-activedescendant');
    }
  }

  function scrollActiveIntoView(state) {
    const element = state.optionEls[state.activeIndex];
    const menu = state.menu;
    if (!element || !menu) return;
    const elementRect = element.getBoundingClientRect();
    const menuRect = menu.getBoundingClientRect();
    const pad = 4;
    if (elementRect.top < menuRect.top + pad) {
      menu.scrollTop -= menuRect.top + pad - elementRect.top;
    } else if (elementRect.bottom > menuRect.bottom - pad) {
      menu.scrollTop += elementRect.bottom - (menuRect.bottom - pad);
    }
  }

  function moveActive(state, delta) {
    const nav = navigableIndices(state);
    if (!nav.length) {
      setActive(state, null, false);
      return;
    }
    const position = nav.indexOf(state.activeIndex);
    let next;
    if (position < 0) next = delta >= 0 ? 0 : nav.length - 1;
    else next = Math.min(nav.length - 1, Math.max(0, position + delta));
    setActive(state, nav[next], true);
  }

  function jumpActive(state, toEnd) {
    const nav = navigableIndices(state);
    if (!nav.length) return;
    setActive(state, toEnd ? nav[nav.length - 1] : nav[0], true);
  }

  function initialActive(state, direction) {
    const nav = navigableIndices(state);
    if (!nav.length) return null;

    const selectedPosition = nav.indexOf(state.select.selectedIndex);
    if (selectedPosition < 0) {
      if (direction > 0) return nav[0];
      if (direction < 0) return nav[nav.length - 1];
      return nav[0];
    }
    if (direction > 0) return nav[Math.min(nav.length - 1, selectedPosition + 1)];
    if (direction < 0) return nav[Math.max(0, selectedPosition - 1)];
    return nav[selectedPosition];
  }

  // -------------------------------------------------------------- Position

  function positionMenu(state) {
    const { select, menu } = state;
    if (!menu) return;

    const margin = 8;
    const gap = 6;
    const rect = select.getBoundingClientRect();
    const viewportWidth = window.innerWidth || document.documentElement.clientWidth || 0;
    const viewportHeight = window.innerHeight || document.documentElement.clientHeight || 0;

    const width = Math.min(Math.max(rect.width, 200), Math.max(120, viewportWidth - margin * 2));
    menu.style.width = `${Math.round(width)}px`;
    menu.style.maxWidth = `${Math.max(120, viewportWidth - margin * 2)}px`;

    // Erst natürliche Höhe messen, danach auf den verfügbaren Platz begrenzen.
    menu.style.maxHeight = 'none';
    const natural = Math.min(menu.scrollHeight || 0, 360);
    const spaceBelow = viewportHeight - rect.bottom - gap - margin;
    const spaceAbove = rect.top - gap - margin;
    const openBelow = spaceBelow >= Math.min(natural, 160) || spaceBelow >= spaceAbove;
    const available = Math.max(64, openBelow ? spaceBelow : spaceAbove);
    const maxHeight = Math.max(64, Math.min(natural || 64, available, viewportHeight - margin * 2));
    menu.style.maxHeight = `${Math.round(maxHeight)}px`;

    const height = Math.min(natural || maxHeight, maxHeight);
    let top = openBelow ? rect.bottom + gap : rect.top - gap - height;
    let left = rect.left;

    top = Math.min(Math.max(top, margin), Math.max(margin, viewportHeight - margin - height));
    left = Math.min(Math.max(left, margin), Math.max(margin, viewportWidth - margin - width));

    menu.style.top = `${Math.round(top)}px`;
    menu.style.left = `${Math.round(left)}px`;
  }

  // --------------------------------------------------------------- Öffnen

  function applyMenuFont(state) {
    const style = window.getComputedStyle(state.select);
    const menu = state.menu;
    menu.style.fontFamily = style.fontFamily;
    menu.style.fontSize = style.fontSize;
    menu.style.fontWeight = style.fontWeight;
    menu.style.lineHeight = style.lineHeight;
    menu.style.letterSpacing = style.letterSpacing;
  }

  function portalFor(state) {
    // Ohne Popover-Top-Layer bleiben alle Menüs am Body (Selects in Dialogen
    // werden in diesem Fall gar nicht erweitert).
    if (!state.popover) return document.body;
    // In modalen Dialogen muss die Listbox innerhalb des Dialogs in der
    // Top-Layer landen, sonst wäre sie hinter dem Dialog-Backdrop inert.
    return state.select.closest('dialog[open]') || document.body;
  }

  function showMenuElement(state) {
    const menu = state.menu;
    state.popoverMode = state.popover;

    if (state.popover) {
      menu.hidden = false;
      if (!menu.matches(':popover-open')) {
        try {
          menu.showPopover();
        } catch (error) {
          // Sehr alter/fehlerhafter Browser: auf fixes Body-Element zurückfallen.
          state.popover = false;
          state.popoverMode = false;
          menu.removeAttribute('popover');
          if (document.body && menu.parentNode !== document.body) document.body.append(menu);
        }
      }
    }
    if (!state.popover) menu.hidden = false;
  }

  function openMenu(state, direction) {
    const select = state.select;
    if (!select || select.disabled || select.multiple || select.size > 1) return;
    if (!select.getClientRects().length) return;

    if (openState === state) {
      if (direction) moveActive(state, direction);
      return;
    }
    if (openState) closeMenu(openState);

    buildMenu(state);
    applyMenuFont(state);

    const label = labelText(select);
    if (label) state.menu.setAttribute('aria-label', label);
    else state.menu.removeAttribute('aria-label');

    const portal = portalFor(state);
    if (portal && state.menu.parentNode !== portal) portal.append(state.menu);

    showMenuElement(state);
    openState = state;

    state.activeIndex = initialActive(state, direction || 0);
    select.classList.add(OPEN_CLASS);
    select.setAttribute('aria-expanded', 'true');
    select.focus({ preventScroll: true });

    positionMenu(state);
    setActive(state, state.activeIndex, true);
  }

  function closeMenu(state = openState) {
    if (!state) return;
    const { menu, select } = state;

    if (menu) {
      if (state.popover) {
        try { menu.hidePopover(); } catch (error) { /* nicht mehr offen */ }
        if (menu.matches(':popover-open')) menu.hidden = true;
      } else {
        menu.hidden = true;
      }
      menu.style.maxHeight = '';
      for (const element of state.optionEls) {
        if (element) element.classList.remove('is-active');
      }
    }

    state.activeIndex = null;
    state.typeBuffer = '';
    clearTimeout(state.typeTimer);
    select.classList.remove(OPEN_CLASS);
    select.setAttribute('aria-expanded', 'false');
    select.removeAttribute('aria-activedescendant');
    if (openState === state) openState = null;
  }

  // ------------------------------------------------------------- Auswahl

  function commitIndex(state, index) {
    const { select } = state;
    const option = select.options[index];
    if (!option || optionIsDisabled(option)) return;

    const previous = select.selectedIndex;
    closeMenu(state);

    if (previous !== index) {
      select.selectedIndex = index;
      // Native Semantik: input/change blasen lassen, damit bestehende
      // Handler, Validierung und Wizard-Logik unverändert weiterlaufen.
      select.dispatchEvent(new Event('input', { bubbles: true }));
      select.dispatchEvent(new Event('change', { bubbles: true }));
    }
    select.focus({ preventScroll: true });
  }

  function commitActive(state) {
    if (state.activeIndex == null) return;
    commitIndex(state, state.activeIndex);
  }

  function refreshOpenSelection(state) {
    if (openState !== state) return;
    markSelected(state);
    if (state.activeIndex == null || !navigableIndices(state).includes(state.activeIndex)) {
      setActive(state, initialActive(state, 0), false);
    }
  }

  function rebuildOpenMenu(state) {
    if (openState !== state) return;
    const scrollTop = state.menu.scrollTop;
    const previousActive = state.activeIndex;

    buildMenu(state);
    applyMenuFont(state);
    const label = labelText(state.select);
    if (label) state.menu.setAttribute('aria-label', label);
    else state.menu.removeAttribute('aria-label');
    state.menu.scrollTop = scrollTop;

    let target = previousActive;
    if (target == null || !state.optionEls[target] || optionIsDisabled(state.select.options[target])) {
      target = initialActive(state, 0);
    }
    setActive(state, target, false);
    positionMenu(state);
  }

  // ------------------------------------------------------------ Interaktion

  function toggleMenu(state) {
    if (openState === state) closeMenu(state);
    else openMenu(state, 0);
  }

  function onTriggerPointerDown(state, event) {
    if (event.button !== undefined && event.button !== 0) return;
    if (state.select.disabled) return;
    event.preventDefault();
    state.lastPointerAt = now();
    state.select.focus({ preventScroll: true });
    toggleMenu(state);
  }

  function onTriggerMouseDown(state, event) {
    // Fallback für Umgebungen ohne Pointer Events. Nach einem pointerdown
    // bereits behandelt, damit nichts doppelt toggelt.
    if (now() - state.lastPointerAt < 700) {
      event.preventDefault();
      return;
    }
    if (state.select.disabled) return;
    event.preventDefault();
    state.select.focus({ preventScroll: true });
    toggleMenu(state);
  }

  function onTriggerClick(state, event) {
    // Native Popup öffnet sich je nach Engine bereits bei mousedown.
    event.preventDefault();
    const timestamp = now();
    if (timestamp - state.lastPointerAt < 700 || timestamp - state.lastKeyAt < 700) return;
    if (state.select.disabled) return;
    // Synthetischer Klick (Screenreader, Assistenztechnik, ältere Engines):
    // als Trigger verwenden, damit die Listbox erreichbar bleibt.
    toggleMenu(state);
  }

  function typeAhead(state, key) {
    if (openState !== state) openMenu(state, 0);
    if (openState !== state) return;

    clearTimeout(state.typeTimer);
    state.typeBuffer = (state.typeBuffer + key.toLowerCase()).slice(-24);
    state.typeTimer = setTimeout(() => { state.typeBuffer = ''; }, 650);

    const nav = navigableIndices(state);
    if (!nav.length) return;

    const buffer = state.typeBuffer;
    const repeated = /^(.)\1*$/.test(buffer);
    const needle = repeated ? buffer[0] : buffer;
    const current = nav.indexOf(state.activeIndex);
    const start = current >= 0 ? current : -1;

    for (let offset = 1; offset <= nav.length; offset += 1) {
      const position = (start + offset + nav.length) % nav.length;
      const option = state.select.options[nav[position]];
      if (optionText(option).toLowerCase().startsWith(needle)) {
        setActive(state, nav[position], true);
        return;
      }
    }
  }

  function onTriggerKeyDown(state, event) {
    const select = state.select;
    if (select.disabled) return;
    if (event.ctrlKey || event.metaKey) return;

    state.lastKeyAt = now();
    const key = event.key;
    const isOpen = openState === state;

    if (key === 'Tab') {
      if (isOpen) closeMenu(state);
      return;
    }

    if (key === 'Escape') {
      if (isOpen) {
        event.preventDefault();
        event.stopPropagation();
        suppressDialogCancelUntil = now() + 500;
        closeMenu(state);
      }
      return;
    }

    if (key === 'ArrowDown' || key === 'Down') {
      event.preventDefault();
      if (isOpen) moveActive(state, 1);
      else openMenu(state, 1);
      return;
    }

    if (key === 'ArrowUp' || key === 'Up') {
      event.preventDefault();
      if (isOpen) moveActive(state, -1);
      else openMenu(state, -1);
      return;
    }

    if (key === 'Home' || key === 'End') {
      if (!isOpen) return;
      event.preventDefault();
      jumpActive(state, key === 'End');
      return;
    }

    if (key === 'PageDown' || key === 'PageUp') {
      if (!isOpen) return;
      event.preventDefault();
      moveActive(state, key === 'PageDown' ? 10 : -10);
      return;
    }

    if (key === 'Enter' || key === ' ' || key === 'Spacebar') {
      event.preventDefault();
      if (isOpen) commitActive(state);
      else openMenu(state, 0);
      return;
    }

    if (key.length === 1 && !event.altKey) {
      event.preventDefault();
      typeAhead(state, key);
    }
  }

  // --------------------------------------------------------------- ARIA

  function restoreAttribute(element, name, value) {
    if (value === null) element.removeAttribute(name);
    else element.setAttribute(name, value);
  }

  function syncAria(state) {
    const { select, menu } = state;
    select.setAttribute('role', 'combobox');
    select.setAttribute('aria-haspopup', 'listbox');
    select.setAttribute('aria-expanded', openState === state ? 'true' : 'false');
    select.setAttribute('aria-controls', menu.id);
    if (select.required) select.setAttribute('aria-required', 'true');
    else if (state.requiredManaged) select.removeAttribute('aria-required');
  }

  // ------------------------------------------------------------- Lifecycle

  function bindSelect(state) {
    const { select, controller } = state;
    const options = { signal: controller.signal };
    select.addEventListener('pointerdown', event => onTriggerPointerDown(state, event), options);
    select.addEventListener('mousedown', event => onTriggerMouseDown(state, event), options);
    select.addEventListener('click', event => onTriggerClick(state, event), options);
    select.addEventListener('keydown', event => onTriggerKeyDown(state, event), options);
    select.addEventListener('input', () => refreshOpenSelection(state), options);
    select.addEventListener('change', () => refreshOpenSelection(state), options);
  }

  function destroySelect(select) {
    const state = states.get(select);
    if (!state) return;

    if (openState === state) closeMenu(state);
    state.controller.abort();
    clearTimeout(state.typeTimer);
    if (state.menu) state.menu.remove();

    select.classList.remove(ENHANCED_CLASS, OPEN_CLASS);
    restoreAttribute(select, 'role', state.original.role);
    restoreAttribute(select, 'aria-haspopup', state.original.haspopup);
    restoreAttribute(select, 'aria-expanded', state.original.expanded);
    restoreAttribute(select, 'aria-controls', state.original.controls);
    if (state.requiredManaged) select.removeAttribute('aria-required');
    else restoreAttribute(select, 'aria-required', state.original.required);
    select.removeAttribute('aria-activedescendant');

    states.delete(select);
    enhanced.delete(select);
  }

  function enhanceSelect(select) {
    if (!(select instanceof HTMLSelectElement)) return;
    if (select.multiple || select.size > 1) {
      destroySelect(select);
      return;
    }

    // Ohne Popover-Top-Layer würden Listboxen in modalen Dialogen hinter dem
    // Dialog verschwinden. Dort bleibt das native Select lieber unverändert.
    if (!supportsPopover && select.closest('dialog')) return;

    const existing = states.get(select);
    if (existing) {
      // Nach einem Re-Insert kann die Klasse verloren gegangen sein.
      select.classList.add(ENHANCED_CLASS);
      return;
    }

    const state = {
      select,
      menu: null,
      optionEls: [],
      activeIndex: null,
      typeBuffer: '',
      typeTimer: 0,
      lastPointerAt: -1e9,
      lastKeyAt: -1e9,
      popover: supportsPopover,
      popoverMode: supportsPopover,
      controller: new AbortController(),
      requiredManaged: false,
      original: {
        role: select.getAttribute('role'),
        haspopup: select.getAttribute('aria-haspopup'),
        expanded: select.getAttribute('aria-expanded'),
        controls: select.getAttribute('aria-controls'),
        required: select.getAttribute('aria-required')
      }
    };
    state.requiredManaged = state.original.required === null;

    states.set(select, state);
    try {
      createMenu(state);
      bindSelect(state);
      syncAria(state);
      select.classList.add(ENHANCED_CLASS);
      enhanced.add(select);
    } catch (error) {
      destroySelect(select);
      console.warn('[AppSelect] Select konnte nicht erweitert werden.', error);
    }
  }

  function enhance(root) {
    const scope = root || document;
    if (scope instanceof HTMLSelectElement) {
      enhanceSelect(scope);
      return;
    }
    if (!(scope instanceof Document || scope instanceof Element || scope instanceof DocumentFragment)) return;
    if (scope instanceof Element && scope.matches('select')) enhanceSelect(scope);
    if (!scope.querySelectorAll) return;
    for (const select of scope.querySelectorAll('select')) enhanceSelect(select);
  }

  function refresh(select) {
    if (!select) {
      enhance(document);
      return;
    }
    if (!(select instanceof HTMLSelectElement)) return;
    if (select.multiple || select.size > 1) {
      destroySelect(select);
      return;
    }
    const state = states.get(select);
    if (!state) {
      enhanceSelect(select);
      return;
    }
    select.classList.add(ENHANCED_CLASS);
    syncAria(state);
    if (openState === state) rebuildOpenMenu(state);
  }

  // --------------------------------------------------------- Mutationen

  function scheduleSweep() {
    if (sweepTimer) return;
    sweepTimer = setTimeout(() => {
      sweepTimer = 0;
      for (const select of enhanced) {
        if (!select.isConnected) destroySelect(select);
      }
      if (openState && !openState.select.isConnected) closeMenu(openState);
    }, 0);
  }

  function handleMutations(mutations) {
    const toEnhance = new Set();
    let refreshOpen = false;
    let closeOpen = false;
    let removedSomething = false;

    for (const mutation of mutations) {
      if (mutation.type === 'childList') {
        if (mutation.removedNodes.length) removedSomething = true;
        for (const node of mutation.removedNodes) {
          if (openState && node instanceof Node
            && (node === openState.select || (node instanceof Element && node.contains(openState.select)))) {
            closeOpen = true;
          }
        }
        for (const node of mutation.addedNodes) {
          if (!(node instanceof Element)) continue;
          if (node instanceof HTMLSelectElement) toEnhance.add(node);
          else if (node.querySelector && node.querySelector('select')) {
            for (const select of node.querySelectorAll('select')) toEnhance.add(select);
          }
        }
        if (openState) {
          const owner = mutation.target instanceof HTMLSelectElement
            ? mutation.target
            : asElement(mutation.target)?.closest('select');
          if (owner === openState.select) refreshOpen = true;
        }
        continue;
      }

      if (mutation.type === 'attributes') {
        const target = mutation.target;
        if (target instanceof HTMLSelectElement) {
          if (target.multiple || target.size > 1) {
            destroySelect(target);
            if (openState?.select === target) closeMenu();
            continue;
          }
          if (!states.has(target)) {
            toEnhance.add(target);
          } else {
            const state = states.get(target);
            if (mutation.attributeName === 'disabled') {
              syncAria(state);
              if (target.disabled && openState === state) closeMenu(state);
            } else if (mutation.attributeName === 'required') {
              syncAria(state);
            }
            if (mutation.attributeName === 'hidden' && openState === state) closeMenu(state);
          }
          if (openState?.select === target) refreshOpen = true;
          continue;
        }

        if (target instanceof HTMLOptionElement || target instanceof HTMLOptGroupElement) {
          const owner = target.closest('select');
          if (openState && owner === openState.select) refreshOpen = true;
          continue;
        }

        if (target instanceof HTMLDialogElement && mutation.attributeName === 'open' && !target.open && openState) {
          if (target.contains(openState.select) || (openState.menu && target.contains(openState.menu))) closeOpen = true;
        }
        continue;
      }

      if (mutation.type === 'characterData' && openState) {
        const owner = asElement(mutation.target)?.closest('select');
        if (owner === openState.select) refreshOpen = true;
      }
    }

    for (const select of toEnhance) {
      if (select.isConnected && !states.has(select)) enhanceSelect(select);
    }
    if (removedSomething) scheduleSweep();
    if (closeOpen) closeMenu();
    if (refreshOpen && openState) rebuildOpenMenu(openState);
  }

  function startObserver() {
    if (typeof MutationObserver === 'undefined' || !document.documentElement) return;
    if (startObserver.started) return;
    startObserver.started = true;
    const observer = new MutationObserver(handleMutations);
    observer.observe(document.documentElement, {
      subtree: true,
      childList: true,
      characterData: true,
      attributes: true,
      attributeFilter: ['multiple', 'size', 'disabled', 'required', 'hidden', 'value', 'label', 'selected', 'open']
    });
  }

  // ------------------------------------------------------- Globale Events

  function scheduleReposition() {
    if (!openState || positionFrame) return;
    positionFrame = requestAnimationFrame(() => {
      positionFrame = 0;
      const state = openState;
      if (!state) return;
      const { select } = state;
      if (!select.isConnected || select.disabled) {
        closeMenu(state);
        return;
      }
      const rect = select.getBoundingClientRect();
      const viewportHeight = window.innerHeight || document.documentElement.clientHeight || 0;
      if (!rect.width || !rect.height || rect.bottom < -2 || rect.top > viewportHeight + 2) {
        closeMenu(state);
        return;
      }
      positionMenu(state);
    });
  }

  function onDocumentPointerDown(event) {
    if (!openState) return;
    const target = event.target;
    if (!(target instanceof Node)) return;
    if (openState.select === target || openState.select.contains(target)) return;
    if (openState.menu && openState.menu.contains(target)) return;
    closeMenu();
  }

  function onDocumentKeyDown(event) {
    if (event.key !== 'Escape' || !openState) return;
    event.preventDefault();
    event.stopPropagation();
    suppressDialogCancelUntil = now() + 500;
    closeMenu();
  }

  function onDialogClose(event) {
    if (!openState) return;
    const dialog = event.target;
    if (!(dialog instanceof HTMLDialogElement)) return;
    if (dialog.contains(openState.select) || (openState.menu && dialog.contains(openState.menu))) closeMenu();
  }

  function onDialogCancel(event) {
    // Wenn Escape gerade nur die Listbox schließen sollte, darf der Dialog
    // nicht zusätzlich geschlossen werden.
    if (!(event.target instanceof HTMLDialogElement)) return;
    if (now() < suppressDialogCancelUntil) event.preventDefault();
  }

  function onScroll(event) {
    if (!openState) return;
    const target = event.target;
    if (openState.menu && (target === openState.menu || (target instanceof Node && openState.menu.contains(target)))) return;
    scheduleReposition();
  }

  document.addEventListener('pointerdown', onDocumentPointerDown, true);
  document.addEventListener('keydown', onDocumentKeyDown, true);
  document.addEventListener('close', onDialogClose, true);
  document.addEventListener('cancel', onDialogCancel, true);
  document.addEventListener('scroll', onScroll, { capture: true, passive: true });
  document.addEventListener('visibilitychange', () => {
    if (document.hidden) closeMenu();
  });
  window.addEventListener('resize', scheduleReposition, { passive: true });

  // --------------------------------------------------------------- Start

  function boot() {
    enhance(document);
    startObserver();
  }

  window.AppSelect = {
    enhance,
    refresh,
    version: '1.0.0'
  };

  if (document.readyState === 'loading') {
    document.addEventListener('DOMContentLoaded', boot, { once: true });
  } else {
    boot();
  }
})();
