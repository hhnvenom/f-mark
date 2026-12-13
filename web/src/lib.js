// Shared helpers for grade handling.

/** "[Nhóm]Tên" → { group: "Nhóm", label: "Tên" } */
export function splitComponent(name) {
  const m = /^\[(.+?)\]\s*(.*)$/.exec(name);
  return m ? { group: m[1], label: m[2] || m[1] } : { group: '', label: name };
}

export function isValidGrade(v) {
  if (typeof v !== 'string' || !/^\d+(\.\d+)?$/.test(v)) return false;
  const n = Number(v);
  return n >= 0 && n <= 10;
}

/** Normalizes typed input to the file's "8.0" style; invalid input is returned trimmed. */
export function formatGrade(input) {
  const v = String(input).trim().replace(',', '.');
  if (v === '' || !/^\d*\.?\d*$/.test(v) || v === '.') return v;
  const n = Number(v);
  if (!(n >= 0 && n <= 10)) return v;
  const s = String(n);
  return s.includes('.') ? s : s + '.0';
}

export function getGrade(student, component) {
  return student.grades.find((g) => g.component === component)?.grade ?? '';
}

/** Sets, inserts (keeping the class's component order) or removes a grade. */
export function setGrade(student, component, value, components) {
  const i = student.grades.findIndex((g) => g.component === component);
  if (value === '') {
    if (i >= 0) student.grades.splice(i, 1);
  } else if (i >= 0) {
    student.grades[i].grade = value;
  } else {
    const pos = components.indexOf(component);
    let at = student.grades.findIndex((g) => components.indexOf(g.component) > pos);
    if (at < 0) at = student.grades.length;
    student.grades.splice(at, 0, { component, grade: value });
  }
}

export const withoutIds = (doc) => JSON.stringify(doc, (k, v) => (k === '_id' ? undefined : v));

export function downloadCsv(cls) {
  const q = (s) => `"${String(s).replace(/"/g, '""')}"`;
  const rows = [['Roll', 'Name', ...cls.components]];
  for (const st of cls.students) rows.push([st.roll, st.name, ...cls.components.map((c) => getGrade(st, c))]);
  const csv = '﻿' + rows.map((r) => r.map(q).join(',')).join('\r\n');
  const a = document.createElement('a');
  a.href = URL.createObjectURL(new Blob([csv], { type: 'text/csv;charset=utf-8' }));
  a.download = `${cls.subject}-${cls.class}.csv`;
  a.click();
  URL.revokeObjectURL(a.href);
}

// ---------- API & formatting ----------

export const enc = encodeURIComponent;

/**
 * Which build this is. 'desktop': the Go app serves the page and /api on this
 * machine. 'web': a static site; /api is answered inside the browser
 * (src/local) and the page's CSP forbids any network connection.
 */
export const WEB = import.meta.env.VITE_TARGET === 'web';

/**
 * Desktop downloads: always the newest GitHub Release of the repo the app was
 * built from, so the links never need updating. null when no repo was set.
 */
const REPO = import.meta.env.VITE_FMARK_REPO;
export const DOWNLOADS = /^[\w.-]+\/[\w.-]+$/.test(REPO ?? '')
  ? {
      mac: `https://github.com/${REPO}/releases/latest/download/fmark-macos.zip`,
      win: `https://github.com/${REPO}/releases/latest/download/fmark-windows-x64.zip`,
      page: `https://github.com/${REPO}/releases/latest`,
    }
  : null;
/** The repo page, where visitors can star f-mark (a plain link: no request is made from the app). */
export const REPO_URL = DOWNLOADS ? `https://github.com/${REPO}` : null;
/** Version of this build, e.g. "2026.12.13" ("dev" when built without build.sh). */
export const VERSION = import.meta.env.VITE_VERSION;
/**
 * File-picker filters. Phones and tablets (iOS above all) grey out files whose
 * extension they don't know, such as .fg from Google Drive, so there the picker
 * shows every file and the content is checked after picking instead.
 */
const TOUCH = typeof matchMedia !== 'undefined' && matchMedia('(pointer: coarse)').matches;
export const FG_ACCEPT = TOUCH ? undefined : '.fg,.xml';
export const XLSX_ACCEPT = TOUCH ? undefined : '.xlsx';
export const IS_MAC = typeof navigator !== 'undefined' && /Mac/i.test(navigator.platform || navigator.userAgent);

