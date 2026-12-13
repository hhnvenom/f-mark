// App-wide dialog and toast state.

export const ui = $state({ dialog: null, toast: null });

/**
 * Opens a confirm dialog. Resolves true (or the typed text when `input` is
 * given) on confirm, and null on cancel.
 * opts: { title, message, confirm, alt, danger, input, placeholder, validate(value) → error text }
 * With `alt`, a second choice button is shown that resolves 'alt'.
 */
export function ask(opts) {
  return new Promise((resolve) => {
    ui.dialog?.resolve(null);
    ui.dialog = { ...opts, resolve };
  });
}

let timer;
export function notify(text, error = false) {
  clearTimeout(timer);
  ui.toast = { text, error };
  timer = setTimeout(() => (ui.toast = null), error ? 7000 : 4000);
}
