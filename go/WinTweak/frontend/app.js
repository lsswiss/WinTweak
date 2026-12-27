import { GetState, Toggle, RunAction } from './wailsjs/go/main/App.js';
import { EventsOn } from './wailsjs/runtime/runtime.js';

const content = document.getElementById('content');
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

refresh();
