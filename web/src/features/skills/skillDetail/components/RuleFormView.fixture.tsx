import { RuleFormView } from './RuleFormView'
import type { RuleFormViewProps } from './RuleFormView'

const props: RuleFormViewProps = {
  title: 'Add a rule',
  submitLabel: 'Add rule',
  draft: {
    project: 'github.com/bluebear-io/angry-bear',
    tool: 'Edit',
    path: '**',
    command: '',
    agent: '*',
    destination: 'machine',
  },
  agentOptions: ['*', 'claude', 'cursor'],
  projectOptions: [
    { value: 'github.com/bluebear-io/angry-bear', label: 'angry-bear' },
    { value: 'github.com/bluebear-io/handler', label: 'handler' },
  ],
  canSubmit: true,
  submitting: false,
  errorMessage: undefined,
  onChange: () => {},
  onSubmit: () => {},
  onCancel: () => {},
}

export default {
  Add: <RuleFormView {...props} />,
  Edit: (
    <RuleFormView
      {...props}
      title="Edit rule 0"
      submitLabel="Save rule"
      projectOptions={undefined}
    />
  ),
  Invalid: <RuleFormView {...props} canSubmit={false} draft={{ ...props.draft, path: '' }} />,
  Saving: <RuleFormView {...props} submitting />,
  Failed: <RuleFormView {...props} errorMessage="saving rules: permission denied" />,
}
