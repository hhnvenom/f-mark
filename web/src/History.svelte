<script>
  import { api, enc, fmtTime, fmtAgo, fmtSize, download } from './lib.js';
  import { ask, notify } from './ui.svelte.js';

  // refresh: bump to reload after the file is saved elsewhere in the app.
  let { fileName, dirty, refresh, onRestored } = $props();

  let versions = $state([]);
  let loading = $state(true);
  let error = $state('');

  const byId = $derived(new Map(versions.map((v) => [v.id, v])));
  const hasCurrent = $derived(versions.some((v) => v.current));

  const REASONS = {
    initial: 'Bản đầu tiên',
    original: 'Bản gốc (từ tệp .bak)',
    external: 'Thay đổi ngoài ứng dụng',
    untracked: 'Chỉnh sửa trước khi có lịch sử',
    upload: 'Tải lên',
    replace: 'Tải lên thay thế',
    save: 'Lưu chỉnh sửa',
    restore: 'Khôi phục',
    manual: 'Mốc thủ công',
    autosave: 'Tự lưu',
  };

  function describe(v) {
    if (v.reason === 'restore') {
      const src = byId.get(v.from);
      return src ? `Khôi phục từ bản ${fmtTime(src.time, true)}` : 'Khôi phục từ một phiên bản cũ';
    }
    return REASONS[v.reason] ?? v.reason;
  }

  function changes(v) {
    if (!v.changes) return '';
    const parts = [];
    if (v.changes.grades) parts.push(`${v.changes.grades} điểm thay đổi`);
    if (v.changes.students) parts.push(`${v.changes.students} sinh viên thêm/bớt`);
    return parts.join(' · ') || 'Không đổi điểm';
  }

  async function load() {
    loading = true;
    error = '';
    try {
      versions = await api(`/api/files/${enc(fileName)}/versions`);
    } catch (e) {
      error = e.message;
    } finally {
      loading = false;
    }
  }

  $effect(() => {
    refresh;
    fileName;
    load();
  });

  async function restore(v) {
    const ok = await ask({
      title: `Khôi phục bản ${fmtTime(v.time, true)}?`,
      message: `Nội dung tệp sẽ trở về phiên bản này. Bản hiện tại vẫn nằm trong lịch sử nên có thể quay lại bất cứ lúc nào.${dirty ? ' Các chỉnh sửa chưa lưu sẽ bị bỏ.' : ''}`,
      confirm: 'Khôi phục',
    });
    if (!ok) return;
    try {
      await api(`/api/files/${enc(fileName)}/versions/${v.id}/restore`, { method: 'POST' });
      notify(`Đã khôi phục bản ${fmtTime(v.time)}`);
      await onRestored();
      await load();
    } catch (e) {
      notify(e.message, true);
    }
  }

  async function checkpoint() {
    try {
      await api(`/api/files/${enc(fileName)}/versions`, { method: 'POST' });
      notify('Đã ghi lại bản hiện tại vào lịch sử');
      await load();
    } catch (e) {
      notify(e.message, true);
    }
  }
</script>

<div class="page-head">
  <div>
    <h1>Lịch sử phiên bản</h1>
    <p>Mỗi lần lưu, tải lên hoặc khôi phục đều tạo một phiên bản của <b>{fileName}</b>. Có thể tải xuống hoặc khôi phục bất kỳ bản nào.</p>
  </div>
  <div class="actions">
    {#if !loading && !error && !hasCurrent}
      <button class="btn" onclick={checkpoint}>Ghi lại bản hiện tại</button>
    {/if}
  </div>
</div>

{#if dirty}
  <div class="notice">Có chỉnh sửa chưa lưu — chúng chưa nằm trong lịch sử. Bấm “Lưu thay đổi” để tạo phiên bản mới.</div>
{/if}

{#if error}
  <div class="notice">Không tải được lịch sử: {error}</div>
{:else if loading && !versions.length}
  <div class="empty">Đang tải…</div>
{:else if !versions.length}
  <div class="empty">Chưa có phiên bản nào.</div>
{:else}
  {#if !hasCurrent}
    <div class="notice">Tệp trên đĩa đã bị thay đổi ngoài ứng dụng và chưa có trong lịch sử. Nó sẽ được tự ghi lại ở lần lưu tiếp theo, hoặc bấm “Ghi lại bản hiện tại”.</div>
  {/if}
  <div class="summary"><span class="pill">{versions.length} phiên bản</span></div>
  <table class="list">
    <thead><tr><th>Thời điểm</th><th>Nội dung</th><th>Dữ liệu</th><th></th></tr></thead>
    <tbody>
      {#each versions as v (v.id)}
        <tr>
          <td>
            <div class="strong">{fmtTime(v.time, true)}</div>
            <div class="sub">{fmtAgo(v.time)}</div>
            {#if v.current}<div class="tags"><span class="badge current">Hiện tại</span></div>{/if}
          </td>
          <td>
            {describe(v)}
            <div class="sub">{changes(v)}</div>
          </td>
          <td>
            {v.semester || '—'}
            <div class="sub">{v.classes} lớp · {v.students} sinh viên · {fmtSize(v.size)}</div>
          </td>
          <td class="row-actions">
            <button class="btn ghost icon" title="Tải xuống phiên bản này" aria-label="Tải xuống phiên bản này"
              onclick={() => download(`/api/files/${enc(fileName)}/versions/${v.id}/download`, fileName).catch((e) => notify(e.message, true))}>
              <svg width="18" height="18" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M12 4v11m0 0-4-4m4 4 4-4M5 19h14" /></svg>
            </button>
            {#if !v.current}
              <button class="btn" onclick={() => restore(v)}>Khôi phục</button>
            {/if}
          </td>
        </tr>
      {/each}
    </tbody>
  </table>
{/if}
