import type { ReactNode } from 'react'
import { FixtureRouter } from '@test/fixtureRouter'
import { SkillDetailView } from './SkillDetailView'
import type { SkillPage } from '../types'

const page: SkillPage = {
  name: 'go-coding-standards',
  description: 'Go coding standards for BlueDen repositories.',
  project: 'github.com/bluebear-io/angry-bear',
  projectLabel: 'angry-bear',
  markdown: `# Go coding standards

## Errors

- Wrap every error with context.
- Never ignore an error.

\`\`\`go
if err != nil {
\treturn fmt.Errorf("loading: %w", err)
}
\`\`\`

| Rule | Why |
| --- | --- |
| Wrapped errors | Context in logs |
`,
}

const inRouter = (view: ReactNode) => (
  <FixtureRouter path="/skills/go-coding-standards">{view}</FixtureRouter>
)

export default {
  Project: inRouter(<SkillDetailView name={page.name} page={{ kind: 'ready', data: page }} />),
  Global: inRouter(
    <SkillDetailView
      name={page.name}
      page={{ kind: 'ready', data: { ...page, projectLabel: 'global' } }}
    />
  ),
  NoProject: inRouter(<SkillDetailView name={page.name} page={{ kind: 'ready', data: null }} />),
  Loading: inRouter(<SkillDetailView name={page.name} page={{ kind: 'loading' }} />),
  Error: inRouter(
    <SkillDetailView name={page.name} page={{ kind: 'error', message: 'no such skill' }} />
  ),
}
