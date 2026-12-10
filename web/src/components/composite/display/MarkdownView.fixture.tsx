import { MarkdownView } from './MarkdownView'

const SKILL = `# Go coding standards

Write Go the way the rest of the repo does.

## Errors

- Wrap every error with context: \`fmt.Errorf("loading: %w", err)\`.
- Never ignore an error.
  - Not even in tests.

\`\`\`go
func load(path string) ([]byte, error) {
\tdata, err := os.ReadFile(path)
\tif err != nil {
\t\treturn nil, fmt.Errorf("reading %s: %w", path, err)
\t}
\treturn data, nil
}
\`\`\`

| Rule | Why |
| --- | --- |
| No if-init shorthand | Easier to read |
| Wrapped errors | Context in logs |

> Comments only for non-obvious facts.

- [x] Done item
- [ ] Open item

<script>alert('never rendered')</script>
`

export default {
  Skill: <MarkdownView markdown={SKILL} />,
  Empty: <MarkdownView markdown="" />,
}