/** The Content-Security-Policy connect-src of this build, shown to users. */
export const CONNECT_SRC = WEB ? "connect-src 'none'" : "connect-src 'self'";

let local;
/** Sends an /api request to the right place and returns a Response. */
export async function request(path, options = {}) {
  if (WEB) {
    local ??= import('./local/router.js');
    return (await local).handle(path, options);
  }
  // The server refuses writes without this header (blocks cross-site requests).
  return fetch(path, { ...options, headers: { 'X-Fmark': '1', ...options.headers } });
}

/** Requests a file from /api and saves it like a download. */
export async function download(path, fallbackName) {
  const res = await request(path);
  if (!res.ok) throw new Error((await res.text()) || `Lỗi ${res.status}`);
  const blob = await res.blob();
  const name = decodeURIComponent(res.headers.get('X-Filename') ?? '') || nameFromDisposition(res.headers.get('Content-Disposition')) || fallbackName;
  saveBlobAs(blob, name);
  return name;
}

function nameFromDisposition(h) {
  const m = /filename\*=UTF-8''([^;]+)/i.exec(h ?? '');
  return m ? decodeURIComponent(m[1]) : '';
}

export function saveBlobAs(blob, name) {
  const a = document.createElement('a');
  a.href = URL.createObjectURL(blob);
  a.download = name;
  document.body.appendChild(a);
  a.click();
  a.remove();
  setTimeout(() => URL.revokeObjectURL(a.href), 1000);
}

/** fetch wrapper: JSON in/out; throws Error with .status and the server's message. */
export async function api(path, options = {}) {
  const res = await request(path, options);
  if (!res.ok) {
    const err = new Error((await res.text()) || `Lỗi ${res.status}`);
    err.status = res.status;
    throw err;
  }
  return res.json();
}

export const sendJson = (method, body) => ({
  method,
  headers: { 'Content-Type': 'application/json' },
  body: typeof body === 'string' ? body : JSON.stringify(body),
});

const TERMS = { spring: 1, summer: 2, fall: 3 };

/** Sort key so files come newest semester first: "Fall 2026" > "Summer 2026" > "Spring 2026". */
export function semesterKey(file) {
  const m = /(spring|summer|fall)\s*(\d{4})/i.exec(file.semester || '');
  return m ? Number(m[2]) * 10 + TERMS[m[1].toLowerCase()] : 0;
}

export function sortFiles(files) {
  return [...files].sort((a, b) => semesterKey(b) - semesterKey(a) || b.modified - a.modified);
}

export function fmtTime(ms, seconds = false) {
  const d = new Date(ms);
  const p = (n) => String(n).padStart(2, '0');
  const s = seconds ? `:${p(d.getSeconds())}` : '';
  return `${p(d.getDate())}/${p(d.getMonth() + 1)}/${d.getFullYear()} ${p(d.getHours())}:${p(d.getMinutes())}${s}`;
}

export function fmtAgo(ms) {
  const s = Math.max(0, (Date.now() - ms) / 1000);
  if (s < 60) return 'vừa xong';
  if (s < 3600) return `${Math.floor(s / 60)} phút trước`;
  if (s < 86400) return `${Math.floor(s / 3600)} giờ trước`;
  if (s < 86400 * 30) return `${Math.floor(s / 86400)} ngày trước`;
  return fmtTime(ms).slice(0, 10);
}

export function fmtSize(n) {
  return n < 1024 ? `${n} B` : n < 1 << 20 ? `${(n / 1024).toFixed(0)} KB` : `${(n / (1 << 20)).toFixed(1)} MB`;
}

/** Name an uploaded file gets on the server (mirrors uploadName in main.go). */
export function uploadTarget(name) {
  return name.split(/[\\/]/).pop().replace(/\.(fg|xml)$/i, '').trim() + '.fg';
}

/**
 * Saves the current working copy of `name` where the user chooses. Uses the
 * save dialog where the browser has one (Chrome, Edge), otherwise a normal
 * download. Returns the saved file name, or null if the user cancelled.
 */
