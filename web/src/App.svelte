<script>
  import { onMount } from 'svelte';
  import ClassView from './ClassView.svelte';
  import FileManager from './FileManager.svelte';
  import History from './History.svelte';
  import Dialog from './Dialog.svelte';
  import SubmitDialog from './SubmitDialog.svelte';
  import PasteMulti from './PasteMulti.svelte';
  import Welcome from './Welcome.svelte';
  import DownloadButtons from './DownloadButtons.svelte';
  import StarButton from './StarButton.svelte';
  import StarInvite from './StarInvite.svelte';
  import ClassList from './ClassList.svelte';
  import { isValidGrade, withoutIds, api, enc, sendJson, sortFiles, exportFile, setGrade, fileLabel, fmtTime, WEB, CONNECT_SRC, DOWNLOADS, VERSION } from './lib.js';
  import { ask, notify } from './ui.svelte.js';

  const LAST = 'fmark:last-file';
  const SEM = 'fmark:semester';

  let files = $state([]);
  let fileName = $state('');
  let doc = $state(null);
  let savedJson = $state('');
  let orig = $state.raw(new Map());
  let lossless = $state(true);
  let page = $state('files'); // 'files' | 'classes' | 'history' | 'info' | class index
  let treeOpen = $state(true); // open file's classes shown in the sidebar
  let classQuery = $state(''); // search carried from the class list into a class
  let saving = $state(false);
  let ready = $state(false);
  let switcherOpen = $state(false);
  let semFilter = $state(localStorage.getItem(SEM) ?? ''); // '' = every semester
  let historyRefresh = $state(0);
  let dataDir = $state('');
  let submitFor = $state(null); // file being handed to the Google Form
  let pasteMulti = $state(false);
  let formLinkOpen = $state(false);
  let stopped = $state(false);
  let lastSaved = $state(0); // time of the last successful save, for the status line
  let failedJson = ''; // content whose autosave failed: not retried until edited again

  let uid = 0;
  const newId = () => ++uid;

  const currentJson = $derived(doc ? withoutIds(doc) : '');
  const dirty = $derived(doc !== null && currentJson !== savedJson);
  const invalidCount = $derived.by(() => {
    if (!doc) return 0;
    let n = 0;
    for (const c of doc.classes)
      for (const s of c.students) {
        if (!s.roll.trim()) n++;
        for (const g of s.grades) if (g.grade !== '' && !isValidGrade(g.grade)) n++; // blank = not entered yet
      }
    return n;
  });
  const sortedFiles = $derived(sortFiles(files));
  const semOf = (f) => (f.semester ?? '').trim();
  // Semesters present, newest first, with how many files each has.
  const semesters = $derived.by(() => {
    const out = [];
    for (const f of sortedFiles) {
      if (f.error) continue;
      const s = semOf(f);
      const hit = out.find((x) => x.name === s);
      if (hit) hit.count++;
      else out.push({ name: s, count: 1, accounts: new Set() });
      out.find((x) => x.name === s).accounts.add(f.login || '?');
    }
    return out;
  });
  const activeSem = $derived(semesters.some((s) => s.name === semFilter) ? semFilter : '');
  const treeFiles = $derived(activeSem ? sortedFiles.filter((f) => semOf(f) === activeSem) : sortedFiles);
  // Sidebar names: the account when one semester is shown, otherwise "account - semester";
  // files that would share a name show their file name instead.
  const treeLabels = $derived.by(() => {
    const base = new Map(treeFiles.map((f) => [f.name, activeSem ? f.login || fileLabel(f) : fileLabel(f)]));
    const seen = {};
    for (const l of base.values()) seen[l] = (seen[l] ?? 0) + 1;
    return new Map([...base].map(([n, l]) => [n, seen[l] > 1 ? n.replace(/\.fg$/i, '') : l]));
  });
  const editing = $derived(doc && (typeof page === 'number' || page === 'info'));

  // Installs `data` as the saved baseline that edits are compared against.
  function setDoc(data) {
    const map = new Map();
    for (const c of data.classes)
      for (const s of c.students) {
        s._id = newId();
        map.set(s._id, { roll: s.roll, name: s.name, grades: Object.fromEntries(s.grades.map((g) => [g.component, g.grade])) });
      }
    orig = map;
    savedJson = withoutIds(data);
    doc = data;
    if (typeof page === 'number' && page >= data.classes.length) page = data.classes.length ? 0 : 'info';
  }

  function closeDoc() {
    doc = null;
    fileName = '';
    savedJson = '';
    localStorage.removeItem(LAST);
    page = 'files';
  }

  async function refreshFiles() {
    try {
      files = await api('/api/files');
    } catch (e) {
      notify(`Không đọc được danh sách tệp: ${e.message}`, true);
    }
  }

  /** Loads a file without asking about unsaved edits; callers do that. */
  async function loadFile(name, target = 'classes') {
    try {
      const res = await api(`/api/files/${enc(name)}`);
      fileName = res.name;
      lossless = res.lossless;
      page = target;
      treeOpen = true;
      setDoc(res.data);
      // Keep the opened file visible in the sidebar filter.
      if (semFilter && semOf(res.data) !== semFilter) {
        semFilter = semOf(res.data);
        localStorage.setItem(SEM, semFilter);
      }
      localStorage.setItem(LAST, name);
      return true;
    } catch (e) {
      notify(`Không mở được ${name}: ${e.message}`, true);
      return false;
    }
  }

  async function discardOk(message) {
    if (await flush()) return true;
    return !!(await ask({ title: 'Bỏ chỉnh sửa chưa lưu?', message, confirm: 'Bỏ chỉnh sửa', danger: true }));
  }

  async function open(name, target = 'classes') {
    switcherOpen = false;
    if (doc && name === fileName) {
      page = target;
      treeOpen = true;
      return;
    }
    if (!(await discardOk(`Bạn đang có chỉnh sửa chưa lưu trong ${fileName}. Mở ${name} sẽ bỏ các chỉnh sửa đó.`))) return;
    await loadFile(name, target);
  }

  async function save() {
    if (!dirty || saving || invalidCount) return;
    saving = true;
    try {
      const body = withoutIds(doc);
      await api(`/api/files/${enc(fileName)}`, sendJson('PUT', body));
      setDoc(JSON.parse(body));
      lossless = true;
      lastSaved = Date.now();
      historyRefresh++;
      notify('Đã lưu — phiên bản mới đã được ghi vào lịch sử.');
      refreshFiles();
    } catch (e) {
      notify(e.message, true);
    } finally {
      saving = false;
    }
  }

  // ---------- autosave ----------

  /**
   * Saves the edits in place. Unlike save() it keeps the document object, so
   * the table, focus and "changed" highlights stay as they are. On the server
   * autosaves within a few minutes of each other share one history entry.
   */
  async function autosave() {
    if (!dirty || saving || invalidCount || currentJson === failedJson) return;
    saving = true;
    const name = fileName;
    const body = currentJson;
    try {
      await api(`/api/files/${enc(name)}?auto=1`, sendJson('PUT', body));
      if (name === fileName) {
        savedJson = body;
        lossless = true;
        lastSaved = Date.now();
      }
      historyRefresh++;
      refreshFiles();
    } catch (e) {
      failedJson = body;
      notify(`Tự lưu thất bại: ${e.message}. Bấm “Lưu ngay” để thử lại.`, true);
    } finally {
      saving = false;
    }
  }

  // Save 1.5 s after the last edit.
  $effect(() => {
    if (!dirty || saving || invalidCount || currentJson === failedJson) return;
    const t = setTimeout(autosave, 1500);
    return () => clearTimeout(t);
  });

  /** Saves pending edits now. Returns true when nothing is left unsaved. */
  async function flush() {
    document.activeElement?.blur(); // commit the cell being typed in
    while (saving) await new Promise((r) => setTimeout(r, 50));
    if (dirty && !invalidCount) {
      failedJson = '';
      await autosave();
    }
    return !dirty;
  }

  // ---------- file manager callbacks ----------

  async function onUploaded(done) {
    await refreshFiles();
    const replacedOpen = done.some((d) => d.replaced && d.name === fileName);
    if (replacedOpen) await loadFile(fileName, page); // user agreed to drop edits in the dialog
    else if (!doc) await loadFile(done[0].name, 'files');
  }

  async function onRenamed(from, to) {
    if (from === fileName) {
      fileName = to;
      localStorage.setItem(LAST, to);
    }
    await refreshFiles();
  }

  async function onDeleted(name) {
    if (name === fileName) closeDoc();
    await refreshFiles();
  }

  async function onImported() {
    await refreshFiles();
    if (!doc) {
      const first = sortedFiles.find((f) => !f.error);
      if (first) await loadFile(first.name, 'classes');
    }
  }

  async function onRestored() {
    await loadFile(fileName, 'history');
    await refreshFiles();
  }

  /**
   * Only saved content leaves the app: if `name` is the open file with
   * edits, offer to save first. Returns false if the user backs out.
   */
  async function ensureSaved(name, verb) {
    if (name !== fileName || !dirty) return true;
    if (await flush()) return true;
    if (invalidCount) notify(`Còn ${invalidCount} ô không hợp lệ — sửa trước khi ${verb}.`, true);
    return false; // otherwise the save error is already shown
  }

  /** Writes pasted columns into a class, shows that class, and saves right away. */
  async function applyMulti(classIndex, columns) {
    const cls = doc.classes[classIndex];
    let n = 0;
    for (const { component, items } of columns)
      for (const { student, value } of items) {
        setGrade(student, component, value, cls.components);
        n++;
      }
    classQuery = '';
    page = classIndex;
    if (invalidCount) {
      notify(`Đã ghi ${n} điểm vào bảng nhưng CHƯA LƯU: còn ${invalidCount} ô không hợp lệ ở nơi khác trong tệp.`, true);
      return;
    }
    await save();
    if (!dirty) notify(`Đã ghi và lưu ${n} điểm vào ${cls.subject} · ${cls.class}.`);
  }

  function showClass(i, query = '') {
    classQuery = query;
    page = i;
  }

  async function doSubmit(name) {
    if (await ensureSaved(name, 'nộp')) submitFor = name;
  }

  /** Exports a working copy; offers to save first if it is the open file with edits. */
  async function doExport(name) {
    if (!(await ensureSaved(name, 'xuất'))) return;
    try {
      const saved = await exportFile(name);
      if (saved) notify(`Đã xuất ${saved}`);
    } catch (e) {
      notify(`Không xuất được: ${e.message}`, true);
    }
  }

  async function quit() {
    await flush();
    const ok = await ask({
      title: 'Thoát f-mark?',
      message: `Máy chủ của ứng dụng sẽ tắt; mở lại ứng dụng để tiếp tục dùng.${dirty ? ' Các chỉnh sửa chưa lưu sẽ bị mất.' : ''}`,
      confirm: 'Thoát',
      danger: dirty,
    });
    if (!ok) return;
    try {
      await api('/api/shutdown', { method: 'POST' });
      doc = null; // nothing left to save; also silences the leave-page warning
      stopped = true;
    } catch (e) {
      notify(e.message, true);
    }
  }

  /** Shows only one semester's files (or all with ''), opening one of them if needed. */
  async function pickSemester(name) {
    switcherOpen = false;
    semFilter = name;
    localStorage.setItem(SEM, name);
    if (!name || (doc && semOf(doc) === name)) return;
    const first = sortedFiles.find((f) => !f.error && semOf(f) === name);
    if (first) await open(first.name, page === 'history' ? 'history' : 'classes');
  }

  onMount(async () => {
    api('/api/info').then((i) => (dataDir = i.dataDir)).catch(() => {});
    // Ask the browser not to evict the app's data when the disk is low.
    if (WEB) navigator.storage?.persist?.().catch(() => {});
    await refreshFiles();
    const last = localStorage.getItem(LAST);
    const pool = semFilter ? sortedFiles.filter((f) => semOf(f) === semFilter) : sortedFiles;
    const first = pool.find((f) => f.name === last && !f.error) ?? pool.find((f) => !f.error) ?? sortedFiles.find((f) => !f.error);
    if (first) await loadFile(first.name, 'classes');
    if (!first) page = 'welcome';
    ready = true;
  });

  // Sidebar: on wide screens it can be hidden (remembered); on narrow screens
  // it is a drawer that slides over the page and closes after navigating.
  const NARROW = '(max-width: 860px)';
  let narrow = $state(matchMedia(NARROW).matches);
  let sideHidden = $state(localStorage.getItem('fmark:side') === 'hidden');
  let drawerOpen = $state(false);
  const sideShown = $derived(narrow ? drawerOpen : !sideHidden);
  function toggleSide() {
    if (narrow) drawerOpen = !drawerOpen;
    else {
      sideHidden = !sideHidden;
      localStorage.setItem('fmark:side', sideHidden ? 'hidden' : 'shown');
    }
  }
  onMount(() => {
    const mq = matchMedia(NARROW);
    const on = () => { narrow = mq.matches; drawerOpen = false; };
    mq.addEventListener('change', on);
    return () => mq.removeEventListener('change', on);
  });
  // Picking a page in the drawer closes it (the tree's expand arrows don't).
  function onSideClick(e) {
    if (narrow && e.target.closest('.nav-item, .menu button[role="menuitem"]')) drawerOpen = false;
  }
