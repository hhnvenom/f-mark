<script>
  import { splitComponent, isValidGrade, formatGrade, getGrade, parseMultiColumns, matchComponent } from './lib.js';

  // classes: all classes of the open file; current: index of the class on screen.
  // onApply(classIndex, [{ component, items: [{ student, value }] }]) writes and saves.
  let { classes, current, onApply, onClose } = $props();

  let text = $state('');
  let classPick = $state(null); // null = follow the best-matching class
  let overrides = $state({}); // column index → component ('' = skip)
  let busy = $state(false);

  const parsed = $derived(parseMultiColumns(text));
  const rolls = $derived(new Set(parsed.columns.flatMap((c) => c.rows.map((r) => r.roll.toUpperCase())).filter(Boolean)));

  // The class whose roll list covers most of the pasted codes.
  const bestClass = $derived.by(() => {
    if (!rolls.size) return current;
    let best = current;
    let bestHits = -1;
    classes.forEach((c, i) => {
      const hits = c.students.filter((s) => rolls.has(s.roll.trim().toUpperCase())).length;
      if (hits > bestHits || (hits === bestHits && i === current)) {
        best = i;
        bestHits = hits;
      }
    });
    return best;
  });
  const ci = $derived(classPick ?? bestClass);
  const cls = $derived(classes[ci]);

  function pickClass(e) {
    classPick = Number(e.currentTarget.value);
    overrides = {};
  }

  const cols = $derived.by(() => {
    if (!cls) return [];
    const byRoll = new Map(cls.students.map((s) => [s.roll.trim().toUpperCase(), s]));
    return parsed.columns.map((col, k) => {
      const component = k in overrides ? overrides[k] : matchComponent(col.header, cls.components);
      const seen = new Set();
      const ok = [];
      const problems = [];
      for (const r of col.rows) {
        const student = byRoll.get(r.roll.toUpperCase());
        const value = formatGrade(r.raw);
        let why = '';
        if (!r.roll) why = 'thiếu mã SV';
        else if (!student) why = 'không có trong lớp';
        else if (r.raw === '') why = 'thiếu điểm';
        else if (!isValidGrade(value)) why = `điểm “${r.raw}” không hợp lệ`;
        else if (seen.has(student)) why = 'trùng mã SV trong cột';
        if (why) problems.push({ ...r, why });
        else {
          seen.add(student);
          ok.push({ student, value });
        }
      }
      const changed = component ? ok.filter((o) => getGrade(o.student, component) !== o.value).length : 0;
      return { ...col, component, ok, problems, changed };
    });
  });

  const dupTargets = $derived.by(() => {
    const count = {};
    for (const c of cols) if (c.component) count[c.component] = (count[c.component] ?? 0) + 1;
    return new Set(Object.keys(count).filter((k) => count[k] > 1));
  });
  const active = $derived(cols.filter((c) => c.component && c.ok.length));
  const totalCells = $derived(active.reduce((n, c) => n + c.ok.length, 0));
  const totalChanged = $derived(active.reduce((n, c) => n + c.changed, 0));
  const allProblems = $derived(cols.filter((c) => c.component).flatMap((c) => c.problems.map((p) => ({ ...p, header: c.header }))));
  const canApply = $derived(totalCells > 0 && dupTargets.size === 0 && !busy);

  async function apply() {
    if (!canApply) return;
    busy = true;
    try {
      await onApply(ci, active.map((c) => ({ component: c.component, items: c.ok })));
      onClose();
    } finally {
      busy = false;
    }
  }
</script>

<svelte:window onkeydown={(e) => e.key === 'Escape' && !busy && onClose()} />