export async function exportFile(name) {
  const res = await request(`/api/files/${enc(name)}/download`);
  if (!res.ok) throw new Error((await res.text()) || `Lỗi ${res.status}`);
  const blob = await res.blob();
  if (window.showSaveFilePicker) {
    let handle;
    try {
      handle = await window.showSaveFilePicker({
        suggestedName: name,
        types: [{ description: 'Tệp điểm (.fg)', accept: { 'application/octet-stream': ['.fg'] } }],
      });
    } catch (e) {
      if (e.name === 'AbortError') return null;
      throw e;
    }
    const w = await handle.createWritable();
    await w.write(blob);
    await w.close();
    return handle.name;
  }
  const a = document.createElement('a');
  a.href = URL.createObjectURL(blob);
  a.download = name;
  a.click();
  setTimeout(() => URL.revokeObjectURL(a.href), 2000);
  return name;
}

// ---------- Google Form handoff ----------

/**
 * Reads a Google Form link. Returns { base, id, entry } where base is the
 * form's viewform URL and entry the first prefilled question id found in the
 * link (from a "get prefilled link" URL), or null if it is not a form link.
 */
export function parseFormUrl(input) {
  let u;
  try {
    u = new URL(String(input).trim());
  } catch {
    return null;
  }
  if (u.protocol !== 'https:' || u.hostname !== 'docs.google.com') return null;
  const m = /^\/forms(?:\/u\/\d+)?\/d\/(e\/)?([\w-]+)/.exec(u.pathname);
  if (!m) return null;
  let entry = '';
  for (const k of u.searchParams.keys()) {
    const e = /^entry\.(\d+)$/.exec(k);
    if (e) {
      entry = e[1];
      break;
    }
  }
  return { base: `https://docs.google.com/forms/d/${m[1] ?? ''}${m[2]}/viewform`, id: m[2], entry };
}

/** The form link with the teacher name filled in when the question id is known. */
export function formLink(base, entry, name) {
  if (!entry || !name) return base;
  return `${base}?usp=pp_url&entry.${entry}=${encodeURIComponent(name)}`;
}

// ---------- multi-column paste ----------

/** Lowercase ASCII letters and digits only: "Đánh giá GĐ 2" → "danhgiagd2". */
export function normKey(s) {
  return String(s)
    .toLowerCase()
    .replace(/đ/g, 'd')
    .normalize('NFD')
    .replace(/[̀-ͯ]/g, '')
    .replace(/[^a-z0-9]/g, '');
}

// Short codes teachers use in spreadsheet headers → start of the component name.
const CODE_ALIASES = {
  l: ['lab'],
  lab: ['lab'],
  q: ['quiz'],
  quiz: ['quiz'],
  a: ['danhgiaassignmentgd', 'assignmentgd', 'assignment', 'asm'],
  asm: ['danhgiaassignmentgd', 'assignmentgd', 'assignment', 'asm'],
  g: ['danhgiagd', 'gd'],
  gd: ['danhgiagd', 'gd'],
};

const initials = (label) =>
  label
    .toLowerCase()
    .replace(/đ/g, 'd')
    .normalize('NFD')
    .replace(/[̀-ͯ]/g, '')
    .split(/[^a-z0-9]+/)
    .filter(Boolean)
    .map((w) => (/^\d+$/.test(w) ? w : w[0]))
    .join('');

/**
 * Finds the component a spreadsheet header refers to: the full name
 * ("Lab 5"), a short code ("L5", "Q3", "A2", "G3") or the initials of the
 * name ("BVA" for "Bảo vệ Assignment"). Returns '' when nothing fits.
 */
export function matchComponent(header, components) {
  const h = normKey(header);
  if (!h) return '';
  const labels = components.map((c) => ({ c, key: normKey(splitComponent(c).label) }));
  const exact = labels.find((l) => l.key === h);
  if (exact) return exact.c;
  const m = /^([a-z]+)(\d+)$/.exec(h);
  if (m && CODE_ALIASES[m[1]]) {
    for (const prefix of CODE_ALIASES[m[1]]) {
      const hit = labels.find((l) => l.key === prefix + m[2]);
      if (hit) return hit.c;
    }
  }
  const byInitials = components.find((c) => initials(splitComponent(c).label) === h);
  return byInitials ?? '';
}

