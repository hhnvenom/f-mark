// Reads and writes .fg grade files in the browser — a port of fg/fg.go.
//
// A .fg file is an XML document (root <TeacherGrade>) whose UTF-8 bytes are
// stored as lowercase hex pairs separated by single spaces.

const utf8 = new TextEncoder();
const utf8d = new TextDecoder('utf-8', { fatal: false });

/** raw: string (file text). True when it is plain XML rather than hex. */
export function isPlainXML(raw) {
  const t = raw.replace(/^﻿/, '').trim();
  return t.startsWith('<');
}

const ROOT_END = '</TeacherGrade>';

// The school's grading tool sometimes overwrites a longer file without
// truncating it, leaving the tail of the old version (often starting mid-pair)
// after </TeacherGrade>: once the document is complete, an unreadable group
// ends the decoding instead of failing it.
function hexToText(raw) {
  const tokens = raw.trim().split(/\s+/).filter(Boolean);
  const chunks = [];
  for (const tok of tokens) {
    if (tok.length % 2 || /[^0-9a-fA-F]/.test(tok)) {
      const sofar = utf8d.decode(concat(chunks));
      if (sofar.includes(ROOT_END)) return sofar;
      throw new Error('không phải định dạng .fg (hex) hay XML');
    }
    const b = new Uint8Array(tok.length / 2);
    for (let i = 0; i < b.length; i++) b[i] = parseInt(tok.substr(i * 2, 2), 16);
    chunks.push(b);
  }
  return utf8d.decode(concat(chunks));
}

function concat(chunks) {
  const out = new Uint8Array(chunks.reduce((n, c) => n + c.length, 0));
  let o = 0;
  for (const c of chunks) (out.set(c, o), (o += c.length));
  return out;
}

/** Drops whatever follows the first </TeacherGrade> (a leftover tail of an older version). */
function trimAfterRoot(xml) {
  const i = xml.indexOf(ROOT_END);
  return i >= 0 ? xml.slice(0, i + ROOT_END.length) : xml;
}

const kids = (el, tag) => [...el.children].filter((c) => c.tagName === tag);
const kid = (el, tag) => kids(el, tag)[0];
const text = (el, tag) => kid(el, tag)?.textContent ?? '';

/** Parses .fg text (hex or XML). Throws Error with a Vietnamese message. */
export function decode(raw) {
  const xml = trimAfterRoot(isPlainXML(raw) ? raw.replace(/^﻿/, '').trim() : hexToText(raw));
  const doc = new DOMParser().parseFromString(xml, 'application/xml');
  const err = doc.querySelector('parsererror');
  if (err) throw new Error('XML không hợp lệ: ' + (err.textContent || '').split('\n')[0]);
  const root = doc.documentElement;
  if (root.tagName !== 'TeacherGrade') throw new Error('XML không hợp lệ: gốc phải là <TeacherGrade>');
  const classes = [];
  const scg = kid(root, 'SubjectClassGrades');
  for (const c of scg ? kids(scg, 'SubjectClassGrade') : []) {
    const students = [];
    const sts = kid(c, 'Students');
    for (const s of sts ? kids(sts, 'Student') : []) {
      const grades = [];
      const gs = kid(s, 'Grades');
      for (const g of gs ? kids(gs, 'GradeComponent') : []) grades.push({ component: text(g, 'Component'), grade: text(g, 'Grade') });
      students.push({ roll: text(s, 'Roll'), name: text(s, 'Name'), grades });
    }
    const comps = kid(c, 'Components');
    classes.push({
      subject: text(c, 'Subject'),
      class: text(c, 'Class'),
      students,
      components: comps ? kids(comps, 'string').map((e) => e.textContent ?? '') : [],
    });
  }
  return {
    version: text(root, 'Version'),
    semester: text(root, 'Semester'),
    login: text(root, 'Login'),
    password: text(root, 'Password'),
    classes,
  };
}

/** Fills missing arrays/strings, as Go's Normalize and JSON decoding do. */
export function normalize(f) {
  const str = (v) => (v == null ? '' : String(v));
  return {
    version: str(f.version),
    semester: str(f.semester),
    login: str(f.login),
    password: str(f.password),
    classes: (f.classes ?? []).map((c) => ({
      subject: str(c.subject),
      class: str(c.class),
      students: (c.students ?? []).map((s) => ({
        roll: str(s.roll),
        name: str(s.name),
        grades: (s.grades ?? []).map((g) => ({ component: str(g.component), grade: str(g.grade) })),
      })),
      components: (c.components ?? []).map(str),
    })),
  };
}

