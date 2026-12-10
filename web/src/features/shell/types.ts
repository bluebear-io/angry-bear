export type AgentStatus = 'live' | 'idle' | 'missing'

export type AgentBadge = { agent: string; label: string; status: AgentStatus }
