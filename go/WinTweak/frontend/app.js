import { GetState, Toggle, RunAction, ListContextMenu, RemoveContextMenu, RestartExplorer } from './wailsjs/go/main/App.js';
import { EventsOn } from './wailsjs/runtime/runtime.js';

const content = document.getElementById('content');
const ctxContainer = document.getElementById('ctxmenu');
const statusbar = document.getElementById('statusbar');
const statusText = document.getElementById('status-text');
const busyOverlay = document.getElementById('busy-overlay');
const busyText = document.getElementById('busy-text');

let state = null;
let busyCount = 0;
let stateResolver = null;

// Backend schickt den ermittelten Status asynchron als Event "state".
EventsOn('state', s => {
  state = s;
  render();
  if (stateResolver) {
    stateResolver();
    stateResolver = null;
  }
});

function nextState() {
  return new Promise(resolve => { stateResolver = resolve; });
}

function setBusy(on, text) {
  busyCount += on ? 1 : -1;
  if (busyCount < 0) busyCount = 0;
  busyOverlay.hidden = busyCount === 0;
  if (text) busyText.textContent = text;
}

function starsHTML(rating) {
  let html = '';
  for (let i = 0; i < 5; i++) {
    html += `<span class="star ${i < rating ? 'filled' : ''}">&#9733;</span>`;
  }
  return html;
}

function render() {
  content.innerHTML = '';
  if (state.admin) {
    statusbar.className = 'admin';
    statusText.textContent = 'Ausgeführt als Administrator – alle Tweaks sind verfügbar.';
  } else {
    statusbar.className = '';
    statusText.textContent = '';
  }

  state.categories.forEach((cat) => {
    const section = document.createElement('section');
    section.className = 'category';

    // Kategorie-Kopf (reine Beschriftung, kein Sammelschalter)
    const header = document.createElement('div');
    header.className = 'category-header';
    header.textContent = cat.title;
    section.appendChild(header);

    // Tweak-Zeilen
    cat.tweaks.forEach(t => {
      const row = document.createElement('div');
      row.className = 'tweak';

      const sw = document.createElement('div');
      sw.className = 'switch';
      if (t.action) {
        // Buttons kommen rechts unter die Sterne; die Schalterspalte bleibt als Abstand erhalten.
      } else {
        const label = document.createElement('label');
        label.className = 'toggle';
        const input = document.createElement('input');
        input.type = 'checkbox';
        input.checked = t.active;
        input.addEventListener('change', async () => {
          input.disabled = true;
          setBusy(true, t.name + ' …');
          try {
            const res = await Toggle(t.id);
            if (!res.ok) {
              alert('Fehler bei „' + t.name + '“:\n\n' + res.output);
            }
            GetState(); // loest Hintergrund-Ermittlung aus
            await nextState();
          } catch (e) {
            alert('Fehler: ' + e);
          } finally {
            setBusy(false);
          }
        });
        const track = document.createElement('span');
        track.className = 'track';
        label.appendChild(input);
        label.appendChild(track);
        sw.appendChild(label);
      }
      row.appendChild(sw);

      const body = document.createElement('div');
      body.className = 'body';

      const title = document.createElement('div');
      title.className = 'title';
      title.textContent = t.name;
      body.appendChild(title);

      const desc = document.createElement('div');
      desc.className = 'desc';
      desc.textContent = t.desc;
      body.appendChild(desc);

      row.appendChild(body);

      const side = document.createElement('div');
      side.className = 'side';

      const stars = document.createElement('div');
      stars.className = 'stars';
      stars.innerHTML = starsHTML(t.rating);
      side.appendChild(stars);

      if (t.action) {
        const btn = document.createElement('button');
        btn.className = 'action-btn';
        btn.textContent = 'Ausführen';
        btn.addEventListener('click', async () => {
          btn.disabled = true;
          setBusy(true, t.name + ' …');
          try {
            const res = await RunAction(t.id);
            if (!res.ok) {
              alert('Fehler bei „' + t.name + '“:\n\n' + res.output);
            } else if (res.output && res.output.trim() !== '') {
              alert(res.output);
            }
          } catch (e) {
            alert('Fehler: ' + e);
          } finally {
            setBusy(false);
          }
        });
        side.appendChild(btn);
      }

      row.appendChild(side);

      section.appendChild(row);
    });

    content.appendChild(section);
  });
}

async function refresh() {
  setBusy(true, 'Status der Tweaks wird ermittelt …');
  try {
    state = await GetState();
    render();
  } finally {
    setBusy(false);
  }
}

// ---------- Kontextmenü-Verwaltung ----------

let ctxEntries = [];
let ctxLoaded = false;
let ctxRemovedSinceRestart = false;
let ctxFilter = '';

// Entfernt einen Eintrag sofort (mit Backup) und bietet danach den
// Explorer-Neustart an, damit das Menü aktualisiert wird.
async function ctxRemoveEntry(e, cb) {
  if (!confirm('„' + e.name + '" (' + e.where + ', ' + e.scope + ') wirklich entfernen?\n\nVorher wird eine .reg-Sicherung im Ordner „ctxmenu-backup" neben WinTweak.exe erstellt, die per Doppelklick wieder importiert werden kann.')) {
    cb.checked = true;
    return;
  }
  cb.disabled = true;
  setBusy(true, e.name + ' wird entfernt …');
  try {
    const res = await RemoveContextMenu([e]);
    if (!res.ok) {
      alert('Fehler beim Entfernen:\n\n' + res.output);
      cb.checked = true;
      return;
    }
    ctxRemovedSinceRestart = true;
    ctxEntries = ctxEntries.filter(x => x !== e);
    renderCtxList();
  } catch (err) {
    alert('Fehler: ' + err);
    cb.checked = true;
  } finally {
    setBusy(false);
  }
}

