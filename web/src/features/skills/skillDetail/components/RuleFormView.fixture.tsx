import { RuleFormView } from './RuleFormView'
import type { RuleFormViewProps } from './RuleFormView'

const props: RuleFormViewProps = {
  title: 'Add a rule',
  submitLabel: 'Add rule',
  draft: { tool: 'Edit', path: '**', command: '', agent: '*', destination: 'machine' },
  agentOptions: ['*', 'claude', 'cursor'],
  canSubmit: true,
  submitting: false,
  errorMessage: undefined,
  onChange: () => {},
  onSubmit: () => {},
  onCancel: () => {},
}

export default {
  Add: <RuleFormView {...props} />,
  Invalid: <RuleFormView {...props} canSubmit={false} draft={{ ...props.draft, path: '' }} />,
  Saving: <RuleFormView {...props} submitting />,
  Failed: <RuleFormView {...props} errorMessage="saving rules: permission denied" />,
}
