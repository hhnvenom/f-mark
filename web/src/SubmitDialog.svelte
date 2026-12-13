<script>
  import { onMount } from 'svelte';
  import { api, enc, sendJson, fmtSize, parseFormUrl, formLink } from './lib.js';
  import { notify } from './ui.svelte.js';
  import { WEB } from './lib.js';

  // name: working copy to hand in; size: its size in bytes.
  // Without a name the dialog only edits the saved form link and teacher name.
  let { name = null, size = 0, onClose } = $props();
  const settingsOnly = $derived(!name);

  const MAX_SIZE = 10 << 20; // the form's own upload limit

  let teacherName = $state('');
  let url = $state('');
  let entry = $state('');
  let savedFormId = '';
  let loaded = $state(false);
  let busy = $state(false);
  let error = $state('');
  let done = $state(null); // { path, link }
  let nameInput = $state();

  onMount(async () => {
    try {
      const s = await api('/api/settings');
      teacherName = s.teacherName ?? '';
      url = s.formUrl ?? '';
      entry = s.nameEntry ?? '';
      savedFormId = parseFormUrl(url)?.id ?? '';
    } catch (e) {
      error = e.message;
    }
    loaded = true;
    queueMicrotask(() => nameInput?.focus());
  });

  const form = $derived(parseFormUrl(url));

  // A different form has different question ids: forget the old one unless
  // the pasted link carries its own.
  function onUrlInput() {
    const f = parseFormUrl(url);
    if (!f) return;
    if (f.entry) entry = f.entry;
    else if (f.id !== savedFormId) entry = '';
  }

  const problems = $derived.by(() => {
    const p = {};
    if (!teacherName.trim() && !settingsOnly) p.teacherName = 'Nhập tên giáo viên';
    if (!url.trim()) p.url = 'Dán link Google Form';
    else if (!form)
      p.url = /forms\.gle/.test(url)
        ? 'Hãy mở link rút gọn rồi dán link đầy đủ (bắt đầu bằng https://docs.google.com/forms/…)'
        : 'Không phải link Google Form (https://docs.google.com/forms/…)';
    if (entry && !/^(entry\.)?\d+$/.test(entry.trim())) p.entry = 'Mã ô chỉ gồm chữ số, ví dụ 123456789';
    return p;
  });
  const valid = $derived(Object.keys(problems).length === 0);
  const cleanEntry = $derived(entry.trim().replace(/^entry\./, ''));

  async function go() {
    if (!valid || busy) return;
    // Open the tab now, inside the click, so pop-up blockers allow it.
    const win = window.open('', '_blank');
    busy = true;
    error = '';
    try {
      await api('/api/settings', sendJson('PUT', { teacherName: teacherName.trim(), formUrl: form.base, nameEntry: cleanEntry }));
      savedFormId = form.id;
      const res = await api(`/api/files/${enc(name)}/handoff`, { method: 'POST' });
      const link = formLink(form.base, cleanEntry, teacherName.trim());
      if (win) {
        win.opener = null;
        win.location.href = link;
      }
      done = { path: res.path, downloaded: !!res.downloaded, link, opened: !!win };
    } catch (e) {
      win?.close();
      error = e.message;
    } finally {
      busy = false;
    }
  }

  async function saveOnly() {
    if (!valid || busy) return;
    busy = true;
    error = '';
    try {
      await api('/api/settings', sendJson('PUT', { teacherName: teacherName.trim(), formUrl: form.base, nameEntry: cleanEntry }));
      notify('Đã lưu link nộp điểm.');
      onClose();
    } catch (e) {
      error = e.message;
    } finally {
      busy = false;
    }
  }

  function tryForm() {
    if (form) window.open(formLink(form.base, cleanEntry, teacherName.trim()), '_blank', 'noopener');
  }

  function reopen() {
    window.open(done.link, '_blank', 'noopener');
  }
</script>

<svelte:window onkeydown={(e) => e.key === 'Escape' && !busy && onClose()} />

