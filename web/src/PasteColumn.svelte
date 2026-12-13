<script>
  import { splitComponent, isValidGrade, formatGrade, getGrade, quizColumns, XLSX_ACCEPT } from './lib.js';
  import { readEdunext } from './edunext.js';

  // Fills one grade column from text copied out of Excel.
  // onApply receives (component, [{ student, value }]).
  let { cls, component, onApply, onClose } = $props();

  const col = $derived(splitComponent(component));
  let text = $state('');

  // Quiz columns can also be filled from one Edunext export (.xlsx): its
  // RollNumber / FinalScore rows are used instead of the pasted text.
  const isQuiz = $derived(quizColumns([component]).length > 0);
  let picker = $state();
  let dragging = $state(false);
  let fromFile = $state(null); // { name, rows: [{ roll, value, note }], warn }
  let fileError = $state('');
  let zeroFill = $state(true); // no score in the file → 0 (otherwise left blank)
  async function loadEdunext(files) {
    const file = files?.[0];
    if (!file) return;
    fileError = '';
    if (files.length > 1) fileError = 'Chỉ nhận một file — đã lấy file đầu tiên.';
    try {
      const r = await readEdunext(file);
      const want = quizColumns([component])[0]?.n;
      const warn = [
        r.meta && r.meta.class.toUpperCase() !== cls.class.trim().toUpperCase() ? `file của lớp ${r.meta.class}` : '',
        r.meta && want && r.meta.quiz !== want ? `file là Quiz ${r.meta.quiz}` : '',
      ].filter(Boolean).join(', ');
      fromFile = { name: file.name, rows: r.rows, warn };
    } catch (e) {
      fileError = e.message || 'Không đọc được file';
      fromFile = null;
    }
  }

  const result = $derived.by(() => {
    // From the Edunext file: [roll, grade] (grade '' = left blank), plus why there was no score.
    const fileLines = fromFile?.rows.map((r) => ({ tokens: [r.roll, r.note ? (zeroFill ? '0.0' : '') : r.value], note: r.note }));
    const lines = fileLines
      ? fileLines.map((l) => l.tokens)
      : text.split(/\r?\n/).map((l) => l.trim()).filter(Boolean).map((l) => l.split(/[\s;]+/));
    const byRoll = !!fileLines || lines.some((t) => t.length > 1);
    const rollMap = new Map(cls.students.map((s) => [s.roll.trim().toUpperCase(), s]));
    const rows = [];
    const seen = new Set();

    lines.forEach((tokens, i) => {
      const row = { key: i, roll: '', student: null, value: '', error: '', note: fileLines?.[i].note ?? '' };
      if (fileLines) {
        row.roll = tokens[0];
        row.student = rollMap.get(tokens[0].toUpperCase()) ?? null;
        row.value = tokens[1] ? formatGrade(tokens[1]) : '';
        if (!row.student) row.error = 'Không có trong lớp';
      } else if (byRoll) {
        row.roll = tokens[0];
        row.student = rollMap.get(tokens[0].toUpperCase()) ?? null;
        if (tokens.length < 2) row.error = 'Thiếu điểm';
        else row.value = formatGrade(tokens[tokens.length - 1]);
        if (!row.error && !row.student) row.error = 'Không có trong lớp';
      } else {
        row.student = cls.students[i] ?? null;
        row.roll = row.student?.roll ?? '';
        row.value = formatGrade(tokens[0]);
        if (!row.student) row.error = 'Thừa dòng';
      }
      if (!row.error && !isValidGrade(row.value) && !(row.note && row.value === '')) row.error = 'Điểm không hợp lệ';
      if (!row.error && seen.has(row.student)) row.error = 'Trùng mã SV';
      if (!row.error) seen.add(row.student);
      rows.push(row);
    });

    // Without rolls the only safe mapping is one grade per student, in class order.
    const countMismatch = !byRoll && lines.length > 0 && lines.length !== cls.students.length;
    const ok = countMismatch ? [] : rows.filter((r) => !r.error);
    return {
      byRoll,
      rows,
      ok,
      countMismatch,
      errors: rows.filter((r) => r.error).length,
      untouched: cls.students.filter((s) => !seen.has(s)),
      changed: ok.filter((r) => getGrade(r.student, component) !== r.value).length,
    };
  });

  function apply() {
    onApply(component, result.ok.map((r) => ({ student: r.student, value: r.value })));
    onClose();
  }
</script>

<svelte:window onkeydown={(e) => e.key === 'Escape' && onClose()} />

