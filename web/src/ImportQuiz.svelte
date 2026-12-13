<script>
  import { getGrade, quizColumns } from './lib.js';
  import { readEdunext } from './edunext.js';

  // Import several Edunext quiz exports at once: each file goes to the quiz
  // column the teacher picks (pre-selected from "Q4" in the file name).
  // onApply receives [{ component, items: [{ student, value }] }].
  let { cls, onApply, onClose } = $props();

  const quizzes = $derived(quizColumns(cls.components));
  const rollMap = $derived(new Map(cls.students.map((s) => [s.roll.trim().toUpperCase(), s])));

  let entries = $state([]); // { id, name, meta, rows, error, target, open }
  let zeroFill = $state(true); // no score in the file → 0 (otherwise the grade is left blank)
  let picker = $state();
  let dragging = $state(false);
  let seq = 0;

  async function addFiles(list) {
    for (const file of [...list]) {
      if (!/\.xlsx$/i.test(file.name)) {
        entries.push({ id: ++seq, name: file.name, error: 'Chỉ nhận file .xlsx xuất từ Edunext', rows: [], target: '' });
        continue;
      }
      try {
        const r = await readEdunext(file);
        const used = new Set(entries.map((e) => e.target));
        const byName = quizzes.find((q) => q.n === r.meta?.quiz && !used.has(q.name));
        const free = quizzes.find((q) => !used.has(q.name));
        entries.push({ id: ++seq, name: file.name, meta: r.meta, rows: r.rows, error: '', target: (byName ?? free)?.name ?? '', open: false });
      } catch (e) {
        entries.push({ id: ++seq, name: file.name, error: e.message || 'Không đọc được file', rows: [], target: '' });
      }
    }
  }

  // Per file: which rows land on a student of this class, and why others don't.
  function check(e) {
    const rows = e.rows.map((r) => {
      const student = rollMap.get(r.roll.toUpperCase()) ?? null;
      const status = !student ? 'Không có trong lớp' : '';
      return { ...r, value: r.note ? (zeroFill ? '0.0' : '') : r.value, student, status };
    });
    const ok = rows.filter((r) => !r.status);
    return {
      rows,
      ok,
      noScore: rows.filter((r) => r.student && r.note).length,
      stranger: rows.filter((r) => !r.student).length,
      changed: e.target ? ok.filter((r) => getGrade(r.student, e.target) !== r.value).length : 0,
      otherClass: e.meta && e.meta.class.toUpperCase() !== cls.class.trim().toUpperCase(),
      otherQuiz: e.meta && e.target && quizzes.find((q) => q.name === e.target)?.n !== e.meta.quiz,
    };
  }
  const checks = $derived(entries.map((e) => (e.error ? null : check(e))));
  const dupTargets = $derived(new Set(entries.map((e) => e.target).filter((t, i, a) => t && a.indexOf(t) !== i)));
  const ready = $derived(entries.filter((e, i) => !e.error && e.target && checks[i].ok.length));
  const blocked = $derived(dupTargets.size > 0);
  const total = $derived(entries.reduce((n, e, i) => n + (!e.error && e.target ? checks[i].ok.length : 0), 0));

  function apply() {
    onApply(
      entries
        .map((e, i) => ({ e, c: checks[i] }))
        .filter(({ e, c }) => c && e.target && c.ok.length)
        .map(({ e, c }) => ({ component: e.target, items: c.ok.map((r) => ({ student: r.student, value: r.value })) })),
    );
    onClose();
  }
</script>

<svelte:window onkeydown={(e) => e.key === 'Escape' && onClose()} />

