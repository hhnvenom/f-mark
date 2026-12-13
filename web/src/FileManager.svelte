<script>
  import { api, enc, sendJson, sortFiles, fmtTime, fmtAgo, fmtSize, uploadTarget, peekHeader, fileLabel, download, WEB, FG_ACCEPT, isGradeFile } from './lib.js';
  import { ask, notify } from './ui.svelte.js';

  // files: list from /api/files; current: open file name; dirty: unsaved edits in it.
  let { files, current, dirty, dataDir, onOpen, onExport, onSubmit, onUploaded, onRenamed, onDeleted, onImported } = $props();

  async function reveal() {
    try {
      await api('/api/reveal', { method: 'POST' });
    } catch (e) {
      notify(e.message, true);
    }
  }

  let query = $state('');
  let menuFor = $state(null);
  let dragging = $state(0);
  let busy = $state(false);
  let picker;
  let backupPicker;

  async function backup() {
    const d = new Date();
    const p = (n) => String(n).padStart(2, '0');
    try {
      const name = await download('/api/backup', `f-mark-sao-luu-${d.getFullYear()}${p(d.getMonth() + 1)}${p(d.getDate())}-${p(d.getHours())}${p(d.getMinutes())}.json`);
      notify(`Đã tải bản sao lưu ${name} — gồm mọi file điểm và lịch sử phiên bản.`);
    } catch (e) {
      notify(`Không sao lưu được: ${e.message}`, true);
    }
  }

  async function importBackup(list) {
    const file = list?.[0];
    if (backupPicker) backupPicker.value = '';
    if (!file) return;
    busy = true;
    try {
      const res = await api('/api/backup', sendJson('POST', await file.text()));
      const renamed = res.imported.filter((x) => x.to !== x.from);
      const parts = [`${res.imported.length} file`];
      if (renamed.length) parts.push(`${renamed.length} file trùng tên được đổi thành “… (khôi phục)”`);
      if (res.skipped.length) parts.push(`${res.skipped.length} file bỏ qua`);
      notify(`Đã khôi phục từ bản sao lưu: ${parts.join(', ')}.`, res.skipped.length > 0);
      await onImported();
    } catch (e) {
      notify(`Không khôi phục được: ${e.message}`, true);
    } finally {
      busy = false;
    }
  }

  const sorted = $derived(sortFiles(files));
  const rows = $derived.by(() => {
    const q = query.trim().toLowerCase();
    return q
      ? sorted.filter((f) => [f.name, f.semester, f.login].some((v) => v?.toLowerCase().includes(q)))
      : sorted;
  });

  const same2 = (a, b) => (a ?? '').trim().toLowerCase() === (b ?? '').trim().toLowerCase();
  const lostEdits = (name) => (name === current && dirty ? ' Các chỉnh sửa chưa lưu của tệp đang mở sẽ bị bỏ.' : '');

  async function upload(list) {
    const items = [...list];
    if (!items.length) return;
    busy = true;
    const done = [];
    try {
      for (const file of items) {
        const name = uploadTarget(file.name);
        // Picked without a filter (phones): accept any name whose content is a grade file.
        if (!/\.(fg|xml)$/i.test(file.name) && !(await isGradeFile(file))) {
          notify(`${file.name}: không phải file điểm .fg`, true);
          continue;
        }
        const send = (replace, as) => {
          const form = new FormData();
          form.append('file', file);
          if (replace) form.append('replace', '1');
          if (as) form.append('name', as);
          return api('/api/files', { method: 'POST', body: form });
        };

        // One file per semester: offer to update the file already holding this account + semester.
        const head = await peekHeader(file).catch(() => null);
        const same = head?.semester
          ? files.find((f) => !f.error && f.name !== name && same2(f.login, head.login) && same2(f.semester, head.semester))
          : null;
        if (same) {
          const choice = await ask({
            title: `Đã có file điểm ${fileLabel(same)}`,
            message: `“${file.name}” cùng tài khoản và học kỳ với “${same.name}”. Cập nhật vào file đó: điểm trong app sẽ được thay bằng điểm trong tệp tải lên, bản hiện tại vẫn nằm trong Lịch sử phiên bản và khôi phục được bất cứ lúc nào. Hoặc thêm thành một file riêng.${lostEdits(same.name)}`,
            confirm: 'Cập nhật file hiện có',
            alt: 'Thêm thành file riêng',
          });
          if (!choice) continue;
          if (choice === true) {
            try {
              await send(true, same.name);
              done.push({ name: same.name, replaced: true });
            } catch (e) {
              notify(`${file.name}: ${e.message}`, true);
            }
            continue;
          }
        }

        try {
          await send(false);
          done.push({ name, replaced: false });
        } catch (e) {
          if (e.status !== 409) {
            notify(`${file.name}: ${e.message}`, true);
            continue;
          }
          const ok = await ask({
            title: 'Tệp đã tồn tại',
            message: `“${name}” đã có. Tải lên làm phiên bản mới của tệp này? Nội dung hiện tại vẫn được giữ trong lịch sử phiên bản.${lostEdits(name)}`,
            confirm: 'Tải lên phiên bản mới',
          });
          if (!ok) continue;
          try {
            await send(true);
            done.push({ name, replaced: true });
          } catch (e2) {
            notify(`${file.name}: ${e2.message}`, true);
          }
        }
      }
    } finally {
      busy = false;
      if (picker) picker.value = '';
    }
    if (done.length) {
      notify(done.length === 1 ? `Đã tải lên ${done[0].name}` : `Đã tải lên ${done.length} tệp`);
      await onUploaded(done);
    }
  }

  async function rename(f) {
    const others = new Set(files.filter((x) => x.name !== f.name).map((x) => x.name.toLowerCase()));
    const fix = (v) => (/\.fg$/i.test(v.trim()) ? v.trim() : v.trim() + '.fg');
    const next = await ask({
      title: 'Đổi tên tệp',
      message: 'Lịch sử phiên bản được giữ nguyên theo tên mới.',
      input: f.name,
      confirm: 'Đổi tên',
      validate: (v) => {
        const n = fix(v);
        if (!v.trim()) return 'Nhập tên tệp';
        if (/[\\/<>:"|?*]/.test(n)) return 'Tên không được chứa các ký tự / \\ < > : " | ? *';
        if (n.startsWith('.')) return 'Tên không được bắt đầu bằng dấu chấm';
        if (others.has(n.toLowerCase())) return 'Đã có tệp trùng tên';
        return '';
      },
    });
    if (next === null || fix(next) === f.name) return;
    try {
      const res = await api(`/api/files/${enc(f.name)}`, sendJson('PATCH', { name: fix(next) }));
      notify(`Đã đổi tên thành ${res.name}`);
      await onRenamed(f.name, res.name);
    } catch (e) {
      notify(e.message, true);
    }
  }

  async function remove(f) {
    const ok = await ask({
      title: `Xoá ${f.name}?`,
      message: `Tệp và ${f.versions} phiên bản được chuyển vào thư mục .fmark/trash trong thư mục dữ liệu, có thể lấy lại thủ công từ đó.${lostEdits(f.name)}`,
      confirm: 'Xoá tệp',
      danger: true,
    });
    if (!ok) return;
    try {
      await api(`/api/files/${enc(f.name)}`, { method: 'DELETE' });
      notify(`Đã chuyển ${f.name} vào thùng rác`);
      await onDeleted(f.name);
    } catch (e) {
      notify(e.message, true);
    }
  }

  function onDrop(e) {
    e.preventDefault();
    dragging = 0;
    upload(e.dataTransfer.files);
  }
  const hasFiles = (e) => [...(e.dataTransfer?.types ?? [])].includes('Files');
</script>

<svelte:window onclick={() => (menuFor = null)} />

<!-- svelte-ignore a11y_no_static_element_interactions -->
<div class="fm" class:dragging={dragging > 0}
  ondragenter={(e) => hasFiles(e) && dragging++}
  ondragleave={(e) => hasFiles(e) && dragging--}
  ondragover={(e) => hasFiles(e) && e.preventDefault()}
  ondrop={onDrop}>
  <div class="page-head">
    <div>
      <h1>File điểm</h1>
      <p>Mỗi học kỳ một tệp .fg. Upload file .fg để bắt đầu: app làm việc trên bản sao của nó, tệp bạn chọn không bị thay đổi. Dùng “Xuất file .fg” để lấy bản đã sửa.</p>
      {#if WEB}
        <p class="data-dir">Dữ liệu lưu trong <b>trình duyệt này, trên máy này</b> (IndexedDB) — không gửi lên mạng. Nhớ <b>Sao lưu</b> định kỳ: xoá dữ liệu trình duyệt sẽ xoá cả dữ liệu app.</p>
      {:else if dataDir}
        <p class="data-dir">Dữ liệu của app: <code>{dataDir}</code> <button class="link" onclick={reveal}>Mở thư mục</button></p>
      {/if}
    </div>
    <div class="actions">
      <input type="file" accept=".json,application/json" hidden bind:this={backupPicker} onchange={(e) => importBackup(e.currentTarget.files)} />
      <button class="btn" disabled={busy || !files.length} onclick={backup} title="Tải một tệp .json chứa mọi file điểm và lịch sử phiên bản">
        <svg width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M12 4v11m0 0-4-4m4 4 4-4M5 19h14" /></svg>
        Sao lưu
      </button>
      <button class="btn" disabled={busy} onclick={() => backupPicker.click()} title="Nạp tệp sao lưu .json (từ bản web hoặc desktop); không ghi đè file đang có">
        <svg width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M3 12a9 9 0 1 0 3-6.7L3 8" /><path d="M3 3v5h5" /></svg>
        Khôi phục sao lưu
      </button>
      <input type="file" accept={FG_ACCEPT} multiple hidden bind:this={picker} onchange={(e) => upload(e.currentTarget.files)} />
      <button class="btn primary head-upload" disabled={busy} onclick={() => picker.click()}>
        <svg width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M12 16V4m0 0-4 4m4-4 4 4M5 20h14" /></svg>
        {busy ? 'Đang tải lên…' : 'Upload file .fg'}
      </button>
    </div>
  </div>

  {#if files.length}
    <div class="toolbar">
      <div class="search">
        <svg width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"><circle cx="11" cy="11" r="7" /><path d="m20 20-3.5-3.5" /></svg>
        <input type="text" placeholder="Tìm theo tên tệp, học kỳ, tài khoản…" bind:value={query} />
      </div>
    </div>
    <div class="summary"><span class="pill">{rows.length === files.length ? `${files.length} tệp` : `${rows.length} / ${files.length} tệp`}</span></div>

    <table class="list">
      <thead>
        <tr><th>Tệp</th><th>Học kỳ</th><th>Dữ liệu</th><th>Phiên bản</th><th>Cập nhật</th><th></th></tr>
      </thead>
      <tbody>
        {#each rows as f (f.name)}
          <tr>
            <td>
              <button class="link-strong" disabled={!!f.error} onclick={() => onOpen(f.name)}>{f.name}</button>
              <div class="sub">{f.login || '—'} · {fmtSize(f.size)}</div>
              <div class="tags">
                {#if f.name === current}<span class="badge">Đang mở</span>{/if}
                {#if f.name === current && dirty}<span class="badge warn">Chưa lưu</span>{/if}
                {#if f.error}<span class="badge warn" title={f.error}>Không đọc được</span>{/if}
              </div>
            </td>
            <td>{f.semester || '—'}</td>
            <td>
              {#if !f.error}{f.classes} lớp<div class="sub">{f.students} sinh viên</div>{/if}
            </td>
            <td>
              <button class="link" disabled={!!f.error} onclick={() => onOpen(f.name, 'history')}>{f.versions} phiên bản</button>
            </td>
            <td>
              {#if f.name === current}
                <span class="dot-inline" class:dirty={dirty}></span>{dirty ? 'Đang chỉnh sửa' : 'Đang mở'}
                <div class="sub">{fmtAgo(f.modified)}</div>
              {:else}
                {fmtAgo(f.modified)}<div class="sub">{fmtTime(f.modified)}</div>
              {/if}
            </td>
            <td class="row-menu">
              <button class="btn ghost icon" aria-label={`Thao tác với ${f.name}`} aria-expanded={menuFor === f.name}
                onclick={(e) => { e.stopPropagation(); menuFor = menuFor === f.name ? null : f.name; }}>
                <svg width="18" height="18" viewBox="0 0 24 24" fill="currentColor"><circle cx="5" cy="12" r="1.8" /><circle cx="12" cy="12" r="1.8" /><circle cx="19" cy="12" r="1.8" /></svg>
              </button>
              {#if menuFor === f.name}
                <div class="menu" role="menu">
                  <button role="menuitem" disabled={!!f.error} onclick={() => onOpen(f.name)}>Mở để nhập điểm</button>
                  <button role="menuitem" disabled={!!f.error} onclick={() => onOpen(f.name, 'history')}>Lịch sử phiên bản</button>
                  <button role="menuitem" disabled={!!f.error} onclick={() => onSubmit(f.name)}>Nộp lên Google Form…</button>
                  <button role="menuitem" disabled={!!f.error} onclick={() => onExport(f.name)}>Xuất file .fg…</button>
                  <hr />
                  <button role="menuitem" onclick={() => rename(f)}>Đổi tên…</button>
                  <button role="menuitem" class="danger-text" onclick={() => remove(f)}>Xoá…</button>
                </div>
              {/if}
            </td>
          </tr>
        {:else}
          <tr><td colspan="6" class="empty">Không có tệp nào khớp “{query}”.</td></tr>
        {/each}
      </tbody>
    </table>
  {/if}

  <div class="drop-card">
    <div class="drop-text">
      <h2>{files.length ? 'Thêm file điểm' : 'Chưa có tệp nào'}</h2>
      <p>Kéo thả tệp .fg (hoặc .xml) xuất từ phần mềm nhập điểm vào đây, hoặc chọn từ máy. App lưu một bản sao để chỉnh sửa, tệp bạn chọn giữ nguyên. Tệp trùng tên được lưu thành phiên bản mới, không mất dữ liệu cũ.</p>
    </div>
    <button class="drop-zone" disabled={busy} onclick={() => picker.click()}>
      <svg width="26" height="26" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.6" stroke-linecap="round" stroke-linejoin="round"><path d="M12 16V4m0 0-4 4m4-4 4 4M5 20h14" /></svg>
      <span class="dz-wide">{dragging ? 'Thả tệp để tải lên' : 'Kéo thả tệp vào đây hoặc bấm để chọn'}</span>
      <span class="dz-narrow">Chọn file .fg</span>
    </button>
  </div>
</div>