<!-- svelte-ignore a11y_click_events_have_key_events, a11y_no_static_element_interactions -->
<div class="overlay" onclick={(e) => e.target === e.currentTarget && onClose()}>
  <div class="modal" role="dialog" aria-modal="true" aria-label={`Nhập điểm cột ${col.label}`}>
    <div class="modal-head">
      <div>
        <h2>Nhập điểm cột “{col.label}”</h2>
        <p>{cls.subject} / {cls.class}{col.group ? ` · ${col.group}` : ''}. Copy hai cột <b>Mã SV</b> và <b>Điểm</b> từ Excel rồi dán vào đây. Điểm được khớp theo mã sinh viên.</p>
      </div>
      <button class="btn ghost icon" aria-label="Đóng" onclick={onClose}>
        <svg width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round"><path d="M6 6l12 12M18 6 6 18" /></svg>
      </button>
    </div>

    <div class="modal-body">
      <div class="paste-in" class:with-file={isQuiz}>
        <label class="grow">Dữ liệu dán từ Excel
          <!-- svelte-ignore a11y_autofocus -->
          <textarea bind:value={text} autofocus={!isQuiz} spellcheck="false" disabled={!!fromFile}
            placeholder={fromFile ? 'Đang dùng dữ liệu từ file Edunext — bỏ file để dán.' : 'PS00001\t7\nPS00002\t7.5\n…'}></textarea>
        </label>
        {#if isQuiz}
          <div class="edunext-pick">
            <span class="ep-label">Hoặc upload file từ Edunext</span>
            {#if fromFile}
              <div class="ep-file">
                <svg width="22" height="22" viewBox="0 0 24 24" aria-hidden="true"><rect x="3" y="3" width="18" height="18" rx="3" fill="#1f6e43" /><path d="M8 8l8 8M16 8l-8 8" stroke="#e8fff1" stroke-width="2" stroke-linecap="round" /></svg>
                <b title={fromFile.name}>{fromFile.name}</b>
                <button class="btn ghost icon" aria-label="Bỏ file" title="Bỏ file" onclick={() => { fromFile = null; fileError = ''; }}>
                  <svg width="15" height="15" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round"><path d="M6 6l12 12M18 6 6 18" /></svg>
                </button>
              </div>
              {#if fromFile.warn}<div class="notice">Lưu ý: {fromFile.warn} — kiểm tra lại trước khi áp dụng.</div>{/if}
            {:else}
              <button class="ep-drop" class:dragging onclick={() => picker.click()}
                ondragover={(e) => { e.preventDefault(); dragging = true; }}
                ondragleave={() => (dragging = false)}
                ondrop={(e) => { e.preventDefault(); dragging = false; loadEdunext(e.dataTransfer.files); }}>
                <svg width="22" height="22" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round"><path d="M12 16V4m0 0-4 4m4-4 4 4" /><path d="M4 16v3a1 1 0 0 0 1 1h14a1 1 0 0 0 1-1v-3" /></svg>
                <span><b>Chọn file .xlsx</b> hoặc kéo thả vào đây</span>
                <span class="hint">Một file · lấy RollNumber và FinalScore (thang 100 → chia 10)</span>
              </button>
            {/if}
            <input bind:this={picker} type="file" accept={XLSX_ACCEPT} hidden onchange={(e) => { loadEdunext(e.currentTarget.files); e.currentTarget.value = ''; }} />
            <label class="check-toggle" title="Sinh viên Missing / Not submitted trong file">
              <input type="checkbox" bind:checked={zeroFill} />
              Tự động ghi 0 nếu chưa có điểm
            </label>
            {#if fileError}<div class="notice">{fileError}</div>{/if}
          </div>
        {/if}
      </div>

      <div class="paste-out">
        {#if result.rows.length === 0}
          <div class="empty">Xem trước sẽ hiện ở đây sau khi dán.</div>
        {:else}
          <div class="summary">
            <span class="pill">{result.ok.length} / {cls.students.length} sinh viên khớp</span>
            <span class="pill">{result.changed} điểm thay đổi</span>
            {#if result.errors}<span class="badge warn">{result.errors} dòng lỗi</span>{/if}
            {#if !result.byRoll}<span class="badge">Không có mã SV — gán theo thứ tự lớp</span>{/if}
          </div>
          {#if result.countMismatch}
            <div class="notice">
              Dữ liệu chỉ có một cột điểm ({result.rows.length} dòng) nhưng lớp có {cls.students.length} sinh viên, nên không thể gán theo thứ tự. Hãy dán kèm cột mã SV.
            </div>
          {/if}
          <div class="preview">
            <table class="plain">
              <thead><tr><th>Mã SV</th><th>Họ tên</th><th>Hiện tại</th><th>Mới</th><th></th></tr></thead>
              <tbody>
                {#each result.rows as r (r.key)}
                  {@const cur = r.student ? getGrade(r.student, component) : ''}
                  <tr class:bad={r.error}>
                    <td><b>{r.roll}</b></td>
                    <td>{r.student?.name ?? ''}</td>
                    <td class="num">{cur || '–'}</td>
                    <td class="num" class:diff={!r.error && cur !== r.value}>{r.value || (r.note ? '–' : '')}</td>
                    <td class="err">{r.error || (r.note ? `${r.note} → ${r.value ? '0' : 'để trống'}` : '')}</td>
                  </tr>
                {/each}
              </tbody>
            </table>
          </div>
          {#if result.byRoll && result.untouched.length}
            <p class="hint">
              {result.untouched.length} sinh viên trong lớp không có trong dữ liệu dán (giữ nguyên điểm):
              {result.untouched.map((s) => s.roll).join(', ')}
            </p>
          {/if}
        {/if}
      </div>
    </div>

    <div class="modal-foot">
      <span class="hint">Sau khi áp dụng, điểm được tự lưu vào file.</span>
      <button class="btn" onclick={onClose}>Huỷ</button>
      <button class="btn primary" disabled={result.ok.length === 0} onclick={apply}>
        Áp dụng {result.ok.length || ''} điểm
      </button>
    </div>
  </div>
</div>
