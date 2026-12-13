// Answers the app's /api/… requests inside the browser (web build), with the
// same paths, bodies and status codes as the Go server in main.go. Responses
// are built locally; no request ever leaves the page.

import * as st from './store.js';
import { decode, encode, normalize, validate } from './fg.js';

const json = (v, status = 200) => new Response(JSON.stringify(v), { status, headers: { 'Content-Type': 'application/json' } });
const fail = (status, message) => new Response(message, { status });
const file = (content, name) =>
  new Response(content, { headers: { 'Content-Type': 'application/octet-stream', 'X-Filename': encodeURIComponent(name) } });

/** Name an uploaded file gets (mirrors uploadName in main.go). */
function uploadName(original) {
  let name = original.split(/[\\/]/).pop();
  name = name.replace(/\.(xml|fg)$/i, '');
  return name.trim() + '.fg';
}

async function bodyJson(init) {
  try {
    return JSON.parse(typeof init.body === 'string' ? init.body : await new Response(init.body).text());
  } catch {
    throw new st.StoreError(400, 'dữ liệu gửi lên không hợp lệ');
  }
}

function stamp(id) {
  const m = /^(\d{4})(\d{2})(\d{2})T(\d{2})(\d{2})(\d{2})/.exec(id);
  if (!m) return id;
  const d = new Date(Date.UTC(+m[1], +m[2] - 1, +m[3], +m[4], +m[5], +m[6]));
  const p = (n) => String(n).padStart(2, '0');
  return `${d.getFullYear()}-${p(d.getMonth() + 1)}-${p(d.getDate())}_${p(d.getHours())}${p(d.getMinutes())}${p(d.getSeconds())}`;
}

/** Saves a downloaded copy the way a browser does (Downloads folder). */
export function saveBlob(content, name) {
  const a = document.createElement('a');
  a.href = URL.createObjectURL(new Blob([content], { type: 'application/octet-stream' }));
  a.download = name;
  document.body.appendChild(a);
  a.click();
  a.remove();
  setTimeout(() => URL.revokeObjectURL(a.href), 1000);
}

export async function handle(path, init = {}) {
  const method = (init.method ?? 'GET').toUpperCase();
  const url = new URL(path, 'http://local');
  const parts = url.pathname.split('/').filter(Boolean).map(decodeURIComponent); // ['api', …]
  if (parts[0] !== 'api') return fail(404, 'Not Found');
  const [, a, name, b, id, c] = parts;
  try {
    if (a === 'info' && method === 'GET') return json({ app: 'fmark', version: import.meta.env.VITE_VERSION || 'web', dataDir: '', mode: 'web' });

    if (a === 'settings') {
      if (method === 'GET') return json(await st.getSettings());
      if (method === 'PUT') return json(await st.putSettings(await bodyJson(init)));
    }

    if (a === 'backup') {
      if (method === 'GET') return json({ app: 'fmark', format: 1, created: Date.now(), settings: await st.getSettings(), files: await st.exportAll() });
      if (method === 'POST') {
        const doc = await bodyJson(init);
        if (doc?.app !== 'fmark' || !Array.isArray(doc.files)) return fail(422, 'không phải tệp sao lưu của f-mark');
        const res = await st.importAll(doc.files);
        const cur = await st.getSettings();
        if (!cur.formUrl && doc.settings?.formUrl) await st.putSettings(doc.settings);
        return json(res);
      }
    }

    if (a === 'files') {
      if (!name) {
        if (method === 'GET') return json(await st.list());
        if (method === 'POST') {
          const form = init.body;
          const f = form?.get?.('file');
          if (!f) return fail(400, 'thiếu tệp tải lên');
          const target = form.get('name') || uploadName(f.name ?? 'tep.fg');
          const v = await st.upload(target, await f.text(), form.get('replace') === '1');
          return json({ name: target, version: v });
        }
      } else if (!b) {
        if (method === 'GET') {
          const raw = await st.read(name);
          let f;
          try {
            f = decode(raw);
          } catch (e) {
            return fail(422, e.message);
          }
          return json({ name, lossless: encode(f) === raw.trim(), data: f });
        }
        if (method === 'PUT') {
          const f = normalize(await bodyJson(init));
          const bad = validate(f);
          if (bad) return fail(400, bad);
          const v = url.searchParams.get('auto') === '1' ? await st.autosave(name, f) : await st.save(name, f);
          return json({ version: v });
        }
        if (method === 'PATCH') {
          const to = String((await bodyJson(init)).name ?? '').trim();
          await st.rename(name, to);
          return json({ name: to });
        }
        if (method === 'DELETE') return json({ trash: await st.remove(name) });
      } else if (b === 'download' && method === 'GET') {
        return file(await st.read(name), name);
      } else if (b === 'handoff' && method === 'POST') {
        // A web page cannot write into Downloads or open a folder: download it.
        const raw = await st.read(name);
        saveBlob(raw, name);
        return json({ path: '', downloaded: true, size: raw.length });
      } else if (b === 'versions') {
        if (!id) {
          if (method === 'GET') return json(await st.versions(name));
          if (method === 'POST') return json({ version: await st.checkpoint(name) });
        } else if (c === 'download' && method === 'GET') {
          return file(await st.versionContent(name, id), `${name.replace(/\.fg$/i, '')}@${stamp(id)}.fg`);
        } else if (c === 'restore' && method === 'POST') {
          return json({ version: await st.restore(name, id) });
        }
      }
    }
    return fail(404, 'Not Found');
  } catch (e) {
    if (e instanceof st.StoreError) return fail(e.status, e.message);
    console.error(e);
    return fail(500, e?.message || String(e));
  }
}
