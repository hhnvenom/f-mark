<script>
  import { onMount } from 'svelte';
  import PasteColumn from './PasteColumn.svelte';
  import ImportQuiz from './ImportQuiz.svelte';
  import { splitComponent, isValidGrade, formatGrade, getGrade, setGrade, downloadCsv, gradeScheme, studentScore, fmtScore, quizColumns } from './lib.js';

  // cls: the class being edited; orig: Map<_id, {roll, name, grades}> of saved values.
  let { cls = $bindable(), orig, newId, onPasteMulti, initialQuery = '' } = $props();

  let query = $state(initialQuery);
  let filter = $state('all');
  let showLow = $state(localStorage.getItem('fmark:low') === '1'); // highlight grades under 5
  let pasteFor = $state(null); // column whose header was clicked, or null when the paste dialog is closed
  let importQuiz = $state(false);
  const hasQuiz = $derived(quizColumns(cls.components).length > 0);

  function applyColumn(component, items) {
    for (const { student, value } of items) setGrade(student, component, value, cls.components);
  }

  const cols = $derived(cls.components.map((name) => ({ name, ...splitComponent(name) })));
  const groups = $derived.by(() => {
    const out = [];
    for (const c of cols) {
      const last = out[out.length - 1];
      if (last && last.group === c.group) last.span++;
      else out.push({ group: c.group, span: 1 });
    }
    return out;
  });
  const isGroupStart = (i) => i === 0 || cols[i].group !== cols[i - 1].group;

  // Narrow screens: show roll + name and as many grade columns as fit (1–2 on a
  // phone), with ‹ › buttons (or a swipe) to move to the next columns.
  const NARROW = '(max-width: 860px)';
  let paged = $state(matchMedia(NARROW).matches);
  onMount(() => {
    const mq = matchMedia(NARROW);
    const on = () => (paged = mq.matches);
    mq.addEventListener('change', on);
    return () => mq.removeEventListener('change', on);
  });
  let areaW = $state(0);
  // grade columns, then QT and total when the subject has weights
  const nCols = $derived(cols.length + (scheme ? 2 : 0));
  const pageSize = $derived(Math.max(1, Math.min(nCols, Math.floor((areaW - 184) / 68))));
  let start = $state(0);
  const first = $derived(Math.max(0, Math.min(start, nCols - pageSize)));
  const shown = (i) => !paged || (i >= first && i < first + pageSize);
  const colTitle = (i) => (i < cols.length ? cols[i].label : i === cols.length ? 'Điểm QT' : 'Tổng kết');
  function shift(dir) {
    start = Math.max(0, Math.min(nCols - pageSize, first + dir * pageSize));
  }
  let touchX = null;

  const savedGrade = (st, comp) => orig.get(st._id)?.grades[comp] ?? '';
  const gradeChanged = (st, comp) => getGrade(st, comp) !== savedGrade(st, comp);
  const fieldChanged = (st, key) => !orig.has(st._id) || orig.get(st._id)[key] !== st[key];
  const rowChanged = (st) =>
    !orig.has(st._id) || fieldChanged(st, 'roll') || fieldChanged(st, 'name') || cls.components.some((c) => gradeChanged(st, c));

  // A blank cell only counts as missing once someone in the class has a grade
  // in that column; a column nobody has yet is simply not graded yet.
  const started = $derived(new Set(cls.components.filter((c) => cls.students.some((s) => getGrade(s, c) !== ''))));
  const isMissing = (st, c) => started.has(c) && getGrade(st, c) === '';
  const isLow = (v) => v !== '' && isValidGrade(v) && Number(v) < 5;
  const hasMissing = (st) => cls.components.some((c) => isMissing(st, c));
  const hasLow = (st) => cls.components.some((c) => isLow(getGrade(st, c)));
  const missingCount = $derived(cls.students.filter(hasMissing).length);
  const lowCount = $derived(cls.students.filter(hasLow).length);

  // Weights from the faculty rules (null: this subject's columns match no rule yet).
  const scheme = $derived(gradeScheme(cls.components));
  const score = (st) => studentScore(st, cls.components, scheme);
  const bannedCount = $derived(scheme ? cls.students.filter((s) => score(s).banned).length : 0);

  const filters = {
    all: () => true,
    banned: (st) => !!scheme && score(st).banned,
    missing: hasMissing,
    low: hasLow,
    zero: (st) => st.grades.some((g) => Number(g.grade) === 0),
    changed: rowChanged,
  };

  const rows = $derived.by(() => {
    const q = query.trim().toLowerCase();
    return cls.students.filter(
      (st) => filters[filter](st) && (!q || st.roll.toLowerCase().includes(q) || st.name.toLowerCase().includes(q)),
    );
  });

  function onGradeChange(st, comp, e) {
    const v = formatGrade(e.currentTarget.value);
    setGrade(st, comp, v, cls.components);
    e.currentTarget.value = v;
  }

  // Enter / arrows move between rows within the same column, like a spreadsheet.
  function onKey(e) {
    const step = e.key === 'ArrowDown' || e.key === 'Enter' ? 1 : e.key === 'ArrowUp' ? -1 : 0;
    if (!step) return;
    const { r, c } = e.currentTarget.dataset;
    const next = document.querySelector(`[data-r="${Number(r) + step}"][data-c="${c}"]`);
    if (next) {
      e.preventDefault();
      next.focus();
      next.select();
    }
  }

  function addStudent() {
    query = '';
    filter = 'all';
    cls.students.push({ _id: newId(), roll: '', name: '', grades: [] });
    requestAnimationFrame(() => {
      const el = document.querySelector(`[data-r="${cls.students.length - 1}"][data-c="roll"]`);
      el?.scrollIntoView({ block: 'center' });
      el?.focus();
    });
  }

  function removeStudent(st) {
    const i = cls.students.indexOf(st);
    if (i >= 0) cls.students.splice(i, 1);
  }
