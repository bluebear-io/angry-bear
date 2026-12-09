// Field descriptions mirror internal/tui/settings.go.
export const SETTING_DESCRIPTIONS = {
  skillTtlMinutes: 'How long a loaded skill stays valid. 0 = no expiry.',
  stateTtlHours: 'How long session state files are kept before pruning.',
  defaultAgent: 'Default agent scope for new rules: claude, cursor, or * (all).',
} as const
