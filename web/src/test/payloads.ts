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

export const rawJudgeChoices = {
  judge_models: [
    { id: 'claude-opus-5-5', name: 'Opus 5.5' },
    { id: 'claude-sonnet-5-5', name: 'Sonnet 5.5' },
    { id: 'claude-haiku-5-5', name: 'Haiku 5.5' },
    { id: 'claude-fable-5-2', name: 'Fable 5.2' },
  ],
  judge_efforts: ['low', 'medium', 'high', 'xhigh', 'max'],
  judge_defaults: {
    checker_model: 'claude-opus-5-5',
    parent_model: 'claude-opus-5-5',
    effort: 'medium',
  },
}

export const rawSettings = (skillTtl = 30) => ({
  skill_paths: [],
  state_ttl_hours: 24,
  skill_ttl_minutes: skillTtl,
  default_agent: '*',
  ignore_patterns: [],
})