<!-- svelte-ignore a11y_click_events_have_key_events, a11y_no_static_element_interactions -->
<div class="overlay" onclick={(e) => e.target === e.currentTarget && !busy && onClose()}>
  <div class="modal multi-modal" role="dialog" aria-modal="true" aria-label="Dán nhiều cột điểm">
    <div class="modal-head">
      <div>
        <h2>Dán nhiều cột điểm từ Excel</h2>
        <p>Copy cả bảng, gồm <b>dòng tiêu đề</b> (L5, L6, Q3, A2… hoặc tên đầy đủ như “Lab 5”) và dưới mỗi tiêu đề là hai cột <b>Mã SV · Điểm</b>. Thứ tự sinh viên giữa các cột có thể khác nhau.</p>
      </div>
      <button class="btn ghost icon" aria-label="Đóng" disabled={busy} onclick={onClose}>
        <svg width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round"><path d="M6 6l12 12M18 6 6 18" /></svg>
      </button>
    </div>

    <div class="modal-body">
      <div class="paste-in">
        <label>Lớp
          <select value={ci} onchange={pickClass}>
            {#each classes as c, i}
              <option value={i}>{c.subject} · {c.class}{i === bestClass && rolls.size ? ' (khớp nhất)' : ''}</option>
            {/each}
          </select>
        </label>
        <label class="grow">Dữ liệu dán từ Excel
          <!-- svelte-ignore a11y_autofocus -->
          <textarea bind:value={text} autofocus spellcheck="false" placeholder={'L5\t\tQ3\t\nPS00001\t7\tPS00002\t10\nPS00002\t7\tPS00003\t10\n…'}></textarea>
        </label>
      </div>

      <div class="paste-out">
        {#if parsed.error}
          <div class="notice">{parsed.error}</div>
        {:else if !cols.length}
          <div class="empty">Xem trước sẽ hiện ở đây sau khi dán.</div>
        {:else}
          <div class="summary">
            <span class="pill">{active.length} / {cols.length} cột được ghi</span>
            <span class="pill">{totalCells} điểm · {totalChanged} thay đổi</span>
            {#if allProblems.length}<span class="badge warn">{allProblems.length} ô bị bỏ qua</span>{/if}
          </div>
          {#if classPick === null && bestClass !== current && rolls.size}
            <div class="notice info">Mã SV khớp lớp <b>{cls.subject} · {cls.class}</b>, nên điểm sẽ ghi vào lớp đó (không phải lớp đang mở).</div>
          {/if}
          <div class="preview">
            <table class="plain">
              <thead><tr><th>Cột</th><th>Ghi vào đầu điểm</th><th>Khớp</th><th>Thay đổi</th><th></th></tr></thead>
              <tbody>
                {#each cols as c, k}
                  <tr class:bad={!c.component}>
                    <td><b>{c.header}</b></td>
                    <td>
                      <select class="map-select" class:invalid-input={dupTargets.has(c.component)}
                        value={c.component} onchange={(e) => (overrides = { ...overrides, [k]: e.currentTarget.value })}>
                        <option value="">— Bỏ qua cột này —</option>
                        {#each cls.components as comp}
                          <option value={comp}>{splitComponent(comp).label}</option>
                        {/each}
                      </select>
                    </td>
                    <td class="num">{c.ok.length} / {cls.students.length}</td>
                    <td class="num" class:diff={c.changed}>{c.component ? c.changed : '–'}</td>
                    <td class="err">
                      {#if dupTargets.has(c.component)}Trùng đầu điểm với cột khác
                      {:else if !c.component}Không nhận ra — chọn đầu điểm
                      {:else if c.problems.length}{c.problems.length} ô bỏ qua{/if}
                    </td>
                  </tr>
                {/each}
              </tbody>
            </table>
          </div>
          {#if allProblems.length}
            <details class="problems">
              <summary>Xem {allProblems.length} ô bị bỏ qua</summary>
              <ul>
                {#each allProblems.slice(0, 50) as p}
                  <li><b>{p.header}</b> · dòng {p.line}: {p.roll || '(trống)'} {p.raw} — {p.why}</li>
                {/each}
                {#if allProblems.length > 50}<li>… và {allProblems.length - 50} ô khác</li>{/if}
              </ul>
            </details>
          {/if}
        {/if}
      </div>
    </div>

    <div class="modal-foot">
      <span class="hint">Điểm được ghi và <b>lưu luôn</b> thành một phiên bản mới; có thể khôi phục trong Lịch sử phiên bản.</span>
      <button class="btn" disabled={busy} onclick={onClose}>Huỷ</button>
      <button class="btn primary" disabled={!canApply} onclick={apply}>
        {busy ? 'Đang lưu…' : `Ghi ${totalCells || ''} điểm & lưu`}
      </button>
    </div>
  </div>
</div>
