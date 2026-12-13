<script>
  import { getGrade, fileLabel, gradeScheme, studentScore } from './lib.js';

  // doc: the open file; onOpenClass(index, query) shows a class, filtered to query.
  let { doc, fileName, onOpenClass, onSubmit, onExport } = $props();

  let query = $state('');

  // Lowercase, no Vietnamese accents: "Nguyễn Đức" → "nguyen duc".
  const fold = (s) =>
    String(s).toLowerCase().replace(/đ/g, 'd').normalize('NFD').replace(/[̀-ͯ]/g, '').replace(/\s+/g, ' ').trim();

  const stats = $derived(
    doc.classes.map((c) => {
      // Missing = blank in a column where someone else already has a grade.
      const started = c.components.filter((comp) => c.students.some((s) => getGrade(s, comp) !== ''));
      let filled = 0;
      let missingStudents = 0;
      for (const s of c.students) {
        for (const comp of c.components) if (getGrade(s, comp) !== '') filled++;
        if (started.some((comp) => getGrade(s, comp) === '')) missingStudents++;
      }
      const total = c.students.length * c.components.length;
      const scheme = gradeScheme(c.components);
      const banned = scheme ? c.students.filter((s) => studentScore(s, c.components, scheme).banned).length : 0;
      return { filled, total, missingStudents, scheme, banned, pct: total ? Math.round((filled / total) * 100) : 0 };
    }),
  );

  const hits = $derived.by(() => {
    const q = fold(query);
    if (!q) return [];
    const out = [];
    doc.classes.forEach((c, ci) => {
      for (const s of c.students) {
        if (fold(s.roll).includes(q) || fold(s.name).includes(q)) {
          const filled = c.components.filter((comp) => getGrade(s, comp) !== '').length;
          const missing = c.components.filter((comp) => getGrade(s, comp) === '' && c.students.some((o) => getGrade(o, comp) !== '')).length;
          const scheme = gradeScheme(c.components);
          const banned = scheme ? studentScore(s, c.components, scheme).banned : false;
          out.push({ ci, c, s, filled, missing, banned });
        }
      }
    });
    return out;
  });
  const LIMIT = 200;
</script>

<div class="page-head">
  <div>
    <h1>{fileLabel(doc)}</h1>
    <p>{doc.classes.length} lớp · {doc.classes.reduce((n, c) => n + c.students.length, 0)} sinh viên · <span style="color:var(--dim)">{fileName}</span></p>
  </div>
  <div class="actions">
    <button class="btn" onclick={onSubmit} title="Lưu tệp vào Downloads và mở Google Form để nộp">
      <svg width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M4 12 20 4l-4 16-4-7-8-1z" /><path d="m12 13 8-9" /></svg>
      Nộp lên Google Form
    </button>
    <button class="btn" onclick={onExport}>
      <svg width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M12 4v11m0 0-4-4m4 4 4-4M5 19h14" /></svg>
      Xuất file .fg
    </button>
  </div>
</div>

<div class="toolbar">
  <div class="search">
    <svg width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round"><circle cx="11" cy="11" r="7" /><path d="m20 20-3.5-3.5" /></svg>
    <!-- svelte-ignore a11y_autofocus -->
    <input type="text" placeholder="Tìm sinh viên trong tất cả các lớp — theo mã SV hoặc họ tên (gõ không dấu cũng được)…" bind:value={query} autofocus />
    {#if query}
      <button class="search-clear" aria-label="Xoá tìm kiếm" onclick={() => (query = '')}>
        <svg width="14" height="14" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round"><path d="M6 6l12 12M18 6 6 18" /></svg>
      </button>
    {/if}
  </div>
</div>

{#if query.trim()}
  <div class="summary"><span class="pill">{hits.length} sinh viên</span></div>
  {#if hits.length}
    <table class="list">
      <thead><tr><th>Sinh viên</th><th>Lớp</th><th>Đầu điểm đã có</th><th></th></tr></thead>
      <tbody>
        {#each hits.slice(0, LIMIT) as h}
          <tr class="clickable" onclick={() => onOpenClass(h.ci, h.s.roll)}>
            <td><div class="strong">{h.s.name} {#if h.banned}<span class="tag tag-ban">Cấm thi</span>{/if}</div><div class="sub">{h.s.roll}</div></td>
            <td>{h.c.subject} <span style="color:var(--dim)">·</span> {h.c.class}</td>
            <td>
              {h.filled} / {h.c.components.length}
              {#if h.missing}<span class="badge warn">thiếu {h.missing}</span>{/if}
            </td>
            <td class="go">Mở lớp ↗</td>
          </tr>
        {/each}
      </tbody>
    </table>
    {#if hits.length > LIMIT}<p class="hint">Hiện {LIMIT} kết quả đầu — gõ cụ thể hơn để thu hẹp.</p>{/if}
  {:else}
    <div class="empty">Không tìm thấy sinh viên nào khớp “{query}”.</div>
  {/if}
{:else}
  <div class="section-label">Lớp học</div>
  <div class="class-cards">
    {#each doc.classes as c, i}
      {@const st = stats[i]}
      <button class="class-card" onclick={() => onOpenClass(i, '')}>
        <span class="cc-icon">
          <svg width="18" height="18" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round"><path d="M4 5.5A1.5 1.5 0 0 1 5.5 4H11v16H5.5A1.5 1.5 0 0 1 4 18.5zM11 4h7.5A1.5 1.5 0 0 1 20 5.5v13a1.5 1.5 0 0 1-1.5 1.5H11" /></svg>
        </span>
        <span class="cc-body">
          <span class="cc-title">{c.subject}</span>
          <span class="cc-sub">{c.class}</span>
          <span class="cc-meta">{c.students.length} sinh viên · {c.components.length} đầu điểm</span>
          <span class="cc-bar"><span style="width:{st.pct}%"></span></span>
          <span class="cc-meta">
            {st.pct}% đã có điểm
            {#if st.missingStudents}<span class="badge warn">{st.missingStudents} SV thiếu điểm</span>{:else if st.total}<span class="badge ok">Đủ điểm</span>{/if}
          </span>
          <span class="cc-meta">
            {#if !st.scheme}<span class="badge noweight" title="Cột điểm của môn này chưa khớp luật trọng số nào">Thiếu trọng số điểm</span>
            {:else if st.banned}<span class="badge ban">{st.banned} SV cấm thi</span>
            {:else}<span class="badge ok">Không SV nào cấm thi</span>{/if}
          </span>
        </span>
        <svg class="cc-arrow" width="18" height="18" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M7 17 17 7M8 7h9v9" /></svg>
      </button>
    {/each}
  </div>
{/if}