/**
 * Parses a block copied from a spreadsheet: a header row naming each grade
 * column, then rows of (roll, grade) pairs under each header. With tabs
 * (a real spreadsheet copy) blocks are found by column position, so empty
 * spacer columns are fine; without tabs, pairs are read in header order.
 * Returns { columns: [{ header, rows: [{ line, roll, raw }] }], error }.
 */
export function parseMultiColumns(text) {
  const lines = text.replace(/\r/g, '').split('\n');
  while (lines.length && !lines[0].trim()) lines.shift();
  while (lines.length && !lines[lines.length - 1].trim()) lines.pop();
  if (lines.length < 2) return { columns: [], error: '' };

  const tabbed = lines[0].includes('\t');
  const cellsOf = (l) => (tabbed ? l.split('\t').map((c) => c.trim()) : l.trim().split(/\s+/));
  const head = cellsOf(lines[0]);
  const starts = tabbed ? head.flatMap((c, i) => (c ? [i] : [])) : head.map((_, i) => i * 2);
  const columns = starts.map((i, k) => ({ header: tabbed ? head[i] : head[k], rows: [] }));
  if (!columns.length) return { columns: [], error: 'Dòng đầu phải là tiêu đề các cột điểm (ví dụ L5, Q3, A2).' };

  lines.slice(1).forEach((line, n) => {
    if (!line.trim()) return;
    const cells = cellsOf(line);
    starts.forEach((i, k) => {
      const roll = (cells[i] ?? '').trim();
      const raw = (cells[i + 1] ?? '').trim();
      if (roll || raw) columns[k].rows.push({ line: n + 2, roll, raw });
    });
  });
  return { columns, error: '' };
}

/** Short sidebar name for a grade file: "hah7 - Fall 2026". */
export function fileLabel(f) {
  const s = [f?.login, f?.semester].map((x) => (x ?? '').trim()).filter(Boolean).join(' - ');
  return s || (f?.name ?? '').replace(/\.fg$/i, '');
}

/**
 * Reads Login and Semester from the start of an .fg (hex) or plain XML file
 * without uploading it. Returns { login, semester } ('' when not found).
 */
/** Whether a file's content is a .fg / grade XML (its root is <TeacherGrade>). */
export async function isGradeFile(file) {
  try {
    let text = (await file.slice(0, 4096).text()).replace(/^\uFEFF/, '');
    if (!text.trimStart().startsWith('<')) {
      const hex = text.replace(/[^0-9a-fA-F]/g, '').slice(0, 2048);
      text = new TextDecoder().decode(Uint8Array.from(hex.match(/../g) ?? [], (h) => parseInt(h, 16)));
    }
    return /<TeacherGrade[\s>]/.test(text);
  } catch {
    return false;
  }
}

export async function peekHeader(file) {
  let text = await file.slice(0, 16384).text();
  text = text.replace(/^\uFEFF/, '');
  if (!text.trimStart().startsWith('<')) {
    const hex = text.replace(/[^0-9a-fA-F]/g, '');
    const bytes = new Uint8Array(hex.length >> 1);
    for (let i = 0; i < bytes.length; i++) bytes[i] = parseInt(hex.substr(i * 2, 2), 16);
    text = new TextDecoder().decode(bytes);
  }
  const tag = (t) => (new RegExp(`<${t}>([^<]*)</${t}>`).exec(text)?.[1] ?? '').trim();
  return { login: tag('Login'), semester: tag('Semester') };
}

/* ---------- grade weights (trọng số) ----------
 * .fg files carry no weights, so they come from the faculty's rules, matched on
 * the column names of a class. A class that fits no rule has no scheme
 * (shown as "thiếu trọng số") until a rule for it is added here.
 */
function componentKind(name) {
  const { group, label } = splitComponent(name);
  const k = normKey(label);
  if (/^lab\d+$/.test(k)) return 'lab';
  if (/^quiz\d+$/.test(k)) return 'quiz';
  const gd = /^(?:danhgia)?(?:assignment)?gd(\d)$/.exec(k);
  if (gd) return `gd${gd[1]}`;
  if (k === 'document') return 'doc';
  if (k === 'baihoconline') return 'online';
  if (normKey(group).includes('cuoihocphan') || k.startsWith('baove')) return 'final';
  return 'other';
}