<!-- svelte-ignore a11y_click_events_have_key_events, a11y_no_static_element_interactions -->
<div class="overlay" onclick={(e) => e.target === e.currentTarget && !busy && onClose()}>
  <div class="modal submit-modal" role="dialog" aria-modal="true" aria-label={settingsOnly ? 'Link nộp điểm' : 'Nộp lên Google Form'}>
    <div class="modal-head">
      <div>
        {#if settingsOnly}
          <h2>Link nộp điểm</h2>
          <p>Google Form dùng khi bấm “Nộp lên Google Form”. Đổi link ở đây khi bộ môn gửi form mới cho kỳ/block mới.</p>
        {:else}
          <h2>Nộp lên Google Form</h2>
          <p>Tệp: <b>{name}</b> · {fmtSize(size)}</p>
        {/if}
      </div>
      <button class="btn ghost icon" aria-label="Đóng" disabled={busy} onclick={onClose}>
        <svg width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round"><path d="M6 6l12 12M18 6 6 18" /></svg>
      </button>
    </div>

    {#if done}
      <div class="dialog-body">
        <ol class="steps done">
          {#if done.downloaded}
            <li class="ok">Đã tải tệp <b>{name}</b> xuống (thư mục <b>Tải xuống / Downloads</b> của trình duyệt).</li>
          {:else}
            <li class="ok">Đã lưu tệp vào <code>{done.path}</code> và mở thư mục chứa nó.</li>
          {/if}
          <li class="ok">
            {#if done.opened}Đã mở form trong tab mới{:else}Trình duyệt chặn mở tab mới — bấm “Mở form” bên dưới{/if}{cleanEntry ? ', ô “Giáo viên” đã điền sẵn.' : '.'}
          </li>
          <li class="todo">Trong form: bấm <b>Add file</b>, kéo tệp từ cửa sổ thư mục vào (hoặc chọn <b>Browse</b> trong Downloads), kiểm tra lại rồi bấm <b>Submit</b>.</li>
        </ol>
      </div>
      <div class="modal-foot">
        <span class="hint">App không tự bấm Submit thay bạn.</span>
        <button class="btn" onclick={reopen}>Mở form</button>
        <button class="btn primary" onclick={onClose}>Xong</button>
      </div>
    {:else}
      <form class="dialog-body submit-form" onsubmit={(e) => { e.preventDefault(); settingsOnly ? saveOnly() : go(); }}>
        <label>Tên giáo viên{#if settingsOnly} <span class="opt">(điền sẵn vào form)</span>{/if}
          <input type="text" bind:this={nameInput} bind:value={teacherName} placeholder="Họ tên như cần điền trong form" disabled={!loaded} />
          {#if loaded && problems.teacherName && teacherName !== ''}<span class="field-error">{problems.teacherName}</span>{/if}
        </label>
        <label>Link Google Form
          <input type="text" bind:value={url} oninput={onUrlInput} placeholder="https://docs.google.com/forms/d/e/…/viewform" disabled={!loaded} spellcheck="false" />
          {#if url && problems.url}<span class="field-error">{problems.url}</span>{/if}
        </label>
        <label>Mã ô “Giáo viên” <span class="opt">(không bắt buộc — để điền sẵn tên)</span>
          <input type="text" bind:value={entry} placeholder="Ví dụ 123456789" disabled={!loaded} spellcheck="false" />
          {#if problems.entry}<span class="field-error">{problems.entry}</span>
          {:else if form && !cleanEntry}<span class="field-hint">Chưa có mã cho form này: form vẫn mở được, nhưng bạn tự gõ tên trong form.</span>{/if}
        </label>

        <details class="entry-help" open={settingsOnly && !cleanEntry}>
          <summary>Cách lấy mã ô “Giáo viên”</summary>
          <div class="help-body">
            <p class="help-lead">Mã ô là dãy số sau <code>entry.</code> mà Google Form gán cho câu hỏi “Giáo viên”, ví dụ <code>entry.<b>123456789</b></code> → nhập <b>123456789</b>.</p>
            <div class="help-way">
              <span class="help-tag">Cách 1 · Người tạo/sửa form</span>
              <ol>
                <li>Mở form ở chế độ chỉnh sửa, bấm <b>⋮</b> (góc trên bên phải) → <b>Lấy đường liên kết điền sẵn</b> <span class="opt">(Get pre-filled link)</span>.</li>
                <li>Gõ tên bất kỳ vào ô “Giáo viên” → <b>Lấy đường liên kết</b> → <b>Sao chép đường liên kết</b>.</li>
                <li>Dán link đó vào ô <b>Link Google Form</b> ở trên — app <b>tự tách mã ô</b>, không cần làm gì thêm.</li>
              </ol>
            </div>
            <div class="help-way">
              <span class="help-tag">Cách 2 · Người nộp (không có quyền sửa form)</span>
              <ol>
                <li>Mở form trong Chrome/Edge (đăng nhập Google nếu được hỏi).</li>
                <li>Nhấp chuột phải vào ô nhập “Giáo viên” → <b>Kiểm tra</b> <span class="opt">(Inspect)</span>, hoặc nhấn <kbd>F12</kbd>.</li>
                <li>Trong khung DevTools nhấn <kbd>Ctrl</kbd>+<kbd>F</kbd> (<kbd>⌘</kbd>+<kbd>F</kbd> trên Mac), tìm <code>entry.</code> — dòng
                  <code>&lt;input type="hidden" name="entry.<b>123456789</b>"…&gt;</code> nằm ngay gần câu hỏi “Giáo viên”.</li>
                <li>Chép dãy số sau <code>entry.</code> vào ô <b>Mã ô “Giáo viên”</b>. Nếu form có nhiều câu hỏi, chọn mã gần câu “Giáo viên” nhất.</li>
              </ol>
            </div>
            {#if form}
              <p class="help-check">Kiểm tra: bấm <b>Mở thử form</b>{settingsOnly ? '' : ' (trong Link nộp điểm)'} — nếu ô “Giáo viên” đã có sẵn tên là mã đúng.</p>
            {/if}
          </div>
        </details>

        {#if !settingsOnly && size > MAX_SIZE}
          <div class="notice">Tệp lớn hơn 10 MB, form có thể không nhận.</div>
        {/if}
        {#if error}<div class="notice">{error}</div>{/if}

        {#if !settingsOnly}
        <ol class="steps">
          <li>{#if WEB}Trình duyệt tải bản đã sửa xuống thư mục <b>Downloads</b>.{:else}App lưu bản đã sửa vào thư mục <b>Downloads</b> và mở thư mục đó.{/if}</li>
          <li>Form mở trong tab mới{cleanEntry ? ', tên đã điền sẵn' : ''}. Form yêu cầu đăng nhập tài khoản Google.</li>
          <li>Bạn bấm <b>Add file</b>, kéo tệp vào, rồi tự bấm <b>Submit</b>.</li>
        </ol>
        {/if}
        <button type="submit" hidden aria-hidden="true" tabindex="-1"></button>
      </form>
      <div class="modal-foot">
        <span class="hint"></span>
        <button class="btn" disabled={busy} onclick={onClose}>Huỷ</button>
        {#if settingsOnly}
          <button class="btn" disabled={!form} onclick={tryForm} title="Mở form trong tab mới để kiểm tra">Mở thử form</button>
          <button class="btn primary" disabled={!loaded || !valid || busy} onclick={saveOnly}>{busy ? 'Đang lưu…' : 'Lưu'}</button>
        {:else}
          <button class="btn primary" disabled={!loaded || !valid || busy} onclick={go}>
            {busy ? 'Đang chuẩn bị…' : 'Lưu tệp & mở form'}
          </button>
        {/if}
      </div>
    {/if}
  </div>
</div>