<!-- svelte-ignore a11y_click_events_have_key_events, a11y_no_static_element_interactions -->
<div class="overlay" onclick={(e) => e.target === e.currentTarget && onClose()}>
  <div class="modal iq-modal" role="dialog" aria-modal="true" aria-label="Import điểm Quiz">
    <div class="modal-head">
      <div>
        <h2>Import điểm Quiz</h2>
        <p>{cls.subject} / {cls.class} · {quizzes.length} cột quiz. Upload các file kết quả xuất từ <b>Edunext</b> (.xlsx), mỗi file chọn cột quiz tương ứng.
          Điểm lấy từ <b>FinalScore</b> (thang 100 → chia 10, 1 chữ số thập phân), khớp theo <b>RollNumber</b>.</p>
      </div>
      <button class="btn ghost icon" aria-label="Đóng" onclick={onClose}>
        <svg width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round"><path d="M6 6l12 12M18 6 6 18" /></svg>
      </button>
    </div>

    <div class="modal-body iq-body">
      <button class="iq-drop" class:dragging onclick={() => picker.click()}
        ondragover={(e) => { e.preventDefault(); dragging = true; }}
        ondragleave={() => (dragging = false)}
        ondrop={(e) => { e.preventDefault(); dragging = false; addFiles(e.dataTransfer.files); }}>
        <svg width="22" height="22" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round"><path d="M12 16V4m0 0-4 4m4-4 4 4" /><path d="M4 16v3a1 1 0 0 0 1 1h14a1 1 0 0 0 1-1v-3" /></svg>
        <span><b>Chọn file</b> hoặc kéo thả vào đây — chọn được nhiều file một lúc</span>
        <span class="hint">Ví dụ: CLASSCODE_{cls.class}-{cls.subject}-…-Q1_….xlsx</span>
      </button>
      <label class="check-toggle iq-zero" title="Sinh viên Missing / Not submitted trong file">
        <input type="checkbox" bind:checked={zeroFill} />
        Tự động ghi 0 nếu chưa có điểm <span class="hint">— bỏ chọn thì để trống điểm của sinh viên đó</span>
      </label>
      <input bind:this={picker} type="file" accept=".xlsx" multiple hidden onchange={(e) => { addFiles(e.currentTarget.files); e.currentTarget.value = ''; }} />

      {#each entries as e, i (e.id)}
        {@const c = checks[i]}
        <div class="iq-file" class:bad={e.error}>
          <div class="iq-row">
            <svg class="iq-xl" width="22" height="22" viewBox="0 0 24 24" aria-hidden="true"><rect x="3" y="3" width="18" height="18" rx="3" fill="#1f6e43" /><path d="M8 8l8 8M16 8l-8 8" stroke="#e8fff1" stroke-width="2" stroke-linecap="round" /></svg>
            <div class="iq-name">
              <b title={e.name}>{e.name}</b>
              {#if e.error}
                <span class="err">{e.error}</span>
              {:else}
                <span class="iq-chips">
                  <span class="pill">{c.ok.length} điểm khớp</span>
                  {#if e.target}<span class="pill">{c.changed} thay đổi</span>{/if}
                  {#if c.noScore}<span class="badge warn" title="Missing / Not submitted…">{c.noScore} không có điểm → {zeroFill ? '0' : 'để trống'}</span>{/if}
                  {#if c.stranger}<span class="badge warn">{c.stranger} không thuộc lớp</span>{/if}
                  {#if c.otherClass}<span class="badge warn">File của lớp {e.meta.class}</span>{/if}
                  {#if c.otherQuiz}<span class="badge warn">Tên file là Quiz {e.meta.quiz}</span>{/if}
                  {#if dupTargets.has(e.target)}<span class="badge warn">Trùng cột với file khác</span>{/if}
                </span>
              {/if}
            </div>
            {#if !e.error}
              <select bind:value={e.target} aria-label="Cột quiz cho file này">
                <option value="">— Không nhập —</option>
                {#each quizzes as q (q.name)}<option value={q.name}>{q.label}</option>{/each}
              </select>
              <button class="btn ghost" onclick={() => (e.open = !e.open)}>{e.open ? 'Ẩn' : 'Xem'}</button>
            {/if}
            <button class="btn ghost icon" aria-label="Bỏ file" title="Bỏ file" onclick={() => entries.splice(i, 1)}>
              <svg width="15" height="15" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round"><path d="M6 6l12 12M18 6 6 18" /></svg>
            </button>
          </div>
          {#if e.open && c}
            <div class="preview iq-preview">
              <table class="plain">
                <thead><tr><th>Mã SV</th><th>Họ tên</th><th>FinalScore</th><th>Hiện tại</th><th>Mới</th><th></th></tr></thead>
                <tbody>
                  {#each c.rows as r}
                    {@const cur = r.student && e.target ? getGrade(r.student, e.target) : ''}
                    <tr class:bad={r.status}>
                      <td><b>{r.roll}</b></td>
                      <td>{r.student?.name ?? ''}</td>
                      <td class="num">{r.raw}</td>
                      <td class="num">{cur || '–'}</td>
                      <td class="num" class:diff={!r.status && cur !== r.value}>{r.value || '–'}</td>
                      <td class="err">{r.status || (r.note ? `${r.note} → ${r.value ? '0' : 'để trống'}` : '')}</td>
                    </tr>
                  {/each}
                </tbody>
              </table>
            </div>
          {/if}
        </div>
      {/each}
    </div>

    <div class="modal-foot">
      <span class="hint">{blocked ? 'Hai file đang cùng chọn một cột quiz.' : `Sinh viên không có điểm (Missing, Not submitted…) ${zeroFill ? 'được ghi 0' : 'để trống'}. Sau khi áp dụng, điểm được tự lưu.`}</span>
      <button class="btn" onclick={onClose}>Huỷ</button>
      <button class="btn primary" disabled={!ready.length || blocked} onclick={apply}>
        Áp dụng {total || ''} điểm{ready.length > 1 ? ` (${ready.length} cột)` : ''}
      </button>
    </div>
  </div>
</div>
