// Field descriptions mirror internal/tui/settings.go.
export const SETTING_DESCRIPTIONS = {
  projectRoot: 'Current checkout path. Choose another local copy of this repository to switch.',
  projectRootReadonly: 'Current project root directory.',
  skillTtlMinutes: 'How long a loaded skill stays valid. 0 = no expiry.',
  stateTtlHours: 'How long session state files are kept before pruning.',
  defaultAgent: 'Default agent scope for new rules: claude, cursor, or * (all).',
} as const
