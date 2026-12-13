<script>
  import FeatureArt from './FeatureArt.svelte';
  import { WEB, CONNECT_SRC, DOWNLOADS } from './lib.js';
  import DownloadButtons from './DownloadButtons.svelte';
  import StarButton from './StarButton.svelte';
  // hasFiles: whether any grade file is uploaded; current: label of the open file, if any.
  let { hasFiles, current, onUpload, onOpenCurrent, onFormLink } = $props();

  const steps = [
    {
      title: 'Mở app',
      text: WEB ? 'Mở trang f-mark trên trình duyệt — không cần cài đặt.' : 'Chạy f-mark — trình duyệt tự mở trang quản lý điểm.',
      icon: '<path d="M5 3l14 9-14 9z" />',
    },
    {
      title: 'Upload file .fg của kỳ',
      text: 'Upload file .fg (hoặc kéo thả) ở trang File điểm. App làm việc trên bản sao, file gốc không bị đụng.',
      icon: '<path d="M12 16V4m0 0-4 4m4-4 4 4" /><path d="M4 16v3a1 1 0 0 0 1 1h14a1 1 0 0 0 1-1v-3" />',
    },
    {
      title: 'Nhập điểm',
      text: 'Gõ trực tiếp vào bảng, dán một cột hoặc cả bảng nhiều cột (L5, Q3, A2…) từ Excel.',
      icon: '<rect x="3" y="4" width="18" height="16" rx="2" /><path d="M3 10h18M9 4v16" />',
    },
    {
      title: 'Tự lưu',
      text: 'Mỗi lần sửa được lưu sau ~1,5 giây và ghi vào Lịch sử phiên bản.',
      icon: '<path d="M5 4h11l3 3v12a1 1 0 0 1-1 1H6a1 1 0 0 1-1-1z" /><path d="M8 4v5h7V4M8 20v-6h8v6" />',
    },
    {
      title: 'Xuất / Nộp',
      text: 'Xuất file .fg để nhập lên hệ thống, hoặc Nộp lên Google Form của bộ môn.',
      icon: '<path d="M4 12 20 4l-4 16-4-7-8-1z" /><path d="m12 13 8-9" />',
    },
  ];

  const features = [
    { art: 'upload', title: 'Upload file .fg', text: 'Kéo thả hoặc chọn file .fg (cả .xml) — app giữ bản sao riêng, file gốc không bị sửa.', icon: '<path d="M12 16V4m0 0-4 4m4-4 4 4" /><path d="M4 16v3a1 1 0 0 0 1 1h14a1 1 0 0 0 1-1v-3" />' },
    { art: 'semesters', title: 'File điểm theo kỳ', text: 'Mỗi kỳ một file; lọc theo học kỳ, nhiều tài khoản giáo viên trong cùng kỳ.', icon: '<path d="M3 7.5A1.5 1.5 0 0 1 4.5 6H9l2 2h8.5A1.5 1.5 0 0 1 21 9.5v8a1.5 1.5 0 0 1-1.5 1.5h-15A1.5 1.5 0 0 1 3 17.5z" />' },
    { art: 'paste', title: 'Dán điểm từ Excel', text: 'Bấm tiêu đề cột để dán một cột, hoặc “Dán nhiều cột” — khớp theo mã SV, thứ tự dòng tuỳ ý.', icon: '<rect x="6" y="4" width="12" height="17" rx="2" /><path d="M9 4h6v3H9zM9 12h6M9 16h4" />' },
    { art: 'search', title: 'Tìm sinh viên', text: 'Tìm theo mã SV hoặc họ tên (gõ không dấu) trong tất cả các lớp của file.', icon: '<circle cx="11" cy="11" r="7" /><path d="m20 20-3.5-3.5" />' },
    { art: 'warn', title: 'Cảnh báo điểm', text: 'Tô vàng ô thiếu điểm khi cả lớp đã có, tô đỏ điểm thành phần dưới 5.', icon: '<path d="M12 3 2 20h20z" /><path d="M12 10v4M12 17h.01" />' },
    { art: 'history', title: 'Lịch sử phiên bản', text: 'Mọi lần lưu, tải lên, thay thế đều có phiên bản; khôi phục bất cứ lúc nào.', icon: '<path d="M3 12a9 9 0 1 0 3-6.7L3 8" /><path d="M3 3v5h5M12 7v5l3 2" />' },
    { art: 'offline', title: WEB ? 'Dữ liệu trên máy bạn' : 'Chạy offline', text: WEB ? 'Mọi xử lý chạy trong trình duyệt; dữ liệu lưu trên máy này. Có bản desktop Windows/macOS dùng chung tệp sao lưu.' : 'Chạy trên máy (Windows/macOS), dữ liệu nằm trong thư mục cạnh app, không gửi đi đâu.', icon: '<rect x="3" y="4" width="18" height="12" rx="2" /><path d="M8 20h8M12 16v4" />' },
  ];
</script>

