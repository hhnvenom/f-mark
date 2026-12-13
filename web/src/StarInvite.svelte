<script>
  import { onMount } from 'svelte';
  import { fly } from 'svelte/transition';
  import { backOut } from 'svelte/easing';
  import { REPO_URL } from './lib.js';

  // Now and then, invite the user to star the repo on GitHub.
  // Shown only after a few visits and a while into a session, then it snoozes;
  // once the user stars (or says "don't show again") it never comes back.
  // Everything is kept in localStorage: the app sends nothing anywhere.
  const KEY = 'fmark:star';
  const DAY = 86400000;
  const MIN_VISITS = 3; // not on the first visits: let people try the app first
  const DELAY = 90_000; // how long into a session before inviting
  const SNOOZE = 7 * DAY; // closed or ignored
  const LATER = 14 * DAY; // "Để sau"

  let open = $state(false);
  let bursting = $state(false);
  const reduce = typeof matchMedia !== 'undefined' && matchMedia('(prefers-reduced-motion: reduce)').matches;

  function load() {
    try {
      return { visits: 0, next: 0, done: false, ...JSON.parse(localStorage.getItem(KEY) || '{}') };
    } catch {
      return { visits: 0, next: 0, done: false };
    }
  }
  function save(s) {
    try { localStorage.setItem(KEY, JSON.stringify(s)); } catch { /* private mode: just don't remember */ }
  }

  function show() {
    if (document.querySelector('.overlay')) {
      timer = setTimeout(show, 30_000); // don't interrupt a dialog; try again shortly
      return;
    }
    const s = load();
    save({ ...s, next: Date.now() + SNOOZE });
    open = true;
  }

  let timer;
  onMount(() => {
    if (!REPO_URL) return;
    const s = load();
    s.visits += 1;
    save(s);
    const force = location.hash === '#star';
    if (!force && (s.done || s.visits < MIN_VISITS || Date.now() < s.next)) return;
    timer = setTimeout(show, force ? 400 : DELAY);
    return () => clearTimeout(timer);
  });

  function later() {
    save({ ...load(), next: Date.now() + LATER });
    open = false;
  }
  function never() {
    save({ ...load(), done: true });
    open = false;
  }
  function star() {
    save({ ...load(), done: true });
    bursting = true;
    setTimeout(() => (open = false), reduce ? 0 : 900);
  }

  // Sparkles that orbit the big star, and the burst of little stars on click.
  const sparkles = [0, 1, 2, 3, 4, 5];
  const burst = Array.from({ length: 14 }, (_, i) => ({
    a: (i / 14) * 360 + (i % 2) * 12,
    d: 46 + (i % 3) * 16,
    s: 0.5 + (i % 4) * 0.18,
  }));
</script>

