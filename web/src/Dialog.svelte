<script>
  import { ui } from './ui.svelte.js';

  const d = $derived(ui.dialog);
  let value = $state('');
  let input = $state();
  let submit = $state();

  $effect(() => {
    if (!d) return;
    value = d.input ?? '';
    queueMicrotask(() => {
      if (!input) return submit?.focus();
      input.focus();
      // Select the name without its extension, like a file manager does.
      const dot = value.lastIndexOf('.');
      input.setSelectionRange(0, dot > 0 ? dot : value.length);
    });
  });

  const error = $derived(d?.validate ? d.validate(value) : '');

  function close(result) {
    const dd = ui.dialog;
    ui.dialog = null;
    dd?.resolve(result);
  }
  function confirm() {
    if (error) return;
    close(d.input !== undefined ? value : true);
  }
</script>

<svelte:window onkeydown={(e) => d && e.key === 'Escape' && close(null)} />

{#if d}
  <!-- svelte-ignore a11y_click_events_have_key_events, a11y_no_static_element_interactions -->
  <div class="overlay" onclick={(e) => e.target === e.currentTarget && close(null)}>
    <form class="modal dialog" role="alertdialog" aria-modal="true" aria-label={d.title}
      onsubmit={(e) => { e.preventDefault(); confirm(); }}>
      <div class="modal-head">
        <div>
          <h2>{d.title}</h2>
          {#if d.message}<p>{d.message}</p>{/if}
        </div>
      </div>
      {#if d.input !== undefined}
        <div class="dialog-body">
          <input type="text" bind:this={input} bind:value placeholder={d.placeholder ?? ''} class:invalid-input={error} />
          {#if error}<div class="field-error">{error}</div>{/if}
        </div>
      {/if}
      <div class="modal-foot">
        <span class="hint"></span>
        <button type="button" class="btn" onclick={() => close(null)}>Huỷ</button>
        {#if d.alt}<button type="button" class="btn" onclick={() => close('alt')}>{d.alt}</button>{/if}
        <button type="submit" class="btn" class:primary={!d.danger} class:danger={d.danger} disabled={!!error}
          bind:this={submit}>{d.confirm ?? 'Đồng ý'}</button>
      </div>
    </form>
  </div>
{/if}

{#if ui.toast}
  <div class="toast" class:error={ui.toast.error} role="status"><span class="dot"></span>{ui.toast.text}</div>
{/if}
