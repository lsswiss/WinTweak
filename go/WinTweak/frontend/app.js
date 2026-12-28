import { GetState, Toggle, RunAction, GetWindowInfo, OpenCtxWindow, ListContextMenu, ListDeactivated, RemoveContextMenu, RestoreContextMenu, RestartExplorer } from './wailsjs/go/main/App.js';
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

      if (t.id === 'cleanmenu') {
        const btn = document.createElement('button');
        btn.className = 'action-btn';
        btn.textContent = 'Erweitert....';
        btn.title = 'Öffnet die Kontextmenü-Verwaltung in einem eigenen Fenster';
        btn.addEventListener('click', async () => {
          btn.disabled = true;
          try {
            const res = await OpenCtxWindow();
            if (!res.ok) {
              alert('Fenster konnte nicht geöffnet werden:\n\n' + res.output);
            }
          } catch (e) {
            alert('Fehler: ' + e);
          } finally {
            btn.disabled = false;
          }
        });
        side.appendChild(btn);
      }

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

let ctxEntries = [];        // aktive Einträge (in der Registry vorhanden)
let ctxDeactivated = [];    // deaktivierte Einträge (aus deactivatedmenus.json)
let ctxOrder = new Map();   // Position aus dem letzten vollständigen Laden (key|scope -> Index)
let ctxLoaded = false;
let ctxRemovedSinceRestart = false;
let ctxFilter = '';

function ctxSameEntry(a, b) {
  return a.key === b.key && a.scope === b.scope;
}

// Setzt Checkbox-Optik und Beschriftung eines Listeneintrags direkt um,
// ohne die Liste neu zu rendern – der Eintrag bleibt an seiner Position stehen.
function ctxSetItemState(cb, e, active) {
  const item = cb.closest('.ctx-item');
  if (item) item.classList.toggle('ctx-off', !active);
  const meta = item ? item.querySelector('.ctx-meta') : null;
  if (meta) meta.textContent = e.scope + (active ? '' : ' – deaktiviert');
  cb.disabled = false;
}

// Entfernt einen Eintrag sofort (mit Backup) und bietet danach den
// Explorer-Neustart an, damit das Menü aktualisiert wird.
async function ctxRemoveEntry(e, cb) {
  if (!confirm('„' + e.name + '" (' + e.where + ', ' + e.scope + ') wirklich deaktivieren?\n\nVorher wird eine .reg-Sicherung im Ordner „ctxmenu-backup" neben WinTweak.exe erstellt, die per Doppelklick wieder importiert werden kann. Der Eintrag wird zusätzlich in „%LocalAppData%\\WinTweak\\deactivatedmenus.json" eingetragen und erscheint weghäkelt in der Liste – durch Anhäkeln lässt er sich wiederherstellen.')) {
    cb.checked = true;
    return;
  }
  cb.disabled = true;
  setBusy(true, e.name + ' wird deaktiviert …');
  try {
    const res = await RemoveContextMenu([e]);
    if (!res.ok) {
      alert('Fehler beim Deaktivieren:\n\n' + res.output);
      cb.checked = true;
      return;
    }
    ctxRemovedSinceRestart = true;
    ctxEntries = ctxEntries.filter(x => !ctxSameEntry(x, e));
    if (!ctxDeactivated.some(x => ctxSameEntry(x, e))) {
      e.reg = '';
      ctxDeactivated.push(e);
    }
    // Nicht neu rendern: Der Eintrag bleibt an seiner Position stehen,
    // weghäkelt. Erst beim erneuten Laden rutscht er ans Gruppenende.
    ctxSetItemState(cb, e, false);
  } catch (err) {
    alert('Fehler: ' + err);
    cb.checked = true;
  } finally {
    setBusy(false);
  }
}

