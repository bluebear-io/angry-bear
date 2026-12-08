// Enabled controls show the pointer across the whole hit target. Disabled controls
// keep not-allowed. Vendored items also set pointer-events-none, so a disabled
// control does not show the pointer.
export const INTERACTIVE_CURSOR_CLASS =
  'cursor-pointer data-disabled:cursor-not-allowed disabled:cursor-not-allowed'