</script>

<div class="toolbar">
  <div class="search">
    <svg width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"><circle cx="11" cy="11" r="7" /><path d="m20 20-3.5-3.5" /></svg>
    <input type="text" placeholder="Tìm theo mã sinh viên hoặc họ tên…" bind:value={query} />
  </div>
  <select bind:value={filter} aria-label="Lọc sinh viên">
    <option value="all">Tất cả sinh viên</option>
    {#if scheme}<option value="banned">Cấm thi</option>{/if}
    <option value="missing">Còn thiếu điểm</option>
    <option value="low">Có điểm dưới 5</option>
    <option value="zero">Có điểm 0</option>
    <option value="changed">Đã chỉnh sửa</option>
  </select>
  <label class="check-toggle" title="Tô đỏ các điểm thành phần dưới 5">
    <input type="checkbox" bind:checked={showLow} onchange={() => localStorage.setItem('fmark:low', showLow ? '1' : '0')} />
    Tô điểm dưới 5
  </label>
  <button class="btn" onclick={addStudent} title="Thêm sinh viên">
    <svg width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round"><path d="M12 5v14M5 12h14" /></svg>
    <span class="tb-label">Thêm sinh viên</span>
  </button>
  <button class="btn" onclick={onPasteMulti} title="Dán bảng nhiều cột điểm (L5, Q3, A2…) từ Excel">
    <svg width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><rect x="3" y="4" width="18" height="16" rx="2" /><path d="M3 10h18M9 4v16M15 4v16" /></svg>
    <span class="tb-label">Dán nhiều cột từ Excel</span>
  </button>
  {#if hasQuiz}
    <button class="btn" onclick={() => (importQuiz = true)} title="Nhập điểm các cột Quiz từ file kết quả Edunext (.xlsx)">
      <svg width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M12 15V3m0 0-4 4m4-4 4 4" /><path d="M5 14v5a2 2 0 0 0 2 2h10a2 2 0 0 0 2-2v-5" /></svg>
      <span class="tb-label">Import điểm Quiz</span>
    </button>
  {/if}

  <button class="btn icon" style="margin-left:auto" title="Xuất lớp này ra CSV" aria-label="Xuất CSV" onclick={() => downloadCsv(cls)}>
    <svg width="18" height="18" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M12 4v11m0 0-4-4m4 4 4-4M5 19h14" /></svg>
  </button>
</div>

<div class="summary">
  <span class="pill">{rows.length === cls.students.length ? `${rows.length} sinh viên` : `${rows.length} / ${cls.students.length} sinh viên`}</span>
  <span class="pill">{cls.components.length} đầu điểm</span>
  {#if scheme}
    <span class="pill pill-weights" data-short="Có trọng số" title={`Trọng số: ${scheme.text}\nĐiểm quá trình (QT) = tổng điểm × trọng số các cột quá trình ÷ ${scheme.process}%, ô trống tính 0.\nCấm thi: QT dưới 5${scheme.gates.map((g) => ' · ' + g.text).join('')}.`}>Trọng số: {scheme.text}</span>
    {#if bannedCount}
      <button class="pill pill-btn banned" class:on={filter === 'banned'} title="Chỉ hiện sinh viên bị cấm thi"
        onclick={() => (filter = filter === 'banned' ? 'all' : 'banned')}>{bannedCount} SV cấm thi</button>
    {/if}
  {:else}
    <span class="pill pill-noweight" title="Các cột điểm của môn này chưa khớp luật trọng số nào (8 lab + 4 quiz + GĐ1, GĐ2 + Bảo vệ; Bài học online + 4 quiz + 4 lab + GĐ1, GĐ2 + Bảo vệ; hoặc GĐ1–3 + Document + Bảo vệ). Chưa tính được điểm quá trình và cấm thi.">Thiếu trọng số điểm</span>
  {/if}
  {#if missingCount}
    <button class="pill pill-btn missing" class:on={filter === 'missing'} title="Chỉ hiện sinh viên thiếu điểm"
      onclick={() => (filter = filter === 'missing' ? 'all' : 'missing')}>{missingCount} SV thiếu điểm</button>
  {/if}
  {#if showLow && lowCount}
    <button class="pill pill-btn low" class:on={filter === 'low'} title="Chỉ hiện sinh viên có điểm dưới 5"
      onclick={() => (filter = filter === 'low' ? 'all' : 'low')}>{lowCount} SV có điểm dưới 5</button>
  {/if}
</div>

<div class="grid-area" bind:clientWidth={areaW}></div>
{#if paged && rows.length && nCols > pageSize}
  <div class="col-pager">
    <button class="btn icon" aria-label="Cột trước" disabled={first === 0} onclick={() => shift(-1)}><svg width="18" height="18" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2.2" stroke-linecap="round" stroke-linejoin="round"><path d="m15 6-6 6 6 6" /></svg></button>
    <div class="cp-info">
      <b>{Array.from({ length: pageSize }, (_, k) => colTitle(first + k)).join(' · ')}</b>
      <span>Cột {first + 1}{pageSize > 1 ? `–${first + pageSize}` : ''} / {nCols}</span>
    </div>
    <button class="btn icon" aria-label="Cột sau" disabled={first + pageSize >= nCols} onclick={() => shift(1)}><svg width="18" height="18" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2.2" stroke-linecap="round" stroke-linejoin="round"><path d="m9 6 6 6-6 6" /></svg></button>
  </div>
{/if}
{#if rows.length === 0}
  <div class="empty">Không có sinh viên nào khớp bộ lọc.</div>
{:else}
  <div class="table-wrap" role="region" aria-label="Bảng điểm"
    ontouchstart={(e) => paged && (touchX = e.touches[0].clientX)}
    ontouchend={(e) => {
      if (touchX == null) return;
      const dx = e.changedTouches[0].clientX - touchX;
      touchX = null;
      if (Math.abs(dx) > 60) shift(dx < 0 ? 1 : -1);
    }}>
    <table class="grades" class:has-status={!!scheme} class:paged>
      <thead>
        {#if !paged}
        <tr class="groups">
          <th class="sticky c-idx"></th>
          {#if scheme}<th class="sticky c-status"></th>{/if}
          <th class="sticky c-roll"></th>
          <th class="sticky c-name"></th>
          {#each groups as g}
            <th class="g" colspan={g.span}>{g.group}</th>
          {/each}
          {#if scheme}<th class="g score-g" colspan="2">Kết quả</th>{/if}
          <th></th>
        </tr>
        {/if}
        <tr>
          {#if !paged}<th class="sticky c-idx">#</th>{/if}
          {#if scheme && !paged}<th class="sticky c-status">Dự thi</th>{/if}
          <th class="sticky c-roll">Mã SV</th>
          <th class="sticky c-name">Họ tên</th>
          {#each cols as c, i}
            {#if shown(i)}
            <th class="comp" class:first={isGroupStart(i)}>
              <button class="col-btn" title={`Dán điểm cho cột “${c.label}”`} onclick={() => (pasteFor = c.name)}>
                <span>{c.label}</span>
                <svg width="13" height="13" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><rect x="6" y="4" width="12" height="17" rx="2" /><path d="M9 4h6v3H9zM9 12h6M9 16h4" /></svg>
              </button>
            </th>
            {/if}
          {/each}
          {#if scheme}
            {#if shown(cols.length)}<th class="c-score first" title={`Điểm quá trình: các cột quá trình theo trọng số, quy về thang 10 (÷ ${scheme.process}%)`}>Điểm QT</th>{/if}
            {#if shown(cols.length + 1)}<th class="c-score" title="Điểm tổng kết: mọi cột theo trọng số; hiện khi đã có điểm Bảo vệ">Tổng kết</th>{/if}
          {/if}
          {#if !paged}<th class="c-act"></th>{/if}
        </tr>
      </thead>
      <tbody>
        {#each rows as st, r (st._id)}
          {@const sc = scheme ? score(st) : null}
          <tr class:row-banned={sc?.banned}>
            {#if !paged}<td class="sticky c-idx">{cls.students.indexOf(st) + 1}</td>{/if}
            {#if sc && !paged}
              <td class="sticky c-status">
                {#if sc.banned}
                  <span class="tag tag-ban" title={`${sc.reasons.join('\n')}\n(ô trống tính 0)`}>Cấm thi</span>
                {:else}
                  <span class="tag tag-ok" title={`Điểm quá trình ${fmtScore(sc.qt)} ≥ 5`}>Đủ ĐK</span>
                {/if}
              </td>
            {/if}
            <td class="sticky c-roll">
              <input class="cell roll" class:changed={fieldChanged(st, 'roll')} class:invalid={!st.roll.trim()}
                data-r={r} data-c="roll" placeholder="Mã SV" bind:value={st.roll} onkeydown={onKey} />
              {#if sc && paged && sc.banned}<span class="tag tag-ban tag-mini" title={sc.reasons.join('\n')}>Cấm thi</span>{/if}
            </td>
            <td class="sticky c-name" class:flag-missing={hasMissing(st)} class:flag-low={showLow && hasLow(st)}>
              <input class="cell" class:changed={fieldChanged(st, 'name')}
                data-r={r} data-c="name" placeholder="Họ tên" bind:value={st.name} onkeydown={onKey} />
            </td>
            {#each cols as c, i}
              {@const v = getGrade(st, c.name)}
              {#if shown(i)}
              <td class:first={isGroupStart(i)}>
                <input class="cell" inputmode="decimal" placeholder="–"
                  class:changed={gradeChanged(st, c.name)}
                  class:invalid={v !== '' && !isValidGrade(v)}
                  class:zero={Number(v) === 0 && v !== ''}
                  class:missing={isMissing(st, c.name)}
                  class:low={showLow && isLow(v)}
                  data-r={r} data-c={i} value={v}
                  title={`${st.name} — ${c.label}${isMissing(st, c.name) ? ' (thiếu điểm)' : ''}`}
                  onfocus={(e) => e.currentTarget.select()}
                  onchange={(e) => onGradeChange(st, c.name, e)} onkeydown={onKey} />
              </td>
              {/if}
            {/each}
            {#if sc}
              {#if shown(cols.length)}<td class="c-score first" class:bad={sc.banned}>{fmtScore(sc.qt)}</td>{/if}
              {#if shown(cols.length + 1)}<td class="c-score total">{sc.banned ? '–' : fmtScore(sc.total)}</td>{/if}
            {/if}
            {#if !paged}<td class="c-act">
              <button class="btn ghost icon row-del" title="Xoá sinh viên" aria-label="Xoá sinh viên" onclick={() => removeStudent(st)}>
                <svg width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round"><path d="M6 6l12 12M18 6 6 18" /></svg>
              </button>
            </td>{/if}
          </tr>
        {/each}
      </tbody>
    </table>
  </div>
{/if}

{#if importQuiz}
  <ImportQuiz {cls} onClose={() => (importQuiz = false)}
    onApply={(list) => { for (const { component, items } of list) applyColumn(component, items); }} />
{/if}

{#if pasteFor}
  <PasteColumn {cls} component={pasteFor} onApply={applyColumn} onClose={() => (pasteFor = null)} />
{/if}