<div class="page-head">
  <div>
    <h1>Chào mừng đến với f-mark</h1>
    <p>Quản lý và nhập điểm cho file <b>.fg</b> — thay thế Fuge, gọn trong một trang.</p>
  </div>
  <div class="actions">
    <StarButton />
    {#if current}
      <button class="btn" onclick={onOpenCurrent}>Mở {current}</button>
    {/if}
    <button class="btn primary" onclick={onUpload}>
      <svg width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M12 16V4m0 0-4 4m4-4 4 4" /><path d="M4 16v3a1 1 0 0 0 1 1h14a1 1 0 0 0 1-1v-3" /></svg>
      Upload file .fg
    </button>
  </div>
</div>

<section class="card privacy-card" id="privacy">
  <div class="pc-icon">
    <svg width="26" height="26" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round"><path d="M12 3 4 6v6c0 4.5 3.4 8.3 8 9 4.6-.7 8-4.5 8-9V6z" /><path d="m9 12 2 2 4-4" /></svg>
  </div>
  <div class="pc-body">
    <h2>Dữ liệu điểm không rời máy bạn</h2>
    {#if WEB}
      <p>f-mark chạy <b>hoàn toàn trong trình duyệt</b>: đọc file .fg, nhập điểm, lưu lịch sử và xuất file đều diễn ra trên máy này. Dữ liệu nằm trong bộ nhớ của trình duyệt (IndexedDB) trên máy bạn; trang web chỉ là mã chương trình, không có máy chủ nào nhận điểm hay thông tin sinh viên.</p>
    {:else}
      <p>Bản desktop lưu file điểm trong thư mục <b>fmark-data</b> cạnh ứng dụng. Trang chỉ nói chuyện với ứng dụng trên chính máy này (127.0.0.1) — không có máy chủ nào khác nhận điểm hay thông tin sinh viên.</p>
    {/if}
    <div class="pc-policy">
      <span class="pc-label">Chính sách bảo mật nội dung (CSP) của trang:</span>
      <code class="csp-red">{CONNECT_SRC}</code>
      <span class="pc-explain">
        {#if WEB}
          → trình duyệt <b>chặn mọi kết nối mạng</b> do trang tạo ra (fetch, XHR, WebSocket, beacon…). Kể cả khi có lỗi hay mã độc chèn vào, dữ liệu cũng không thể bị gửi đi.
        {:else}
          → trang chỉ được kết nối tới chính ứng dụng trên máy này; mọi địa chỉ khác trên Internet đều bị trình duyệt chặn.
        {/if}
      </span>
    </div>
    <ul class="pc-points">
      <li>Tự kiểm tra: mở DevTools (<kbd>F12</kbd>) › <b>Network</b> trong lúc dùng — {WEB ? 'không có yêu cầu nào gửi dữ liệu đi.' : 'chỉ có yêu cầu tới 127.0.0.1.'}</li>
      <li>Nút <b>Nộp lên Google Form</b> chỉ tải file về và mở form; chính bạn chọn file và bấm Submit.</li>
      <li>Muốn chuyển máy: dùng <b>Sao lưu</b> / <b>Khôi phục sao lưu</b> ở trang File điểm (dùng chung giữa bản web và desktop).</li>
    </ul>
  </div>
</section>

{#if DOWNLOADS}
  <section class="card download-card">
    <div>
      <h2>{WEB ? 'Bản desktop cho Windows & macOS' : 'Cài f-mark trên máy khác'}</h2>
      <p>{WEB
        ? 'Chạy không cần mạng, dữ liệu nằm trong thư mục cạnh ứng dụng. Dùng chung tệp sao lưu với bản web.'
        : 'Tải bản mới nhất cho Windows hoặc macOS. Chuyển dữ liệu bằng Sao lưu / Khôi phục sao lưu.'}</p>
    </div>
    <DownloadButtons />
  </section>
{/if}

<section class="card welcome-flow">
  <h2>Quy trình làm việc</h2>
  <p>Từ lúc mở app đến khi có file để nộp. Bước 3–5 lặp lại bao nhiêu lần cũng được: dữ liệu luôn được lưu, <b>xuất file bất cứ lúc nào</b>.</p>

  <ol class="flow">
    {#each steps as s, i}
      <li class="flow-step" class:loop={i >= 2}>
        <span class="flow-icon">
          <svg width="20" height="20" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round">{@html s.icon}</svg>
          <span class="flow-num">{i + 1}</span>
        </span>
        <span class="flow-title">{s.title}</span>
        <span class="flow-text">{s.text}</span>
      </li>
      {#if i < steps.length - 1}
        <li class="flow-arrow" aria-hidden="true">
          <svg width="22" height="22" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M4 12h15m0 0-5-5m5 5-5 5" /></svg>
        </li>
      {/if}
    {/each}
  </ol>
  <div class="flow-loop" aria-hidden="true">
    <span></span>
    <em>Sửa tiếp → tự lưu → xuất lại, bất cứ lúc nào</em>
  </div>
</section>

<div class="section-label">Tính năng</div>
<div class="feature-grid">
  {#each features as f}
    <div class="feature">
      <div class="feature-art"><FeatureArt kind={f.art} /></div>
      <div class="feature-info">
        <span class="cc-icon">
          <svg width="18" height="18" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round">{@html f.icon}</svg>
        </span>
        <span class="cc-body">
          <span class="cc-title">{f.title}</span>
          <span class="cc-meta">{f.text}</span>
        </span>
      </div>
    </div>
  {/each}
  <button class="feature feature-btn" onclick={onFormLink}>
    <div class="feature-art"><FeatureArt kind="submit" /></div>
    <div class="feature-info">
      <span class="cc-icon">
        <svg width="18" height="18" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round"><path d="M10 14a4 4 0 0 0 5.7 0l3-3a4 4 0 0 0-5.7-5.7l-1 1" /><path d="M14 10a4 4 0 0 0-5.7 0l-3 3a4 4 0 0 0 5.7 5.7l1-1" /></svg>
      </span>
      <span class="cc-body">
        <span class="cc-title">Nộp lên Google Form</span>
        <span class="cc-meta">Một nút: lưu file vào Downloads, mở form của bộ môn với tên đã điền sẵn. Bấm để đặt link nộp điểm.</span>
      </span>
      <svg class="cc-arrow" width="18" height="18" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M7 17 17 7M8 7h9v9" /></svg>
    </div>
  </button>
</div>
