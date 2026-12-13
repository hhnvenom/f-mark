<script>
  import { REPO_URL } from './lib.js';
  // compact: small full-width variant for the sidebar.
  let { compact = false } = $props();
</script>

{#if REPO_URL}
  <a class="btn star-btn" class:compact href={REPO_URL} target="_blank" rel="noopener noreferrer"
     title="Mở trang GitHub của f-mark để bấm Star — cảm ơn bạn!">
    <svg class="star-ic" width="15" height="15" viewBox="0 0 24 24" fill="currentColor" aria-hidden="true"><path d="M12 2.8l2.8 5.8 6.3.9-4.6 4.4 1.1 6.3L12 17.2l-5.6 3 1.1-6.3L2.9 9.5l6.3-.9z" /></svg>
    {compact ? 'Star f-mark trên GitHub' : 'Star trên GitHub'}
  </a>
{/if}
