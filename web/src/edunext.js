// Reads quiz result exports from Edunext (.xlsx) entirely in the browser:
// a tiny ZIP reader (the browser's DecompressionStream does the inflating) and
// just enough SpreadsheetML to get the cell text. Nothing is uploaded anywhere.

import { normKey, formatGrade } from './lib.js';

const u16 = (b, o) => b[o] | (b[o + 1] << 8);
const u32 = (b, o) => (b[o] | (b[o + 1] << 8) | (b[o + 2] << 16) | (b[o + 3] << 24)) >>> 0;

/** Map of entry name → () => Promise<Uint8Array> for a ZIP archive. */
function unzip(bytes) {
  let eocd = -1;
  for (let i = bytes.length - 22; i >= Math.max(0, bytes.length - 65557); i--) {
    if (u32(bytes, i) === 0x06054b50) { eocd = i; break; }
  }
  if (eocd < 0) throw new Error('Không phải file Excel (.xlsx)');
  const count = u16(bytes, eocd + 10);
  let p = u32(bytes, eocd + 16);
  const names = new TextDecoder();
  const out = new Map();
  for (let n = 0; n < count; n++) {
    if (u32(bytes, p) !== 0x02014b50) throw new Error('File .xlsx bị hỏng');
    const method = u16(bytes, p + 10);
    const size = u32(bytes, p + 20);
    const nameLen = u16(bytes, p + 28);
    const skip = nameLen + u16(bytes, p + 30) + u16(bytes, p + 32);
    const local = u32(bytes, p + 42);
    const name = names.decode(bytes.subarray(p + 46, p + 46 + nameLen));
    out.set(name, async () => {
      const start = local + 30 + u16(bytes, local + 26) + u16(bytes, local + 28);
      const data = bytes.subarray(start, start + size);
      if (method === 0) return data;
      if (method !== 8) throw new Error('File .xlsx dùng kiểu nén không hỗ trợ');
      const stream = new Blob([data]).stream().pipeThrough(new DecompressionStream('deflate-raw'));
      return new Uint8Array(await new Response(stream).arrayBuffer());
    });
    p += 46 + skip;
  }
  return out;
}

const xml = (bytes) => new DOMParser().parseFromString(new TextDecoder().decode(bytes), 'application/xml');
const kids = (el, tag) => [...el.getElementsByTagNameNS('*', tag)];
const colIndex = (ref) => [...ref.replace(/\d+$/, '')].reduce((n, ch) => n * 26 + ch.charCodeAt(0) - 64, 0) - 1;

/** Rows (arrays of cell text) of the first worksheet of an .xlsx file. */
export async function readXlsx(file) {
  const zip = unzip(new Uint8Array(await file.arrayBuffer()));
  const sheetName = zip.has('xl/worksheets/sheet1.xml')
    ? 'xl/worksheets/sheet1.xml'
    : [...zip.keys()].find((k) => /^xl\/worksheets\/[^/]+\.xml$/.test(k));
  if (!sheetName) throw new Error('File Excel không có trang tính nào');
  const shared = zip.has('xl/sharedStrings.xml')
    ? kids(xml(await zip.get('xl/sharedStrings.xml')()).documentElement, 'si').map((si) => kids(si, 't').map((t) => t.textContent).join(''))
    : [];
  const sheet = xml(await zip.get(sheetName)());
  return kids(sheet.documentElement, 'row').map((row) => {
    const cells = [];
    for (const c of kids(row, 'c')) {
      const t = c.getAttribute('t');
      const v = kids(c, 'v')[0]?.textContent ?? '';
      const text = t === 's' ? shared[Number(v)] ?? '' : t === 'inlineStr' ? kids(c, 't').map((x) => x.textContent).join('') : v;
      cells[c.getAttribute('r') ? colIndex(c.getAttribute('r')) : cells.length] = text.trim();
    }
    return Array.from(cells, (x) => x ?? '');
  });
}

/**
 * What an Edunext export's file name says, e.g.
 * "CLASSCODE_SD21302-JAV203-HAH7FPTEDUVN-Q4_13_12_2026.xlsx" → { class: 'SD21302', subject: 'JAV203', quiz: 4 }.
 */
export function edunextName(name) {
  const m = /^CLASSCODE_([^-]+)-([^-]+)-.*?-Q(\d+)(?:[_.-]|$)/i.exec(name);
  return m ? { class: m[1], subject: m[2], quiz: Number(m[3]) } : null;
}

/**
 * Student rolls and grades from an Edunext quiz export: RollNumber (column A)
 * and FinalScore (column G) on a 100 scale → 10 scale with one decimal.
 * Non-numeric scores ("Missing", "Not submitted") come back with value '' and the text as note.
 */
export async function readEdunext(file) {
  const rows = await readXlsx(file);
  const head = rows.findIndex((r) => r.some((c) => normKey(c) === 'rollnumber'));
  const hdr = head >= 0 ? rows[head].map(normKey) : [];
  const rollCol = head >= 0 ? hdr.indexOf('rollnumber') : 0;
  const scoreCol = hdr.indexOf('finalscore') >= 0 ? hdr.indexOf('finalscore') : 6;
  if (head < 0 && !rows.length) throw new Error('File không có dữ liệu');
  const out = [];
  for (const r of rows.slice(head + 1)) {
    const roll = (r[rollCol] ?? '').trim();
    if (!roll) continue;
    const raw = (r[scoreCol] ?? '').trim();
    const n = Number(raw.replace(',', '.'));
    const ok = raw !== '' && Number.isFinite(n) && n >= 0 && n <= 100;
    out.push({ roll, raw, value: ok ? formatGrade(String(Math.round(n) / 10)) : '', note: ok ? '' : raw || 'Không có điểm' });
  }
  if (!out.length) throw new Error('Không tìm thấy cột RollNumber / FinalScore');
  return { name: file.name, meta: edunextName(file.name), rows: out };
}
