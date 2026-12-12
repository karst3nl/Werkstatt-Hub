'use strict';

(function () {
  const WRENCH_PATH = 'M14.7 6.3a4.5 4.5 0 0 0-6 5.5L4 16.5a2.5 2.5 0 0 0 3.5 3.5l4.7-4.7a4.5 4.5 0 0 0 5.5-6l-3 3-2.5-2.5 3-3Z';

  function wrench() {
    const svg = document.createElementNS('http://www.w3.org/2000/svg', 'svg');
    svg.setAttribute('viewBox', '0 0 24 24');
    svg.setAttribute('aria-hidden', 'true');
    const path = document.createElementNS('http://www.w3.org/2000/svg', 'path');
    path.setAttribute('d', WRENCH_PATH);
    path.setAttribute('fill', 'none');
    path.setAttribute('stroke', 'currentColor');
    path.setAttribute('stroke-width', '1.8');
    path.setAttribute('stroke-linejoin', 'round');
    svg.append(path);
    return svg;
  }

  function level(value, scale) {
    if (value == null) return 0;
    if (scale.max <= scale.min) return 1;
    return Math.max(1, Math.min(5, Math.round(((value - scale.min) / (scale.max - scale.min)) * 4) + 1));
  }

  function description(value, scale) {
    if (value == null) return 'Noch nicht gesetzt';
    if (scale.min === 1 && scale.max === 5) return `${value} von 5`;
    return `${value} (Skala ${scale.min}–${scale.max})`;
  }

  function render(container, value, scale, label) {
    container.replaceChildren();
    const wrap = document.createElement('div');
    wrap.className = 'priority-display';
    wrap.setAttribute('role', 'img');

    const icons = document.createElement('div');
    icons.className = 'priority-icons';
    const filled = level(value, scale);
    for (let index = 1; index <= 5; index += 1) {
      const icon = document.createElement('span');
      icon.className = `priority-icon${index <= filled ? ` is-filled level-${index}` : ''}`;
      icon.append(wrench());
      icons.append(icon);
    }

    const text = document.createElement('span');
    text.className = 'priority-text';
    text.textContent = `${label}: ${description(value, scale)}`;
    wrap.append(icons, text);
    wrap.setAttribute('aria-label', text.textContent);
    container.append(wrap);
  }

  function strongDeviation(first, second, scale) {
    if (first == null || second == null) return false;
    return Math.abs(first - second) >= Math.floor((scale.max - scale.min) / 2) + 1;
  }

  function valueForLevel(displayLevel, scale) {
    if (scale.max <= scale.min) return scale.min;
    return Math.round(scale.min + ((scale.max - scale.min) * (displayLevel - 1)) / 4);
  }

  function picker(host, options = {}) {
    let scale = options.scale || { min: 1, max: 5 };
    let value = options.value == null ? null : Number(options.value);
    let preview = null;
    const label = options.label || 'Priorität';

    host.replaceChildren();
    const bar = document.createElement('div');
    bar.className = 'priority-picker';
    bar.setAttribute('role', 'group');

    const clear = document.createElement('button');
    clear.type = 'button';
    clear.className = 'priority-picker-clear';
    clear.textContent = 'Noch nicht gesetzt';

    const buttons = [];
    for (let index = 1; index <= 5; index += 1) {
      const button = document.createElement('button');
      button.type = 'button';
      button.className = 'priority-picker-wrench';
      button.setAttribute('aria-label', `${label}: Stufe ${index} von 5`);
      button.append(wrench());
      button.addEventListener('mouseenter', () => {
        preview = index;
        paint();
      });
      button.addEventListener('mouseleave', () => {
        preview = null;
        paint();
      });
      button.addEventListener('focus', () => {
        preview = index;
        paint();
      });
      button.addEventListener('blur', () => {
        preview = null;
        paint();
      });
      button.addEventListener('click', () => setValue(valueForLevel(index, scale)));
      bar.append(button);
      buttons.push(button);
    }

    host.append(bar, clear);
    clear.addEventListener('click', () => setValue(null));

    function paint() {
      const selected = value == null ? 0 : level(value, scale);
      const shown = preview == null ? selected : preview;
      buttons.forEach((button, index) => {
        const current = index + 1;
        button.classList.toggle('is-filled', current <= shown);
        button.classList.toggle(`level-${current}`, current <= shown);
        button.setAttribute('aria-pressed', current === selected ? 'true' : 'false');
      });
      clear.classList.toggle('is-active', value == null);
      clear.textContent = value == null ? 'Noch nicht gesetzt' : 'Zurücksetzen';
      bar.setAttribute('aria-label', value == null
        ? `${label}: Noch nicht gesetzt`
        : `${label}: ${value} von ${scale.max}`);
    }

    function setValue(next) {
      value = next == null ? null : Number(next);
      preview = null;
      paint();
      if (options.onChange) options.onChange(value);
    }

    function setScale(next) {
      scale = next || scale;
      if (value != null && !(value >= scale.min && value <= scale.max)) {
        value = null;
        if (options.onChange) options.onChange(null);
      }
      paint();
    }

    paint();
    return { getValue: () => value, setValue, setScale };
  }

  window.priorities = { render, strongDeviation, level, valueForLevel, picker };
})();
