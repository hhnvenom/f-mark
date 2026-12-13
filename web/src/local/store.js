// The web build's storage: the same model as store/store.go, kept in this
// browser's IndexedDB. Nothing here touches the network.
//
//   files     name → { name, content, modified }           working copies (content = .fg text)
//   versions  [name, id] → { name, id, time, reason, …, content }
//   trash     key → { key, name, deleted, file, versions }  deleted files with their history
//   meta      'settings' → { teacherName, formUrl, nameEntry }

import { decode, encode, isPlainXML, summarize, diff } from './fg.js';

export class StoreError extends Error {
  constructor(status, message) {
    super(message);
    this.status = status;
  }
}
const notFound = (what) => new StoreError(404, `${what}: không tìm thấy`);
const exists = (what) => new StoreError(409, `${what}: tệp đã tồn tại`);
const invalidName = () => new StoreError(400, 'tên tệp không hợp lệ: phải có đuôi .fg và không chứa / \\ < > : " | ? *');
const invalidFile = (e) => new StoreError(422, 'tệp không đọc được: ' + e.message);

export const AUTOSAVE_WINDOW = 10 * 60 * 1000;
const ID_RE = /^\d{8}T\d{6}\.\d{9}$/;

export function validName(name) {
  return (
    typeof name === 'string' &&
    name !== '' &&
    name.length <= 200 &&
    !name.startsWith('.') &&
    !/[/\\<>:"|?*\u0000-\u001f\u007f]/.test(name) &&
    name.replace(/[. ]+$/, '') === name &&
    /\.fg$/i.test(name)
  );
}

// ---------- IndexedDB plumbing ----------

let dbp;
function db() {
  dbp ??= new Promise((resolve, reject) => {
    const req = indexedDB.open('f-mark', 1);
    req.onupgradeneeded = () => {
      const d = req.result;
      d.createObjectStore('files', { keyPath: 'name' });
      const v = d.createObjectStore('versions', { keyPath: ['name', 'id'] });
      v.createIndex('byName', 'name');
      d.createObjectStore('trash', { keyPath: 'key' });
      d.createObjectStore('meta');
    };
    req.onsuccess = () => resolve(req.result);
    req.onerror = () => reject(req.error);
  });
  return dbp;
}

const done = (req) =>
  new Promise((resolve, reject) => {
    req.onsuccess = () => resolve(req.result);
    req.onerror = () => reject(req.error);
  });

/** Runs fn(stores) in one read-write transaction over all stores; serializes writers. */
let queue = Promise.resolve();
function tx(fn, mode = 'readwrite') {
  const run = async () => {
    const d = await db();
    const t = d.transaction(['files', 'versions', 'trash', 'meta'], mode);
    const s = { files: t.objectStore('files'), versions: t.objectStore('versions'), trash: t.objectStore('trash'), meta: t.objectStore('meta') };
    const finished = new Promise((resolve, reject) => {
      t.oncomplete = resolve;
      t.onerror = () => reject(t.error);
      t.onabort = () => reject(t.error ?? new Error('giao dịch bị huỷ'));
    });
    let result;
    try {
      result = await fn(s);
    } catch (e) {
      try { t.abort(); } catch {}
      throw e;
    }
    await finished;
    return result;
  };
  // Writers go one at a time, like the Go store's mutex.
  const p = queue.then(run, run);
  queue = p.catch(() => {});
  return p;
}

// IndexedDB transactions close when the event loop is idle, so nothing async
// but IDB requests may run inside them: hashes and parsing happen before.
async function sha256(text) {
  const buf = await crypto.subtle.digest('SHA-256', new TextEncoder().encode(text));
  return [...new Uint8Array(buf)].map((b) => b.toString(16).padStart(2, '0')).join('');
}

const getFile = (s, name) => done(s.files.get(name));
const listVersions = async (s, name) =>
  (await done(s.versions.index('byName').getAll(name))).sort((a, b) => (a.id < b.id ? 1 : -1));

// ---------- ids ----------

let lastId = '';
/** Version id in the Go store's format (UTC, nanoseconds), unique and increasing. */
function newId(ms = Date.now()) {
  const d = new Date(ms);
  const p = (n, w = 2) => String(n).padStart(w, '0');
  let id = `${d.getUTCFullYear()}${p(d.getUTCMonth() + 1)}${p(d.getUTCDate())}T${p(d.getUTCHours())}${p(d.getUTCMinutes())}${p(d.getUTCSeconds())}.${p(d.getUTCMilliseconds(), 3)}000000`;
  if (id <= lastId) {
    // Same millisecond: bump the nanosecond part.
    const n = BigInt(lastId.slice(16)) + 1n;
    id = lastId.slice(0, 16) + n.toString().padStart(9, '0');
  }
  lastId = id;
  return id;
}

const meta = (v) => {
  const { content, name, ...rest } = v;
  return rest;
};

// Precomputes what a new version needs (outside any transaction).
async function prepare(content, prevContent) {
  const out = { content, hash: await sha256(content), size: new TextEncoder().encode(content).length, summary: null, changes: null };
  try {
    const f = decode(content);
    out.summary = summarize(f);
    if (prevContent != null) {
      try {
        out.changes = diff(decode(prevContent), f);
      } catch {}
    }
  } catch {}
  return out;
}

function makeVersion(name, p, reason, from = '', ms = Date.now()) {
  const v = { name, id: newId(ms), time: ms, reason, size: p.size, hash: p.hash, content: p.content, ...(p.summary ?? { semester: '', login: '', classes: 0, students: 0 }) };
  if (from) v.from = from;
  if (p.changes) v.changes = p.changes;
  return v;
}

// ---------- files ----------

export async function list() {
  const { files, counts } = await tx(async (s) => {
    const files = await done(s.files.getAll());
    const counts = {};
    for (const f of files) counts[f.name] = await done(s.versions.index('byName').count(f.name));
    return { files, counts };
  }, 'readonly');
  const out = [];
  for (const f of files) {
    const info = { name: f.name, size: new TextEncoder().encode(f.content).length, modified: f.modified, semester: '', login: '', classes: 0, students: 0, versions: counts[f.name] };
    try {
      Object.assign(info, summarize(decode(f.content)));
    } catch (e) {
      info.error = e.message;
    }
    if (!info.error && info.versions === 0) {
      await baseline(f.name);
      info.versions = 1;
    }
    out.push(info);
  }
  return out;
}

/** Records the current content as the first version of a file that has none. */
async function baseline(name) {
  const f = await tx((s) => getFile(s, name), 'readonly');
  if (!f) return;
  const p = await prepare(f.content, null);
  await tx(async (s) => {
    if ((await done(s.versions.index('byName').count(name))) === 0) await done(s.versions.put(makeVersion(name, p, 'initial', '', f.modified)));
  });
}

export async function read(name) {
  if (!validName(name)) throw invalidName();
  const f = await tx((s) => getFile(s, name), 'readonly');
  if (!f) throw notFound(`tệp ${name}`);
  return f.content;
}

/** Writes content as the current file and records a version (like store.commit). */
async function commit(name, content, reason, from = '', { mustExist = false, mayExist = true } = {}) {
  const cur = await tx((s) => getFile(s, name), 'readonly');
  if (mustExist && !cur) throw notFound(`tệp ${name}`);
  if (!mayExist && cur) throw exists(name);
  if (cur) await baseline(name);
  if (cur && cur.content === content) {
    const vs = await tx((s) => listVersions(s, name), 'readonly');
    return meta(vs[0]);
  }
  const p = await prepare(content, cur?.content ?? null);
  return tx(async (s) => {
    const now = await getFile(s, name);
    if ((now?.content ?? null) !== (cur?.content ?? null)) throw new StoreError(409, `${name} vừa thay đổi, thử lại`);
    const v = makeVersion(name, p, reason, from);
    await done(s.files.put({ name, content, modified: v.time }));
    await done(s.versions.put(v));
    return meta(v);
  });
}

export async function save(name, f) {
  if (!validName(name)) throw invalidName();
  return commit(name, encode(f), 'save', '', { mustExist: true });
}

/** Like save, but keeps updating one 'autosave' entry for AUTOSAVE_WINDOW. */
export async function autosave(name, f) {
  if (!validName(name)) throw invalidName();
  const content = encode(f);
  const { cur, vs } = await tx(async (s) => ({ cur: await getFile(s, name), vs: await listVersions(s, name) }), 'readonly');
  if (!cur) throw notFound(`tệp ${name}`);
  const top = vs[0];
  if (top && top.reason === 'autosave' && top.content === cur.content && Date.now() - top.time < AUTOSAVE_WINDOW) {
    if (cur.content === content) return meta(top);
    const p = await prepare(content, vs[1]?.content ?? null);
    return tx(async (s) => {
      const now = await getFile(s, name);
      if (now?.content !== cur.content) throw new StoreError(409, `${name} vừa thay đổi, thử lại`);
      const ms = Date.now();
      const v = { ...top, time: ms, size: p.size, hash: p.hash, content, ...(p.summary ?? {}) };
      if (p.changes) v.changes = p.changes;
      else delete v.changes;
      await done(s.files.put({ name, content, modified: ms }));
      await done(s.versions.put(v));
      return meta(v);
    });
  }
  return commit(name, content, 'autosave', '', { mustExist: true });
}

/** Adds a file, or with replace a new version of an existing one. raw: file text. */
export async function upload(name, raw, replace) {
  if (!validName(name)) throw invalidName();
  let f;
  try {
    f = decode(raw);
  } catch (e) {
    throw invalidFile(e);
  }
  const content = isPlainXML(raw) ? encode(f) : raw.trim();
  const has = await tx((s) => getFile(s, name), 'readonly');
  if (has && !replace) throw exists(name);
  return commit(name, content, has ? 'replace' : 'upload');
}

export async function rename(from, to) {
  if (!validName(from) || !validName(to)) throw invalidName();
  return tx(async (s) => {
    const f = await getFile(s, from);
    if (!f) throw notFound(`tệp ${from}`);
    if (from === to) return;
    if (await getFile(s, to)) throw exists(to);
    if ((await done(s.versions.index('byName').count(to))) > 0) throw exists(`lịch sử phiên bản của ${to}`);
    const vs = await listVersions(s, from);
    await done(s.files.delete(from));
    await done(s.files.put({ ...f, name: to }));
    for (const v of vs) {
      await done(s.versions.delete([from, v.id]));
      await done(s.versions.put({ ...v, name: to }));
    }
  });
}

/** Moves a file and its history to the trash store; nothing is erased. */
export async function remove(name) {
  if (!validName(name)) throw invalidName();
  return tx(async (s) => {
    const f = await getFile(s, name);
    if (!f) throw notFound(`tệp ${name}`);
    const vs = await listVersions(s, name);
    const key = `${newId()}_${name}`;
    await done(s.trash.put({ key, name, deleted: Date.now(), file: f, versions: vs }));
    await done(s.files.delete(name));
    for (const v of vs) await done(s.versions.delete([name, v.id]));
    return `trash/${key}`;
  });
}

// ---------- versions ----------

export async function versions(name) {
  if (!validName(name)) throw invalidName();
  const { cur, vs } = await tx(async (s) => ({ cur: await getFile(s, name), vs: await listVersions(s, name) }), 'readonly');
  if (!cur) throw notFound(`tệp ${name}`);
  const out = vs.map(meta);
  const i = vs.findIndex((v) => v.content === cur.content);
  if (i >= 0) out[i].current = true;
  return out;
}

export async function versionContent(name, id) {
  if (!validName(name)) throw invalidName();
  if (!ID_RE.test(id)) throw notFound(`phiên bản ${id}`);
  const v = await tx((s) => done(s.versions.get([name, id])), 'readonly');
  if (!v) throw notFound(`phiên bản ${id}`);
  return v.content;
}

export async function restore(name, id) {
  const content = await versionContent(name, id);
  return commit(name, content, 'restore', id, { mustExist: true });
}

/** Records the current content if the history does not have it yet. */
export async function checkpoint(name) {
  if (!validName(name)) throw invalidName();
  const { cur, vs } = await tx(async (s) => ({ cur: await getFile(s, name), vs: await listVersions(s, name) }), 'readonly');
  if (!cur) throw notFound(`tệp ${name}`);
  if (vs[0] && vs[0].content === cur.content) return meta(vs[0]);
  const p = await prepare(cur.content, vs[0]?.content ?? null);
  return tx(async (s) => {
    const v = makeVersion(name, p, 'manual');
    await done(s.versions.put(v));
    return meta(v);
  });
}

// ---------- settings ----------

export async function getSettings() {
  const v = await tx((s) => done(s.meta.get('settings')), 'readonly');
  return { teacherName: '', formUrl: '', nameEntry: '', ...(v ?? {}) };
}

export async function putSettings(v) {
  const clean = {
    teacherName: String(v.teacherName ?? '').trim(),
    formUrl: String(v.formUrl ?? '').trim(),
    nameEntry: String(v.nameEntry ?? '').trim().replace(/^entry\./, ''),
  };
  await tx((s) => done(s.meta.put(clean, 'settings')));
  return clean;
}

// ---------- backup ----------

export async function exportAll() {
  await list(); // gives every file a baseline version
  const { files, all } = await tx(async (s) => ({ files: await done(s.files.getAll()), all: await done(s.versions.getAll()) }), 'readonly');
  return files.map((f) => ({
    name: f.name,
    content: f.content,
    versions: all
      .filter((v) => v.name === f.name)
      .sort((a, b) => (a.id < b.id ? 1 : -1))
      .map((v) => ({ ...meta(v), content: v.content })),
  }));
}

/** Same rules as store.Import: never overwrites; conflicting files get a new name. */
export async function importAll(files) {
  const res = { imported: [], skipped: [] };
  for (const bf of files ?? []) {
    const name = bf?.name;
    const content = String(bf?.content ?? '').trim();
    if (!validName(name)) {
      res.skipped.push({ name: String(name), error: invalidName().message });
      continue;
    }
    try {
      decode(content);
    } catch (e) {
      res.skipped.push({ name, error: invalidFile(e).message });
      continue;
    }
    const prepared = [];
    for (const bv of bf.versions ?? []) {
      if (!ID_RE.test(bv?.id ?? '')) continue;
      const c = String(bv.content ?? '');
      const { content: _c, current: _cur, name: _n, ...rest } = bv;
      prepared.push({ ...rest, name: '', content: c, size: new TextEncoder().encode(c).length, hash: await sha256(c) });
    }
    try {
      const r = await tx(async (s) => {
        const cur = await getFile(s, name);
        let target = name;
        let merged = false;
        if (cur && cur.content.trim() === content) merged = true;
        else if (cur || (await done(s.versions.index('byName').count(name))) > 0) {
          target = '';
          const base = name.replace(/\.fg$/i, '');
          for (let i = 1; i < 100 && !target; i++) {
            const n = `${base} (khôi phục${i > 1 ? ' ' + i : ''}).fg`;
            if (validName(n) && !(await getFile(s, n)) && (await done(s.versions.index('byName').count(n))) === 0) target = n;
          }
          if (!target) throw exists(name);
        }
        if (!merged) await done(s.files.put({ name: target, content, modified: Date.now() }));
        let added = 0;
        for (const v of prepared) {
          if (await done(s.versions.get([target, v.id]))) continue;
          await done(s.versions.put({ ...v, name: target }));
          added++;
        }
        return { from: name, to: target, versions: added, merged };
      });
      res.imported.push(r);
    } catch (e) {
      res.skipped.push({ name, error: e.message });
    }
  }
  return res;
}