async function maybeRestartExplorer() {
  if (!ctxRemovedSinceRestart) return;
  ctxRemovedSinceRestart = false;
  if (!confirm('Der Eintrag wurde entfernt. Der Explorer cached das Kontextmenü – damit die Änderung sofort sichtbar wird, muss der Explorer neu gestartet werden (geöffnete Explorer-Fenster werden geschlossen).\n\nExplorer jetzt neu starten?')) {
    return;
  }
  setBusy(true, 'Explorer wird neu gestartet …');
  try {
    const res = await RestartExplorer();
    if (!res.ok) {
      alert('Explorer-Neustart fehlgeschlagen:\n\n' + res.output);
    }
  } catch (err) {
    alert('Fehler: ' + err);
  } finally {
    setBusy(false);
  }
}

function renderCtxList() {
  const old = document.getElementById('ctx-list');
  if (old) old.remove();
  if (!ctxLoaded) return;

  const list = document.createElement('div');
  list.id = 'ctx-list';
  list.className = 'ctx-list';

  const needle = ctxFilter.trim().toLowerCase();
  const visible = needle
    ? ctxEntries.filter(e =>
        e.name.toLowerCase().includes(needle) ||
        e.key.toLowerCase().includes(needle) ||
        e.where.toLowerCase().includes(needle))
    : ctxEntries;

  if (visible.length === 0) {
    const p = document.createElement('div');
    p.className = 'ctx-empty';
    p.textContent = ctxEntries.length === 0
      ? 'Keine Einträge gefunden.'
      : 'Kein Eintrag passt zur Suche.';
    list.appendChild(p);
  }

  // Nach Kontext gruppieren, z.B. "Ordner", "PNG-Dateien", "Laufwerke"
  const groups = new Map();
  visible.forEach(e => {
    if (!groups.has(e.where)) groups.set(e.where, []);
    groups.get(e.where).push(e);
  });

  const sortedGroups = [...groups.keys()].sort((a, b) => a.localeCompare(b, 'de'));
  sortedGroups.forEach(where => {
    const details = document.createElement('details');
    details.className = 'ctx-group';
    details.open = true;

    const summary = document.createElement('summary');
    summary.textContent = where + ' (' + groups.get(where).length + ')';
    details.appendChild(summary);

    groups.get(where).forEach(e => {
      const item = document.createElement('label');
      item.className = 'ctx-item';

      const cb = document.createElement('input');
      cb.type = 'checkbox';
      cb.checked = true;
      cb.addEventListener('change', () => ctxRemoveEntry(e, cb));
      item.appendChild(cb);

      const name = document.createElement('span');
      name.className = 'ctx-name';
      name.textContent = e.name;
      item.appendChild(name);

      const meta = document.createElement('span');
      meta.className = 'ctx-meta';
      meta.textContent = e.scope;
      item.appendChild(meta);

      details.appendChild(item);
    });

    list.appendChild(details);
  });

  ctxContainer.querySelector('section').appendChild(list);
}

async function loadCtxEntries() {
  setBusy(true, 'Kontextmenü-Einträge werden ermittelt …');
  try {
    ctxEntries = await ListContextMenu();
    ctxLoaded = true;
    renderCtxList();
    await maybeRestartExplorer();
  } catch (e) {
    alert('Fehler beim Laden der Einträge: ' + (e && e.message ? e.message : e));
  } finally {
    setBusy(false);
  }
}

function renderCtxmenu() {
  ctxContainer.innerHTML = '';
  const section = document.createElement('section');
  section.className = 'category';

  const header = document.createElement('div');
  header.className = 'category-header';
  header.textContent = 'Kontextmenü-Verwaltung';
  section.appendChild(header);

  const row = document.createElement('div');
  row.className = 'tweak';

  const spacer = document.createElement('div');
  spacer.className = 'switch';
  row.appendChild(spacer);

  const body = document.createElement('div');
  body.className = 'body';

  const title = document.createElement('div');
  title.className = 'title';
  title.textContent = 'Einträge anzeigen und selbst entfernen';
  body.appendChild(title);

  const desc = document.createElement('div');
  desc.className = 'desc';
  desc.textContent = 'Listet alle aktiven Einträge des Explorer-Kontextmenüs, nach Kontext gruppiert (z.B. Ordner, Laufwerke, PNG-Dateien). Eintrag weghäkeln = Eintrag wird nach automatischer .reg-Sicherung entfernt und verschwindet nach Explorer-Neustart aus dem Menü. Backups liegen im Ordner „ctxmenu-backup" neben WinTweak.exe und können per Doppelklick wieder importiert werden.';
  body.appendChild(desc);

  row.appendChild(body);

  const side = document.createElement('div');
  side.className = 'side';
  const btn = document.createElement('button');
  btn.className = 'action-btn';
  btn.textContent = ctxLoaded ? 'Einträge aktualisieren' : 'Einträge laden';
  btn.addEventListener('click', loadCtxEntries);
  side.appendChild(btn);
  row.appendChild(side);

  section.appendChild(row);
  ctxContainer.appendChild(section);

  if (!document.getElementById('ctx-search')) {
    const search = document.createElement('input');
    search.type = 'text';
    search.id = 'ctx-search';
    search.className = 'ctx-search';
    search.placeholder = 'Kontextmenü-Eintrag suchen…';
    search.addEventListener('input', () => {
      ctxFilter = search.value;
      const pos = search.selectionStart;
      renderCtxList();
      const s = document.getElementById('ctx-search');
      if (s) {
        s.focus();
        s.setSelectionRange(pos, pos);
      }
    });
    section.appendChild(search);
  }

  renderCtxList();
}

renderCtxmenu();
refresh();