/** Same checks as fg.Validate; returns an error message or ''. */
export function validate(f) {
  for (const c of f.classes) {
    const where = `${c.subject} · ${c.class}`;
    for (const s of c.students) {
      if (!s.roll.trim()) return `${where}: có sinh viên thiếu mã (Roll)`;
      for (const g of s.grades) {
        if (g.grade === '') continue; // not entered yet: written as <Grade xsi:nil="true" />
        const v = Number(g.grade);
        if (g.grade.trim() === '' || !/^[+-]?(\d+\.?\d*|\.\d+)([eE][+-]?\d+)?$/.test(g.grade) || !Number.isFinite(v) || v < 0 || v > 10)
          return `${where}: điểm "${g.grade}" của ${s.roll} (${g.component}) không hợp lệ, phải trong khoảng 0–10`;
      }
    }
  }
  return '';
}

const HEADER =
  '<?xml version="1.0" encoding="utf-8"?>' +
  '<TeacherGrade xmlns:xsi="http://www.w3.org/2001/XMLSchema-instance" xmlns:xsd="http://www.w3.org/2001/XMLSchema">';

// How the school's tool writes a grade not entered yet.
const NIL_GRADE = '<Grade xsi:nil="true" />';

const esc = (s) => s.replace(/&/g, '&amp;').replace(/</g, '&lt;').replace(/>/g, '&gt;');

/** Serializes like the grading tool: one line, explicit open/close tags. */
export function toXML(f) {
  const out = [HEADER];
  const el = (tag, t) => out.push(`<${tag}>${esc(t)}</${tag}>`);
  el('Version', f.version);
  el('Semester', f.semester);
  el('Login', f.login);
  el('Password', f.password);
  out.push('<SubjectClassGrades>');
  for (const c of f.classes) {
    out.push('<SubjectClassGrade>');
    el('Subject', c.subject);
    el('Class', c.class);
    out.push('<Students>');
    for (const s of c.students) {
      out.push('<Student>');
      el('Roll', s.roll);
      el('Name', s.name);
      out.push('<Grades>');
      for (const g of s.grades) {
        out.push('<GradeComponent>');
        el('Component', g.component);
        if (g.grade === '') out.push(NIL_GRADE);
        else el('Grade', g.grade);
        out.push('</GradeComponent>');
      }
      out.push('</Grades></Student>');
    }
    out.push('</Students><Components>');
    for (const n of c.components) el('string', n);
    out.push('</Components></SubjectClassGrade>');
  }
  out.push('</SubjectClassGrades></TeacherGrade>');
  return out.join('');
}

const HEX = [...Array(256)].map((_, i) => i.toString(16).padStart(2, '0'));

/** The on-disk (hex) form of the file, as a string. */
export function encode(f) {
  const bytes = utf8.encode(toXML(f));
  const parts = new Array(bytes.length);
  for (let i = 0; i < bytes.length; i++) parts[i] = HEX[bytes[i]];
  return parts.join(' ');
}

export function summarize(f) {
  return {
    semester: f.semester,
    login: f.login,
    classes: f.classes.length,
    students: f.classes.reduce((n, c) => n + c.students.length, 0),
  };
}

/** Counts grade cells and students that differ between two versions. */
export function diff(a, b) {
  const collect = (f) => {
    const g = new Map();
    const st = new Set();
    for (const c of f.classes)
      for (const s of c.students) {
        st.add(JSON.stringify([c.subject, c.class, s.roll]));
        for (const gr of s.grades) g.set(JSON.stringify([c.subject, c.class, s.roll, gr.component]), gr.grade);
      }
    return [g, st];
  };
  const [ga, sa] = collect(a);
  const [gb, sb] = collect(b);
  let grades = 0;
  let students = 0;
  for (const [k, v] of ga) if (!gb.has(k) || gb.get(k) !== v) grades++;
  for (const k of gb.keys()) if (!ga.has(k)) grades++;
  for (const k of sa) if (!sb.has(k)) students++;
  for (const k of sb) if (!sa.has(k)) students++;
  return { grades, students };
}
