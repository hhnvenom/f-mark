<script>
  import { DOWNLOADS, IS_MAC } from './lib.js';

  // compact: small buttons for the sidebar.
  let { compact = false } = $props();

  const apple = '<path d="M16.4 12.6c0-2.5 2-3.6 2.1-3.7-1.2-1.7-3-1.9-3.6-2-1.5-.2-3 .9-3.8.9s-2-.9-3.3-.9C6.1 7 4.5 8 3.6 9.6c-1.8 3.1-.5 7.8 1.3 10.3.9 1.2 1.9 2.6 3.2 2.6 1.3-.1 1.8-.8 3.3-.8s2 .8 3.3.8c1.4 0 2.2-1.2 3.1-2.5 1-1.4 1.4-2.8 1.4-2.9-.1 0-2.8-1.1-2.8-4.5zM13.9 5.2c.7-.9 1.2-2 1-3.2-1 .1-2.2.7-2.9 1.6-.6.7-1.2 1.9-1 3 1.1.1 2.2-.6 2.9-1.4z" />';
  const windows = '<path d="M3 5.5 10.4 4.5v7H3zM11.3 4.4 21 3v8.5h-9.7zM3 12.4h7.4v7L3 18.5zM11.3 12.4H21V21l-9.7-1.4z" />';
  const items = $derived(
    DOWNLOADS
      ? [
          { key: 'mac', label: 'macOS', sub: 'Intel & Apple Silicon', href: DOWNLOADS.mac, icon: apple, primary: IS_MAC },
          { key: 'win', label: 'Windows', sub: 'Windows 10/11 · x64', href: DOWNLOADS.win, icon: windows, primary: !IS_MAC },
        ].sort((a, b) => b.primary - a.primary)
      : [],
  );
</script>

{#if DOWNLOADS}
  <div class="dl" class:compact>
    {#each items as it (it.key)}
      <a class="btn dl-btn" class:primary={it.primary && !compact} href={it.href} rel="noopener noreferrer" title={`Tải f-mark cho ${it.label} (bản mới nhất)`}>
        <svg width="16" height="16" viewBox="0 0 24 24" fill="currentColor" aria-hidden="true">{@html it.icon}</svg>
        <span class="dl-text">
          <span>{compact ? it.label : `Tải cho ${it.label}`}</span>
          {#if !compact}<span class="dl-sub">{it.sub}</span>{/if}
        </span>
      </a>
    {/each}
    {#if !compact}
      <a class="dl-all" href={DOWNLOADS.page} rel="noopener noreferrer">Các phiên bản &amp; ghi chú phát hành ↗</a>
    {/if}
  </div>
{/if}