{#if open}
  <div
    class="si"
    class:reduce
    role="dialog"
    aria-labelledby="si-title"
    transition:fly={{ y: 40, duration: reduce ? 0 : 520, easing: backOut }}
  >
    <div class="si-glow" aria-hidden="true"></div>
    <button class="si-x" onclick={later} aria-label="Đóng">×</button>

    <div class="si-art" class:bursting aria-hidden="true">
      <div class="si-ring"></div>
      {#each sparkles as i}
        <span class="si-spark" style={`--i:${i}`}></span>
      {/each}
      <svg class="si-star" viewBox="0 0 24 24" width="46" height="46">
        <defs>
          <linearGradient id="si-gold" x1="0" y1="0" x2="1" y2="1">
            <stop offset="0" stop-color="#ffe58a" />
            <stop offset=".55" stop-color="#f5b82e" />
            <stop offset="1" stop-color="#e08a12" />
          </linearGradient>
        </defs>
        <path d="M12 2.8l2.8 5.8 6.3.9-4.6 4.4 1.1 6.3L12 17.2l-5.6 3 1.1-6.3L2.9 9.5l6.3-.9z" fill="url(#si-gold)" stroke="#fff3c4" stroke-width=".6" stroke-linejoin="round" />
        <path class="si-shine" d="M8.3 8.6l1.4-.2.9-1.9" fill="none" stroke="#fffbe8" stroke-width="1.1" stroke-linecap="round" />
      </svg>
      {#if bursting}
        {#each burst as b}
          <svg class="si-bit" style={`--a:${b.a}deg;--d:${b.d}px;--s:${b.s}`} viewBox="0 0 24 24" width="12" height="12">
            <path d="M12 2.8l2.8 5.8 6.3.9-4.6 4.4 1.1 6.3L12 17.2l-5.6 3 1.1-6.3L2.9 9.5l6.3-.9z" fill="#f5c542" />
          </svg>
        {/each}
      {/if}
    </div>

    <div class="si-body">
      <h3 id="si-title">{bursting ? 'Cảm ơn bạn rất nhiều!' : 'f-mark có giúp bạn đỡ vất vả?'}</h3>
      <p>
        {bursting
          ? 'Mỗi ngôi sao giúp f-mark đến được với nhiều thầy cô hơn.'
          : 'Tặng f-mark một ngôi sao trên GitHub nhé — chỉ mất một giây, và là động lực lớn để dự án tiếp tục miễn phí.'}
      </p>
      {#if !bursting}
        <div class="si-actions">
          <a class="btn si-go" href={REPO_URL} target="_blank" rel="noopener noreferrer" onclick={star}>
            <svg width="15" height="15" viewBox="0 0 24 24" fill="currentColor" aria-hidden="true"><path d="M12 2.8l2.8 5.8 6.3.9-4.6 4.4 1.1 6.3L12 17.2l-5.6 3 1.1-6.3L2.9 9.5l6.3-.9z" /></svg>
            Star trên GitHub
          </a>
          <button class="btn si-later" onclick={later}>Để sau</button>
        </div>
        <button class="si-never" onclick={never}>Không hiện lại</button>
      {/if}
    </div>
  </div>
{/if}

<style>
  .si {
    position: fixed; right: 24px; bottom: 64px; z-index: 40;
    width: 360px; max-width: calc(100vw - 32px);
    display: flex; gap: 16px; padding: 18px 18px 14px;
    border-radius: 14px; overflow: hidden; isolation: isolate;
    background: linear-gradient(160deg, #2b2a24 0%, #252525 45%, #232323 100%);
    border: 1px solid #4a4230;
    box-shadow: 0 18px 48px rgba(0, 0, 0, .5), 0 0 0 1px rgba(245, 184, 46, .06);
  }
  /* slow golden sheen sweeping across the card */
  .si-glow {
    position: absolute; inset: -40%; z-index: -1; pointer-events: none;
    background: conic-gradient(from 0deg, transparent 0 70%, rgba(245, 184, 46, .16) 80%, transparent 90%);
    animation: si-spin 7s linear infinite;
  }
  .si-x {
    position: absolute; top: 6px; right: 8px; width: 26px; height: 26px;
    border: 0; border-radius: 6px; background: none; color: var(--dim);
    font-size: 19px; line-height: 1; cursor: pointer;
  }
  .si-x:hover { background: #333; color: var(--text); }

  .si-art { position: relative; flex: none; width: 72px; height: 72px; display: grid; place-items: center; margin-top: 2px; }
  .si-ring {
    position: absolute; inset: 6px; border-radius: 50%;
    background: radial-gradient(circle, rgba(245, 184, 46, .28) 0%, rgba(245, 184, 46, 0) 68%);
    animation: si-pulse 2.4s ease-in-out infinite;
  }
  .si-star {
    position: relative; filter: drop-shadow(0 0 10px rgba(245, 184, 46, .55));
    animation: si-pop .8s cubic-bezier(.34, 1.56, .64, 1) .15s both, si-float 3.2s ease-in-out 1s infinite;
  }
  .si-shine { stroke-dasharray: 6; stroke-dashoffset: 6; animation: si-shine 3.2s ease-in-out 1.2s infinite; }
  .si-spark {
    position: absolute; left: 50%; top: 50%; width: 5px; height: 5px; margin: -2.5px;
    border-radius: 50%; background: #ffe28a; box-shadow: 0 0 6px #f5b82e;
    transform: rotate(calc(var(--i) * 60deg)) translateX(33px);
    animation: si-orbit 6s linear infinite, si-twinkle 1.6s ease-in-out infinite;
    animation-delay: 0s, calc(var(--i) * -.27s);
  }
  .si-spark:nth-child(odd) { width: 3px; height: 3px; margin: -1.5px; }
  .si-bit {
    position: absolute; left: 50%; top: 50%; margin: -6px;
    animation: si-burst .85s cubic-bezier(.15, .8, .3, 1) forwards;
  }
  .bursting .si-star { animation: si-thanks .7s cubic-bezier(.34, 1.56, .64, 1); }

  .si-body { min-width: 0; }
  .si-body h3 { margin: 2px 22px 6px 0; font-size: 15px; font-weight: 600; color: #fff3d1; }
  .si-body p { margin: 0 0 12px; font-size: 13px; line-height: 1.5; color: #cfcfcf; }
  .si-actions { display: flex; gap: 8px; align-items: center; }
  .si-go {
    text-decoration: none; gap: 7px; font-weight: 600; color: #2a1d00;
    background: linear-gradient(180deg, #ffd766, #f0ac22); border-color: #c98a12;
    box-shadow: 0 2px 10px rgba(245, 184, 46, .3);
    position: relative; overflow: hidden;
  }
  .si-go:hover { background: linear-gradient(180deg, #ffe07f, #f5b52f); }
  .si-go::after { /* glint across the button */
    content: ''; position: absolute; top: 0; bottom: 0; width: 40%; left: -60%;
    background: linear-gradient(100deg, transparent, rgba(255, 255, 255, .55), transparent);
    animation: si-glint 3.5s ease-in-out 1.5s infinite;
  }
  .si-go:hover svg { animation: si-wiggle .5s ease-in-out; }
  .si-later { font-size: 13px; }
  .si-never {
    margin-top: 8px; padding: 0; border: 0; background: none; cursor: pointer;
    font-size: 12px; color: var(--dim); text-decoration: underline; text-underline-offset: 2px;
  }
  .si-never:hover { color: var(--muted); }

  @keyframes si-spin { to { transform: rotate(360deg); } }
  @keyframes si-pulse { 0%, 100% { transform: scale(.85); opacity: .7; } 50% { transform: scale(1.12); opacity: 1; } }
  @keyframes si-pop { 0% { transform: scale(0) rotate(-140deg); } 100% { transform: scale(1) rotate(0); } }
  @keyframes si-float { 0%, 100% { transform: translateY(0) rotate(0); } 50% { transform: translateY(-4px) rotate(6deg); } }
  @keyframes si-shine { 0%, 60% { stroke-dashoffset: 6; opacity: 0; } 70% { opacity: 1; } 85%, 100% { stroke-dashoffset: -6; opacity: 0; } }
  @keyframes si-orbit { from { rotate: 0deg; } to { rotate: 360deg; } }
  @keyframes si-twinkle { 0%, 100% { opacity: .25; scale: .6; } 50% { opacity: 1; scale: 1.2; } }
  @keyframes si-burst {
    0% { transform: rotate(var(--a)) translateX(0) scale(0); opacity: 1; }
    70% { opacity: 1; }
    100% { transform: rotate(var(--a)) translateX(var(--d)) scale(var(--s)) rotate(180deg); opacity: 0; }
  }
  @keyframes si-thanks { 0% { transform: scale(1); } 40% { transform: scale(1.45) rotate(20deg); } 100% { transform: scale(1) rotate(0); } }
  @keyframes si-glint { 0%, 70% { left: -60%; } 100% { left: 130%; } }
  @keyframes si-wiggle { 0%, 100% { transform: rotate(0); } 25% { transform: rotate(-18deg) scale(1.15); } 75% { transform: rotate(14deg) scale(1.15); } }

  .reduce *, .reduce *::after, .reduce { animation: none !important; }
  @media (max-width: 860px) {
    .si { left: 12px; right: 12px; bottom: 62px; width: auto; max-width: none; }
  }
</style>