</script>

<svelte:window
  onkeydown={(e) => {
    if ((e.metaKey || e.ctrlKey) && e.key === '\\') {
      e.preventDefault();
      toggleSide();
      return;
    }
    if (e.key === 'Escape' && narrow && drawerOpen) drawerOpen = false;
    if ((e.metaKey || e.ctrlKey) && e.key.toLowerCase() === 's') {
      e.preventDefault();
      document.activeElement?.blur(); // commit the cell being typed in
      failedJson = '';
      save();
    }
  }}
  onclick={() => (switcherOpen = false)}
  onbeforeunload={(e) => dirty && e.preventDefault()}
/>

<div class="shell" class:side-hidden={!sideShown} class:narrow>
  <header class="mobile-bar">
    <button class="btn ghost icon side-toggle" onclick={toggleSide} aria-label="Mở menu" aria-expanded={sideShown}>
      <svg width="20" height="20" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round"><path d="M4 7h16M4 12h16M4 17h16" /></svg>
    </button>
    <span class="mb-title">f-mark</span>
    {#if doc}<span class="mb-file">{fileLabel(doc)}</span>{/if}
  </header>
  {#if narrow && drawerOpen}
    <div class="drawer-backdrop" onclick={() => (drawerOpen = false)} aria-hidden="true"></div>
  {/if}
  {#if !narrow && sideHidden}
    <button class="btn ghost icon side-toggle side-reopen" onclick={toggleSide} title="Hiện thanh bên (Ctrl/⌘ + \\)" aria-label="Hiện thanh bên">
      <svg width="18" height="18" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round"><rect x="3" y="4" width="18" height="16" rx="2.5" /><path d="M9 4v16" /></svg>
    </button>
  {/if}
  <aside class="sidebar" inert={!sideShown} onclickcapture={onSideClick}>
    <div class="side-head-wrap">
      <button class="side-head" aria-haspopup="menu" aria-expanded={switcherOpen}
        onclick={(e) => { e.stopPropagation(); switcherOpen = !switcherOpen; }}>
        <svg class="logo" width="20" height="20" viewBox="0 0 24 24" fill="currentColor" aria-hidden="true"><circle cx="2.4" cy="2.4" r="1.9" /><circle cx="7.2" cy="2.4" r="1.9" opacity=".22" /><circle cx="12.0" cy="2.4" r="1.9" opacity=".22" /><circle cx="16.8" cy="2.4" r="1.9" opacity=".22" /><circle cx="21.6" cy="2.4" r="1.9" /><circle cx="2.4" cy="7.2" r="1.9" /><circle cx="7.2" cy="7.2" r="1.9" /><circle cx="12.0" cy="7.2" r="1.9" opacity=".22" /><circle cx="16.8" cy="7.2" r="1.9" /><circle cx="21.6" cy="7.2" r="1.9" /><circle cx="2.4" cy="12.0" r="1.9" /><circle cx="7.2" cy="12.0" r="1.9" opacity=".22" /><circle cx="12.0" cy="12.0" r="1.9" /><circle cx="16.8" cy="12.0" r="1.9" opacity=".22" /><circle cx="21.6" cy="12.0" r="1.9" /><circle cx="2.4" cy="16.8" r="1.9" /><circle cx="7.2" cy="16.8" r="1.9" opacity=".22" /><circle cx="12.0" cy="16.8" r="1.9" opacity=".22" /><circle cx="16.8" cy="16.8" r="1.9" opacity=".22" /><circle cx="21.6" cy="16.8" r="1.9" /><circle cx="2.4" cy="21.6" r="1.9" /><circle cx="7.2" cy="21.6" r="1.9" opacity=".22" /><circle cx="12.0" cy="21.6" r="1.9" opacity=".22" /><circle cx="16.8" cy="21.6" r="1.9" opacity=".22" /><circle cx="21.6" cy="21.6" r="1.9" /></svg>
        <span class="who">f-mark</span>
        <span class="badge">{activeSem || 'Tất cả học kỳ'}</span>
        <svg class="chev" width="14" height="14" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round"><path d="m7 10 5 5 5-5" /></svg>
      </button>
      <button class="btn ghost icon side-toggle side-collapse" onclick={toggleSide}
        title={narrow ? 'Đóng menu' : 'Ẩn thanh bên (Ctrl/⌘ + \\)'} aria-label={narrow ? 'Đóng menu' : 'Ẩn thanh bên'}>
        {#if narrow}<svg width="18" height="18" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round"><path d="M6 6l12 12M18 6 6 18" /></svg>{:else}<svg width="18" height="18" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round"><rect x="3" y="4" width="18" height="16" rx="2.5" /><path d="M9 4v16" /></svg>{/if}
      </button>
      {#if switcherOpen}
        <div class="menu switcher" role="menu">
          <div class="menu-label">Học kỳ</div>
          <button role="menuitem" onclick={() => pickSemester('')}>
            <span class="check">{#if !activeSem}✓{/if}</span>
            <span class="grow">
              <span class="strong">Tất cả học kỳ</span>
              <span class="sub">{files.length} file điểm</span>
            </span>
          </button>
          {#each semesters as s (s.name)}
            <button role="menuitem" onclick={() => pickSemester(s.name)}>
              <span class="check">{#if activeSem === s.name}✓{/if}</span>
              <span class="grow">
                <span class="strong">{s.name || 'Không rõ học kỳ'}</span>
                <span class="sub">{s.count} file · {[...s.accounts].join(', ')}</span>
              </span>
            </button>
          {:else}
            <div class="menu-empty">Chưa có tệp nào</div>
          {/each}
          <hr />
          <button role="menuitem" onclick={() => { switcherOpen = false; page = 'files'; }}>
            <span class="check"></span>Quản lý file điểm…
          </button>
        </div>
      {/if}
    </div>

    <nav class="side-nav">
      <button class="nav-item" class:active={page === 'welcome'} onclick={() => (page = 'welcome')}>
        <svg width="18" height="18" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round"><path d="M3 10.5 12 4l9 6.5V19a1 1 0 0 1-1 1h-5v-6H9v6H4a1 1 0 0 1-1-1z" /></svg>
        Welcome
      </button>
      <button class="nav-item" class:active={page === 'files'} onclick={() => (page = 'files')}>
        <svg width="18" height="18" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round"><path d="M3 7.5A1.5 1.5 0 0 1 4.5 6H9l2 2h8.5A1.5 1.5 0 0 1 21 9.5v8a1.5 1.5 0 0 1-1.5 1.5h-15A1.5 1.5 0 0 1 3 17.5z" /></svg>
        File điểm
        <span class="count">{treeFiles.length}</span>
      </button>

      <div class="tree">
        {#each treeFiles as f (f.name)}
          {@const isOpen = doc && f.name === fileName}
          <div class="tree-row" class:open={isOpen && treeOpen} class:current={isOpen}>
            <button class="tree-twisty" disabled={!!f.error} aria-label={isOpen && treeOpen ? 'Thu gọn' : 'Mở rộng'} aria-expanded={!!(isOpen && treeOpen)}
              onclick={() => (isOpen ? (treeOpen = !treeOpen) : open(f.name, 'classes'))}>
              <svg width="12" height="12" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2.4" stroke-linecap="round" stroke-linejoin="round"><path d="m9 6 6 6-6 6" /></svg>
            </button>
            <button class="nav-item tree-file" class:active={isOpen && page === 'classes'} disabled={!!f.error} title={f.name}
              onclick={() => open(f.name, 'classes')}>
              <span class="tree-name">{treeLabels.get(f.name)}</span>
            </button>
          </div>
          {#if isOpen && treeOpen}
            <div class="nav-group tree-children">
              {#each doc.classes as c, i}
                <button class="nav-item" class:active={page === i} onclick={() => showClass(i)}>
                  <span>{c.subject} <span style="color:var(--dim)">·</span> {c.class}</span>
                  <span class="count">{c.students.length}</span>
                </button>
              {/each}
              <div class="tree-sep"></div>
              <button class="nav-item" class:active={page === 'history'} onclick={() => (page = 'history')}>
                <svg width="18" height="18" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round"><path d="M3 12a9 9 0 1 0 3-6.7L3 8" /><path d="M3 3v5h5M12 7v5l3 2" /></svg>
                Lịch sử phiên bản
              </button>
              <button class="nav-item" class:active={page === 'info'} onclick={() => (page = 'info')}>
                <svg width="18" height="18" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round"><circle cx="12" cy="12" r="3" /><path d="M19.4 15a1.7 1.7 0 0 0 .3 1.8l.1.1a2 2 0 1 1-2.8 2.8l-.1-.1a1.7 1.7 0 0 0-2.8 1.2V21a2 2 0 1 1-4 0v-.1a1.7 1.7 0 0 0-2.9-1.2l-.1.1a2 2 0 1 1-2.8-2.8l.1-.1A1.7 1.7 0 0 0 3.1 14H3a2 2 0 1 1 0-4h.1a1.7 1.7 0 0 0 1.2-2.9l-.1-.1a2 2 0 1 1 2.8-2.8l.1.1a1.7 1.7 0 0 0 1.9.3A1.7 1.7 0 0 0 10 3.1V3a2 2 0 1 1 4 0v.1a1.7 1.7 0 0 0 2.9 1.2l.1-.1a2 2 0 1 1 2.8 2.8l-.1.1a1.7 1.7 0 0 0-.3 1.9 1.7 1.7 0 0 0 1.5 1H21a2 2 0 1 1 0 4h-.1a1.7 1.7 0 0 0-1.5 1z" /></svg>
                Thông tin file
              </button>
            </div>
          {/if}
        {/each}
      </div>

    </nav>

    <div class="side-foot">
      {#if WEB && DOWNLOADS}
        <div class="side-label">Tải bản desktop</div>
        <DownloadButtons compact />
      {/if}
      <button class="privacy" onclick={() => { page = 'welcome'; queueMicrotask(() => document.getElementById('privacy')?.scrollIntoView({ behavior: 'smooth' })); }}
        title="Xem chi tiết cách f-mark giữ dữ liệu trên máy bạn">
        <span class="pv-head">
          <svg width="15" height="15" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M12 3 4 6v6c0 4.5 3.4 8.3 8 9 4.6-.7 8-4.5 8-9V6z" /><path d="m9 12 2 2 4-4" /></svg>
          Dữ liệu không rời máy bạn
        </span>
        <code class="pv-csp">{CONNECT_SRC}</code>
        <span class="pv-sub">{WEB ? 'Trình duyệt chặn mọi kết nối mạng của trang' : 'Chỉ kết nối tới app trên chính máy này'}</span>
      </button>
      <button class="nav-item" onclick={() => (formLinkOpen = true)} title="Đặt link Google Form dùng để nộp điểm">
        <svg width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M10 14a4 4 0 0 0 5.7 0l3-3a4 4 0 0 0-5.7-5.7l-1 1" /><path d="M14 10a4 4 0 0 0-5.7 0l-3 3a4 4 0 0 0 5.7 5.7l1-1" /></svg>
        Link nộp điểm
      </button>
      <div class="about">
        <div class="about-app">F-mark <span class="about-ver" title={WEB ? 'Phiên bản web' : 'Phiên bản desktop'}>{VERSION === 'dev' ? 'dev' : `v${VERSION}`}</span></div>
        <div class="about-tag">Quản lý điểm thay thế Fuge</div>
        <div class="about-author">BM CNTT · FPOLY Đà Nẵng</div>
        <StarButton compact />
      </div>
      {#if !WEB}<button class="nav-item quit" onclick={quit}>
        <svg width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round"><path d="M12 3v9M6.3 6.3a8 8 0 1 0 11.4 0" /></svg>
        Thoát ứng dụng
      </button>{/if}
    </div>
  </aside>

  <main class="main">
    {#if !ready}
      <div class="empty">Đang tải…</div>
    {:else if page === 'welcome'}
      <Welcome hasFiles={files.length > 0} current={doc ? fileLabel(doc) : ''}
        onUpload={() => (page = 'files')} onOpenCurrent={() => (page = 'classes')} onFormLink={() => (formLinkOpen = true)} />
    {:else if page === 'files' || !doc}
      <FileManager {files} current={fileName} {dirty} {dataDir} onOpen={open} onExport={doExport} onSubmit={doSubmit} {onUploaded} {onRenamed} {onDeleted} onImported={onImported} />
    {:else if page === 'classes'}
      <ClassList {doc} {fileName} onOpenClass={showClass} onSubmit={() => doSubmit(fileName)} onExport={() => doExport(fileName)} />
    {:else if page === 'history'}
      <History {fileName} {dirty} refresh={historyRefresh} {onRestored} />
    {:else if editing}
      {@const cls = page === 'info' ? null : doc.classes[page]}
      <div class="page-head" class:class-head={!!cls}>
        <div>
          {#if cls}
            <h1>{cls.subject} <span style="color:var(--dim)">/</span> {cls.class}</h1>
            <p>Sửa trực tiếp trong bảng. Để trống ô nếu sinh viên chưa có đầu điểm đó. <span style="color:var(--muted)">Điểm được tự động lưu sau mỗi lần sửa. Bấm vào tiêu đề cột điểm để dán cả cột từ Excel.</span></p>
          {:else}
            <h1>Thông tin file</h1>
            <p>Các trường chung của file và danh sách lớp.</p>
          {/if}
        </div>
        <div class="actions">
          {#if invalidCount}<span class="badge warn">{invalidCount} ô không hợp lệ</span>{/if}
          <button class="btn" disabled={saving} onclick={() => doSubmit(fileName)} title="Lưu tệp vào Downloads và mở Google Form để nộp">
            <svg width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M4 12 20 4l-4 16-4-7-8-1z" /><path d="m12 13 8-9" /></svg>
            Nộp lên Google Form
          </button>
          <button class="btn" disabled={saving} onclick={() => doExport(fileName)} title="Lưu bản đã sửa ra nơi bạn chọn">
            <svg width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M12 4v11m0 0-4-4m4 4 4-4M5 19h14" /></svg>
            Xuất file .fg
          </button>
          <button class="btn primary" disabled={!dirty || saving || invalidCount > 0} onclick={() => { failedJson = ''; save(); }}>
            {saving ? 'Đang lưu…' : dirty ? 'Lưu ngay' : 'Đã lưu'}
          </button>
        </div>
      </div>

      {#if !lossless}
        <div class="notice">
          File này chứa nội dung hoặc định dạng mà công cụ chưa hỗ trợ đầy đủ. Khi lưu, phần đó có thể bị mất — bản hiện tại vẫn được giữ trong <b>Lịch sử phiên bản</b>.
        </div>
      {/if}

      {#if cls}
        {#key `${fileName}:${page}`}
          <ClassView bind:cls={doc.classes[page]} {orig} {newId} initialQuery={classQuery} onPasteMulti={() => (pasteMulti = true)} />
        {/key}
      {:else}
        <div class="card">
          <h2>Thông tin chung</h2>
          <p>Ghi vào các thẻ Version, Semester, Login, Password của file.</p>
          <div class="form">
            <label>Học kỳ (Semester)<input type="text" bind:value={doc.semester} /></label>
            <label>Tài khoản (Login)<input type="text" bind:value={doc.login} /></label>
            <label>Phiên bản (Version)<input type="text" bind:value={doc.version} /></label>
            <label>Mật khẩu (Password) · chỉ xem<input type="text" value={doc.password} placeholder="(trống)" readonly title="Do công cụ của trường tạo (thường là mã băm); sửa có thể khiến file không mở hoặc không nạp được." /></label>
          </div>
        </div>
        <div class="card">
          <h2>Danh sách lớp</h2>
          <p>Đổi mã môn hoặc mã lớp nếu cần.</p>
          <table class="plain">
            <thead><tr><th>Môn</th><th>Lớp</th><th>Sinh viên</th><th>Đầu điểm</th></tr></thead>
            <tbody>
              {#each doc.classes as c}
                <tr>
                  <td><input type="text" bind:value={c.subject} /></td>
                  <td><input type="text" bind:value={c.class} /></td>
                  <td>{c.students.length}</td>
                  <td>{c.components.length}</td>
                </tr>
              {/each}
            </tbody>
          </table>
        </div>
      {/if}
    {/if}
  </main>
</div>

{#if pasteMulti && doc}
  <PasteMulti classes={doc.classes} current={typeof page === 'number' ? page : 0} onApply={applyMulti} onClose={() => (pasteMulti = false)} />
{/if}

{#if formLinkOpen}
  <SubmitDialog onClose={() => (formLinkOpen = false)} />
{/if}

{#if submitFor}
  <SubmitDialog name={submitFor} size={files.find((f) => f.name === submitFor)?.size ?? 0} onClose={() => (submitFor = null)} />
{/if}

<StarInvite />

{#if fileName && doc && !stopped}
  <div class="save-status" class:dirty class:bad={dirty && invalidCount > 0} title={fileName} role="status">
    <span class="dot-inline" class:dirty class:bad={dirty && invalidCount > 0}></span>
    <span class="ss-file">{fileLabel(doc)}</span>
    <span class="ss-sep">·</span>
    <span>{saving
      ? 'Đang lưu…'
      : dirty && invalidCount
        ? `Chưa lưu: ${invalidCount} ô không hợp lệ`
        : dirty
          ? 'Đang chờ tự lưu…'
          : lastSaved
            ? `Đã tự lưu lúc ${fmtTime(lastSaved, true).split(' ').pop()}`
            : 'Đã lưu'}</span>
  </div>
{/if}

<Dialog />

{#if stopped}
  <div class="stopped">
    <h1>Đã thoát f-mark</h1>
    <p>Có thể đóng tab này. Mở lại ứng dụng khi cần dùng tiếp.</p>
  </div>
{/if}