const RULES = [
  {
    // 8 lab × 3,5% + 4 quiz × 3% + GĐ1, GĐ2 × 10% = 60% quá trình; bảo vệ 40%
    need: { lab: 8, quiz: 4, gd1: 1, gd2: 1, final: 1 },
    weight: { lab: 3.5, quiz: 3, gd1: 10, gd2: 10, final: 40 },
    text: 'Lab 3,5% × 8 · Quiz 3% × 4 · GĐ1 10% · GĐ2 10% · Bảo vệ 40%',
  },
  {
    // GĐ1 10% + GĐ2, GĐ3, Document × 15% = 55% quá trình; bảo vệ 45%
    need: { gd1: 1, gd2: 1, gd3: 1, doc: 1, final: 1 },
    weight: { gd1: 10, gd2: 15, gd3: 15, doc: 15, final: 45 },
    text: 'GĐ1 10% · GĐ2 15% · GĐ3 15% · Document 15% · Bảo vệ 45%',
  },
  {
    // như COM108: Bài học online 0% (phải đạt 10 mới được thi) + 4 quiz × 5% + 4 lab × 5%
    // + GĐ1, GĐ2 × 10% = 60% quá trình; bảo vệ 40%
    need: { online: 1, quiz: 4, lab: 4, gd1: 1, gd2: 1, final: 1 },
    weight: { online: 0, quiz: 5, lab: 5, gd1: 10, gd2: 10, final: 40 },
    gates: [{ kind: 'online', min: 10, text: 'Bài học online phải đạt 10' }],
    text: 'Bài học online 0% (cần đạt 10) · Quiz 5% × 4 · Lab 5% × 4 · GĐ1 10% · GĐ2 10% · Bảo vệ 40%',
  },
];

/**
 * The weight scheme for a class's columns, or null when no rule matches.
 * { weights: number[] (% per column), final: column index, process: total % of the
 *   process columns, text: human summary }
 */
export function gradeScheme(components) {
  const kinds = components.map(componentKind);
  const count = {};
  for (const k of kinds) count[k] = (count[k] ?? 0) + 1;
  for (const r of RULES) {
    const keys = Object.keys(r.need);
    if (Object.keys(count).length !== keys.length || keys.some((k) => count[k] !== r.need[k])) continue;
    const weights = kinds.map((k) => r.weight[k]);
    const final = kinds.indexOf('final');
    // Conditions to sit the final besides the process score, e.g. online lessons = 10.
    const gates = (r.gates ?? []).map((g) => ({ ...g, index: kinds.indexOf(g.kind) }));
    return { weights, final, gates, process: 100 - weights[final], text: r.text };
  }
  return null;
}

/**
 * A student's process score (điểm quá trình, scale 10: blank counts as 0),
 * whether that bars them from the final (cấm thi: process < 5), and the overall
 * score once the final grade is in (null before that, or when barred).
 */
export function studentScore(st, components, scheme) {
  let qt = 0;
  let all = 0;
  const val = (c) => {
    const v = getGrade(st, c);
    return isValidGrade(v) ? Number(v) : 0;
  };
  components.forEach((c, i) => {
    const w = scheme.weights[i];
    all += w * val(c);
    if (i !== scheme.final) qt += w * val(c);
  });
  qt /= scheme.process;
  // Why the student may not sit the final (empty: eligible).
  const reasons = [];
  if (qt < 5) reasons.push(`Điểm quá trình ${fmtScore(qt)} < 5`);
  for (const g of scheme.gates) if (val(components[g.index]) < g.min) reasons.push(g.text);
  const banned = reasons.length > 0;
  const fin = getGrade(st, components[scheme.final]);
  const total = !banned && isValidGrade(fin) ? all / 100 : null;
  return { qt, banned, reasons, total };
}

/** Score for display: two decimals, trailing zeros dropped ("7.35", "6.5", "8"). */
export const fmtScore = (n) => (n == null ? '–' : String(Math.round(n * 100) / 100));

/** The quiz columns of a class, in order: [{ name, label, n }] ("Quiz 3" → n = 3). */
export function quizColumns(components) {
  return components
    .map((name) => ({ name, label: splitComponent(name).label, n: Number(/^quiz(\d+)$/.exec(normKey(splitComponent(name).label))?.[1]) }))
    .filter((q) => q.n);
}
