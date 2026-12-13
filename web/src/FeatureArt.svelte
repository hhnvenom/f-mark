<script>
  // Small looping illustrations for the Welcome page's feature cards.
  // kind: 'semesters' | 'paste' | 'search' | 'warn' | 'history' | 'offline' | 'upload' | 'submit'
  let { kind } = $props();

  const rows = [0, 1, 2, 3, 4];
</script>

<svg class="art" viewBox="0 0 240 120" role="img" aria-hidden="true">
  {#if kind === 'upload'}
    <rect class="zone" x="62" y="54" width="116" height="56" rx="8" />
    <path class="zone-arrow" d="M120 92V74m0 0-6 6m6-6 6 6" />
    <g class="drop">
      <path class="file" d="M108 6h18l8 8v26h-26z" />
      <path class="fold" d="M126 6v8h8" />
      <text x="121" y="32" class="file-label">.fg</text>
    </g>
    <g class="ok">
      <circle cx="120" cy="82" r="11" />
      <path d="m114.5 82 4 4 7-8" />
    </g>
  {:else if kind === 'paste'}
    <!-- Excel sheet -->
    <rect x="10" y="14" width="86" height="92" rx="4" class="sheet" />
    <rect x="10" y="14" width="86" height="13" rx="4" class="xl-head" />
    {#each rows as r}
      <rect x="16" y={33 + r * 14} width="38" height="6" rx="2" class="bar" />
      <rect x="66" y={33 + r * 14} width="18" height="6" rx="2" class="bar fa-strong" />
    {/each}
    <rect class="select" x="12" y="29" width="82" height="72" rx="3" />
    <!-- clipboard travelling -->
    <g class="clip">
      <rect x="0" y="0" width="16" height="20" rx="3" />
      <rect x="4" y="-3" width="8" height="5" rx="1.5" class="clip-top" />
    </g>
    <!-- grade table -->
    <rect x="140" y="14" width="90" height="92" rx="4" class="sheet" />
    <rect x="140" y="14" width="90" height="13" rx="4" class="tbl-head" />
    {#each rows as r}
      <rect x="146" y={33 + r * 14} width="36" height="6" rx="2" class="bar" />
      <rect x="192" y={30 + r * 14} width="30" height="12" rx="3" class="fa-cell" style="animation-delay:{r * 0.12}s" />
      <rect x="199" y={33 + r * 14} width="16" height="6" rx="2" class="cell-val" style="animation-delay:{r * 0.12}s" />
    {/each}
  {:else if kind === 'search'}
    <rect x="30" y="10" width="180" height="20" rx="6" class="box" />
    <circle cx="43" cy="20" r="4.5" class="lens" />
    <path d="m46.5 23.5 3 3" class="lens" />
    <rect x="56" y="17" width="60" height="6" rx="2" class="typed" />
    {#each rows as r}
      <g class:hit={r === 2}>
        <rect x="30" y={40 + r * 15} width="180" height="12" rx="3" class="row" />
        <rect x="36" y={43 + r * 15} width="34" height="6" rx="2" class="bar fa-strong" />
        <rect x="78" y={43 + r * 15} width={r === 2 ? 70 : 52 + r * 6} height="6" rx="2" class="bar" />
        <rect x="176" y={43 + r * 15} width="26" height="6" rx="2" class="bar" />
      </g>
    {/each}
  {:else if kind === 'warn'}
    {#each [0, 1, 2, 3] as r}
      {#each [0, 1, 2, 3, 4, 5] as c}
        {@const missing = (r === 1 && c === 2) || (r === 3 && c === 4)}
        {@const low = (r === 0 && c === 3) || (r === 2 && c === 1) || (r === 2 && c === 3)}
        {@const empty = c === 5}
        <rect x={22 + c * 34} y={14 + r * 24} width="28" height="18" rx="3"
          class="g" class:missing class:low class:fa-empty={empty} style="animation-delay:{(r * 6 + c) * 0.04}s" />
        {#if !missing && !empty}
          <rect x={29 + c * 34} y={20 + r * 24} width="14" height="6" rx="2" class="bar" class:low-txt={low} />
        {/if}
      {/each}
    {/each}
  {:else if kind === 'history'}
    <path d="M20 70H220" class="line" />
    {#each [0, 1, 2, 3] as i}
      <g class="ver" style="animation-delay:{i * 0.35}s">
        <circle cx={40 + i * 54} cy="70" r="7" class:now={i === 3} />
        <rect x={24 + i * 54} y="86" width="32" height="6" rx="2" class="bar" />
        <rect x={28 + i * 54} y="96" width="24" height="5" rx="2" class="bar dim" />
      </g>
    {/each}
    <path class="restore" d="M202 58C190 22 110 22 98 58" />
    <path class="restore-head" d="m92 51 6 8 7-6" />
  {:else if kind === 'offline'}
    <rect x="34" y="12" width="124" height="74" rx="6" class="screen" />
    <path d="M20 94h152l-10 10H30z" class="base" />
    {#each [0, 1, 2] as r}
      <rect x="46" y={26 + r * 16} width="40" height="7" rx="2" class="bar" />
      <rect x="96" y={24 + r * 16} width="22" height="11" rx="2" class="fa-cell static" />
      <rect x="124" y={24 + r * 16} width="22" height="11" rx="2" class="fa-cell static" />
    {/each}
    <circle class="pulse" cx="135" cy="62" r="3" />
    <g class="nocloud">
      <path d="M214 50a9 9 0 0 0-17-3 8 8 0 0 0-1 16h19a7 7 0 0 0-1-13z" />
      <path d="M192 36l30 30" />
    </g>
  {:else if kind === 'semesters'}
    {#each ['Summer 2026', 'Fall 2026', 'Spring 2027'] as s, i}
      <g>
        <path d={`M${18 + i * 72} 34h22l6 -7h30a4 4 0 0 1 4 4v58a4 4 0 0 1-4 4H${22 + i * 72}a4 4 0 0 1-4-4z`} class="folder" />
        <text x={50 + i * 72} y="66" class="sem">{s}</text>
        <rect x={34 + i * 72} y="74" width="32" height="5" rx="2" class="bar dim" />
      </g>
    {/each}
    <rect class="focus" x="14" y="22" width="72" height="78" rx="7" />
  {:else if kind === 'submit'}
    <rect x="12" y="20" width="70" height="80" rx="5" class="sheet" />
    {#each [0, 1, 2, 3] as r}
      <rect x="20" y={32 + r * 16} width="28" height="6" rx="2" class="bar" />
      <rect x="56" y={30 + r * 16} width="18" height="10" rx="2" class="fa-cell static" />
    {/each}
    <g class="fly">
      <path class="file" d="M0 0h16l7 7v23H0z" />
      <text x="11.5" y="22" class="file-label small">.fg</text>
    </g>
    <rect x="158" y="14" width="72" height="92" rx="6" class="fa-form" />
    <rect x="158" y="14" width="72" height="10" rx="5" class="form-head" />
    <rect x="166" y="34" width="44" height="6" rx="2" class="bar" />
    <rect x="166" y="46" width="56" height="10" rx="3" class="box" />
    <rect x="166" y="64" width="56" height="18" rx="3" class="drop-target" />
    <rect x="190" y="88" width="32" height="11" rx="3" class="send" />
  {/if}
</svg>

<style>
  .art { width: 100%; height: 100%; display: block; overflow: visible; }
  text { font-family: inherit; }

  .bar { fill: #4a4a4a; }
  .bar.fa-strong { fill: #6a6a6a; }
  .bar.dim { fill: #353535; }
  .sheet { fill: #202020; stroke: #3a3a3a; }
  .xl-head { fill: #2f6b45; }
  .tbl-head { fill: #2c2c2c; }
  .box { fill: #1c1c1c; stroke: #444; }
  .file { fill: #2c2c2c; stroke: #9a9a9a; stroke-width: 1.4; }
  .fold { fill: none; stroke: #9a9a9a; stroke-width: 1.4; }
  .file-label { fill: #cfd6ff; font-size: 9px; font-weight: 700; text-anchor: middle; }
  .file-label.small { font-size: 7px; }

  /* upload */
  .zone { fill: #1d1d1d; stroke: #555; stroke-width: 1.6; stroke-dasharray: 6 5; animation: zone 3.2s infinite; }
  .zone-arrow { fill: none; stroke: #666; stroke-width: 2; stroke-linecap: round; stroke-linejoin: round; animation: fadeOut 3.2s infinite; }
  .drop { animation: drop 3.2s infinite cubic-bezier(.5, 0, .3, 1); }
  .ok circle { fill: #1f3a2b; stroke: #4caf7d; stroke-width: 1.6; }
  .ok path { fill: none; stroke: #7fd3a2; stroke-width: 2.2; stroke-linecap: round; stroke-linejoin: round; }
  .ok { opacity: 0; animation: ok 3.2s infinite; transform-box: fill-box; transform-origin: center; }
  @keyframes drop {
    0% { transform: translateY(-20px); opacity: 0; }
    15% { transform: translateY(0); opacity: 1; }
    30% { transform: translateY(0); opacity: 1; }
    55% { transform: translateY(52px) scale(.9); opacity: 1; }
    62%, 100% { transform: translateY(52px) scale(.9); opacity: 0; }
  }
  @keyframes zone {
    0%, 50% { stroke: #555; fill: #1d1d1d; }
    60%, 88% { stroke: #4caf7d; fill: #1c2a22; }
    100% { stroke: #555; fill: #1d1d1d; }
  }
  @keyframes fadeOut { 0%, 50% { opacity: 1; } 58%, 92% { opacity: 0; } 100% { opacity: 1; } }
  @keyframes ok { 0%, 58% { opacity: 0; transform: scale(.6); } 66%, 88% { opacity: 1; transform: scale(1); } 100% { opacity: 0; } }

  /* paste */
  .select { fill: rgba(91, 110, 225, .12); stroke: #5b6ee1; stroke-width: 1.4; stroke-dasharray: 4 3; animation: select 3.6s infinite; }
  .clip rect { fill: #2b3462; stroke: #8796ff; stroke-width: 1.2; }
  .clip .clip-top { fill: #5b6ee1; }
  .clip { animation: clip 3.6s infinite ease-in-out; }
  .fa-cell { fill: #232323; stroke: #3a3a3a; animation: cell 3.6s infinite; }
  .fa-cell.static { animation: none; }
  .cell-val { fill: #cfd6ff; opacity: 0; animation: cellVal 3.6s infinite; }
  @keyframes select { 0% { opacity: 0; } 8%, 40% { opacity: 1; } 50%, 100% { opacity: 0; } }
  @keyframes clip {
    0%, 18% { transform: translate(52px, 44px); opacity: 0; }
    25% { transform: translate(52px, 44px); opacity: 1; }
    45% { transform: translate(168px, 44px); opacity: 1; }
    52%, 100% { transform: translate(168px, 44px); opacity: 0; }
  }
  @keyframes cell {
    0%, 48% { fill: #232323; stroke: #3a3a3a; }
    55%, 85% { fill: rgba(91, 110, 225, .22); stroke: #5b6ee1; }
    100% { fill: #232323; stroke: #3a3a3a; }
  }
  @keyframes cellVal { 0%, 50% { opacity: 0; } 57%, 88% { opacity: 1; } 100% { opacity: 0; } }

  /* search */
  .lens { fill: none; stroke: #8a8a8a; stroke-width: 1.6; stroke-linecap: round; }
  .typed { fill: #8796ff; transform-box: fill-box; transform-origin: left; animation: type 3.4s infinite steps(8); }
  .row { fill: transparent; }
  .hit .row { animation: hit 3.4s infinite; }
  g:not(.hit) > .row ~ .bar { animation: dimOthers 3.4s infinite; }
  @keyframes type { 0% { transform: scaleX(0); } 35%, 100% { transform: scaleX(1); } }
  @keyframes hit { 0%, 38% { fill: transparent; } 46%, 90% { fill: rgba(91, 110, 225, .25); } 100% { fill: transparent; } }
  @keyframes dimOthers { 0%, 38% { opacity: 1; } 46%, 90% { opacity: .35; } 100% { opacity: 1; } }

  /* warnings */
  .g { fill: #232323; stroke: #333; }
  .g.fa-empty { fill: #1e1e1e; stroke: #2c2c2c; stroke-dasharray: 3 3; }
  .g.missing { animation: missing 2.8s infinite; }
  .g.low { animation: low 2.8s infinite; }
  .low-txt { fill: #ff9b93; }
  @keyframes missing { 0%, 30% { fill: #232323; stroke: #333; } 45%, 85% { fill: rgba(232, 168, 56, .22); stroke: #e0a43a; } 100% { fill: #232323; stroke: #333; } }
  @keyframes low { 0%, 15% { fill: #232323; stroke: #333; } 30%, 85% { fill: rgba(229, 83, 75, .25); stroke: #e5534b; } 100% { fill: #232323; stroke: #333; } }

  /* history */
  .line { stroke: #3a3a3a; stroke-width: 2; }
  .ver { opacity: 0; animation: ver 4s infinite; }
  .ver circle { fill: #2c2c2c; stroke: #8a8a8a; stroke-width: 1.6; }
  .ver circle.now { fill: #2b3462; stroke: #8796ff; }
  .restore { fill: none; stroke: #4caf7d; stroke-width: 1.8; stroke-dasharray: 140; stroke-dashoffset: 140; animation: draw 4s infinite; }
  .restore-head { fill: none; stroke: #4caf7d; stroke-width: 1.8; stroke-linecap: round; stroke-linejoin: round; opacity: 0; animation: head 4s infinite; }
  @keyframes ver { 0% { opacity: 0; transform: translateY(4px); } 10%, 92% { opacity: 1; transform: none; } 100% { opacity: 0; } }
  @keyframes draw { 0%, 45% { stroke-dashoffset: 140; } 70%, 92% { stroke-dashoffset: 0; } 100% { stroke-dashoffset: 140; opacity: 0; } }
  @keyframes head { 0%, 66% { opacity: 0; } 72%, 92% { opacity: 1; } 100% { opacity: 0; } }

  /* offline */
  .screen { fill: #1d1d1d; stroke: #555; stroke-width: 1.4; }
  .base { fill: #2a2a2a; stroke: #555; stroke-width: 1.2; }
  .pulse { fill: #4caf7d; animation: pulse 2.4s infinite; transform-box: fill-box; transform-origin: center; }
  .nocloud path { fill: none; stroke: #6a6a6a; stroke-width: 1.6; stroke-linecap: round; }
  @keyframes pulse { 0% { transform: scale(1); opacity: 1; } 70% { transform: scale(3.2); opacity: 0; } 100% { opacity: 0; } }

  /* semesters */
  .folder { fill: #242424; stroke: #4a4a4a; stroke-width: 1.3; }
  .sem { fill: #bdbdbd; font-size: 9.5px; font-weight: 600; text-anchor: middle; }
  .focus { fill: none; stroke: #8796ff; stroke-width: 1.8; animation: focus 4.5s infinite ease-in-out; }
  @keyframes focus {
    0%, 25% { transform: translateX(0); }
    33%, 58% { transform: translateX(72px); }
    66%, 92% { transform: translateX(144px); }
    100% { transform: translateX(0); }
  }

  /* submit */
  .fly { animation: fly 3.4s infinite ease-in-out; }
  .fa-form { fill: #202020; stroke: #3a3a3a; }
  .form-head { fill: #5a3ea8; }
  .drop-target { fill: #1c1c1c; stroke: #555; stroke-dasharray: 4 3; animation: target 3.4s infinite; }
  .send { fill: #5b6ee1; animation: send 3.4s infinite; }
  @keyframes fly {
    0%, 10% { transform: translate(36px, 46px); opacity: 0; }
    18% { transform: translate(36px, 46px); opacity: 1; }
    48% { transform: translate(183px, 60px); opacity: 1; }
    55%, 100% { transform: translate(183px, 60px); opacity: 0; }
  }
  @keyframes target { 0%, 46% { stroke: #555; fill: #1c1c1c; } 54%, 90% { stroke: #4caf7d; fill: #1c2a22; } 100% { stroke: #555; } }
  @keyframes send { 0%, 60% { opacity: .45; } 70%, 90% { opacity: 1; } 100% { opacity: .45; } }

  /* elements animated with transforms need their own box */
  .drop, .clip, .fly, .focus, .ver { transform-box: view-box; }

  @media (prefers-reduced-motion: reduce) {
    * { animation: none !important; }
    .ok, .ver, .restore-head, .cell-val { opacity: 1 !important; }
    .restore { stroke-dashoffset: 0 !important; }
  }
</style>