// Stellt einen deaktivierten Eintrag aus seiner Sicherung in
// deactivatedmenus.json wieder in die Registry her.
async function ctxRestoreEntry(e, cb) {
  if (!confirm('„' + e.name + '" (' + e.where + ', ' + e.scope + ') wieder aktivieren?\n\nDer Eintrag wird aus der Sicherung in „%LocalAppData%\\WinTweak\\deactivatedmenus.json" zurück in die Registry geschrieben.')) {
    cb.checked = false;
    return;
  }
  cb.disabled = true;
  setBusy(true, e.name + ' wird wiederhergestellt …');
  try {
    const res = await RestoreContextMenu([e]);
    if (!res.ok) {
      alert('Fehler beim Wiederherstellen:\n\n' + res.output);
      cb.checked = false;
      return;
    }
    ctxRemovedSinceRestart = true;
    ctxDeactivated = ctxDeactivated.filter(x => !ctxSameEntry(x, e));
    ctxEntries.push(e);
    // Nicht neu rendern: Der Eintrag bleibt an seiner Position stehen,
    // angehäkelt. Erst beim erneuten Laden sortiert er sich unter die aktiven.
    ctxSetItemState(cb, e, true);
    await maybeRestartExplorer();
  } catch (err) {
    alert('Fehler: ' + err);
    cb.checked = false;
  } finally {
    setBusy(false);
  }
}

