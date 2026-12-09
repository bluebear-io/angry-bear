// Raw server payloads (snake_case), as the console's Go API sends them.

export const rawProject = (key: string, name: string, skipped = false) => ({
  key,
  name,
  roots: [`/work/${name}`],
  last_hook_at: '2026-12-09T10:00:00Z',
  agents: { claude: '2026-12-09T10:00:00Z' },
  skill_count: 1,
  skipped,
})

export const rawSettings = (skillTtl = 30) => ({
  skill_paths: [],
  state_ttl_hours: 24,
  skill_ttl_minutes: skillTtl,
  default_agent: '*',
  ignore_patterns: [],
})