async function maybeRestartExplorer() {
  if (!ctxRemovedSinceRestart) return;
  ctxRemovedSinceRestart = false;
  if (!confirm('Die Kontextmenü-Einträge wurden geändert. Der Explorer cached das Kontextmenü – damit die Änderung sofort sichtbar wird, muss der Explorer neu gestartet werden (geöffnete Explorer-Fenster werden geschlossen).\n\nExplorer jetzt neu starten?')) {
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
  const matches = e =>
    !needle ||
    e.name.toLowerCase().includes(needle) ||
    e.key.toLowerCase().includes(needle) ||
    e.where.toLowerCase().includes(needle);
  const active = needle ? ctxEntries.filter(matches) : ctxEntries;
  const deactivated = needle ? ctxDeactivated.filter(matches) : ctxDeactivated;

  if (active.length + deactivated.length === 0) {
    const p = document.createElement('div');
    p.className = 'ctx-empty';
    p.textContent = (ctxEntries.length + ctxDeactivated.length === 0)
      ? 'Keine Einträge gefunden.'
      : 'Kein Eintrag passt zur Suche.';
    list.appendChild(p);
  }

  // Nach Kontext gruppieren, z.B. "Ordner", "PNG-Dateien", "Laufwerke".
  // Innerhalb einer Gruppe gilt die Position aus dem letzten vollständigen
  // Laden (aktive zuerst, deaktivierte unten); Einträge, die erst in dieser
  // Sitzung umgeschaltet wurden, behalten dadurch ihre alte Position.
  const groupPos = e => {
    const p = ctxOrder.get(e.key + '|' + e.scope);
    return p === undefined ? Number.MAX_SAFE_INTEGER : p;
  };
  const groups = new Map();
  const addToGroup = e => {
    if (!groups.has(e.where)) groups.set(e.where, { active: [], deactivated: [] });
    return groups.get(e.where);
  };
  active.forEach(e => addToGroup(e).active.push(e));
  deactivated.forEach(e => addToGroup(e).deactivated.push(e));

  // Feste Reihenfolge: Ordner zuerst, dann Laufwerke, dann der Rest alphabetisch.
  const groupOrder = { 'Ordner': 0, 'Laufwerke': 1 };
  const sortedGroups = [...groups.keys()].sort((a, b) => {
    const pa = a in groupOrder ? groupOrder[a] : 99;
    const pb = b in groupOrder ? groupOrder[b] : 99;
    if (pa !== pb) return pa - pb;
    return a.localeCompare(b, 'de');
  });

  const appendItem = (details, e, isActive) => {
    const item = document.createElement('label');
    item.className = 'ctx-item' + (isActive ? '' : ' ctx-off');

    const cb = document.createElement('input');
    cb.type = 'checkbox';
    cb.checked = isActive;
    cb.addEventListener('change', () => {
      if (cb.checked) {
        ctxRestoreEntry(e, cb);
      } else {
        ctxRemoveEntry(e, cb);
      }
    });
    item.appendChild(cb);

    const name = document.createElement('span');
    name.className = 'ctx-name';
    name.textContent = e.name;
    item.appendChild(name);

    const meta = document.createElement('span');
    meta.className = 'ctx-meta';
    meta.textContent = e.scope + (isActive ? '' : ' – deaktiviert');
    item.appendChild(meta);

    details.appendChild(item);
  };

  sortedGroups.forEach(where => {
    const g = groups.get(where);
    const activeIds = new Set(g.active.map(e => e.key + '|' + e.scope));
    const combined = g.active.concat(g.deactivated)
      .sort((a, b) => groupPos(a) - groupPos(b));

    const details = document.createElement('details');
    details.className = 'ctx-group';
    details.open = true;

    const summary = document.createElement('summary');
    summary.textContent = where + ' (' + combined.length + ')';
    details.appendChild(summary);

    combined.forEach(e => appendItem(details, e, activeIds.has(e.key + '|' + e.scope)));

    list.appendChild(details);
  });

  const holder = document.getElementById('ctx-list-holder');
  if (holder) holder.appendChild(list);
}

async function loadCtxEntries() {
  setBusy(true, 'Kontextmenü-Einträge werden ermittelt …');
  try {
    const [active, deactivated] = await Promise.all([ListContextMenu(), ListDeactivated()]);
    ctxEntries = active || [];
    ctxDeactivated = deactivated || [];
    // Positionskarte für die Anzeige aufbauen: pro Gruppe aktive zuerst
    // (in geladener Reihenfolge), darunter die deaktivierten Einträge.
    ctxOrder = new Map();
    let pos = 0;
    const remember = e => {
      const id = e.key + '|' + e.scope;
      if (!ctxOrder.has(id)) ctxOrder.set(id, pos++);
    };
    active.forEach(remember);
    deactivated.forEach(remember);
    ctxLoaded = true;
    renderCtxList();
    await maybeRestartExplorer();
  } catch (e) {
    alert('Fehler beim Laden der Einträge: ' + (e && e.message ? e.message : e));
  } finally {
    setBusy(false);
  }
}

// Baut die Oberflaeche des separaten Kontextmenü-Verwaltungsfensters
// (WinTweak.exe --ctxwindow): Beschreibung, Suche, Liste, Aktualisieren-Button.
function renderCtxWindow() {
  ctxContainer.innerHTML = '';
  const section = document.createElement('section');
  section.className = 'category';

  const header = document.createElement('div');
  header.className = 'category-header';
  header.textContent = 'Kontextmenü-Verwaltung';
  section.appendChild(header);

  const intro = document.createElement('div');
  intro.className = 'ctx-intro';
  intro.textContent = 'Hier sehen Sie alle Einträge, die erscheinen, wenn Sie im Explorer mit der rechten Maustaste auf Dateien, Ordner oder Laufwerke klicken. Die Einträge sind nach Bereichen sortiert und lassen sich oben durchsuchen.\n\nEintrag abhäkeln: Der Eintrag wird aus dem Menü entfernt. Er bleibt hier sichtbar und lässt sich jederzeit wieder anhäkeln.\nEintrag anhäkeln: Ein entfernter Eintrag wird wieder ins Menü zurückgeholt.';
  section.appendChild(intro);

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

  const holder = document.createElement('div');
  holder.id = 'ctx-list-holder';
  section.appendChild(holder);

  const actions = document.createElement('div');
  actions.className = 'ctx-actions';
  const btn = document.createElement('button');
  btn.className = 'action-btn';
  btn.textContent = 'Einträge aktualisieren';
  btn.addEventListener('click', loadCtxEntries);
  actions.appendChild(btn);
  section.appendChild(actions);

  ctxContainer.appendChild(section);
  renderCtxList();
}

// Start: Hauptfenster oder Kontextmenü-Verwaltungsfenster?
(async () => {
  try {
    const info = await GetWindowInfo();
    if (info.mode === 'ctx') {
      document.body.classList.add('ctx-window');
      document.querySelector('header h1').textContent = 'Kontextmenü-Verwaltung';
      if (info.admin) {
        statusbar.className = 'admin';
        statusText.textContent = 'Ausgeführt als Administrator – alle Einträge können entfernt werden.';
      } else {
        statusbar.className = 'user';
        statusText.textContent = 'Ohne Administratorrechte – das Entfernen von System-Einträgen fordert einmalig einen UAC-Dialog.';
      }
      renderCtxWindow();
      loadCtxEntries();
    } else {
      ctxContainer.innerHTML = ''; // Initial-Ladehinweis entfernen (wird im Hauptfenster nicht genutzt)
      refresh();
    }
  } catch (e) {
    statusText.textContent = 'Fehler beim Initialisieren: ' + e;
  }
})();
