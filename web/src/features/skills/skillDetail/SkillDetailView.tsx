import { Link } from '@tanstack/react-router'
import { Badge } from '@components/base/Badge'
import { Button } from '@components/base/Button'
import { Text } from '@components/base/Text'
import { ConfirmBarView } from '@components/composite/controls/actions/ConfirmBarView'
import { PageHeaderView } from '@components/composite/display/PageHeaderView'
import { QueryStateView } from '@components/composite/display/QueryStateView'
import { StateMessageView } from '@components/composite/display/StateMessageView'
import { RuleFormView } from './components/RuleFormView'
import { RulesTableView } from './components/RulesTableView'
import type { Rule } from '@api/apiTypes'
import type { QueryState } from '@shared/utils/queryState'
import type { RuleDraft, RuleEditorState, SkillDetail } from '../types'

export type SkillDetailViewProps = {
  name: string
  // Ready with null means no such skill.
  detail: QueryState<SkillDetail | null>
  editor: RuleEditorState
  agentOptions: string[]
  canSubmit: boolean
  submitting: boolean
  formError: string | undefined
  deletion: Rule | null
  deleteError: string | undefined
  onAdd: () => void
  onEdit: (rule: Rule) => void
  onDraftChange: (patch: Partial<RuleDraft>) => void
  onSubmit: () => void
  onEditorCancel: () => void
  onDelete: (rule: Rule) => void
  onDeleteConfirm: () => void
  onDeleteCancel: () => void
}

export const SkillDetailView = ({
  name,
  detail,
  editor,
  agentOptions,
  canSubmit,
  submitting,
  formError,
  deletion,
  deleteError,
  onAdd,
  onEdit,
  onDraftChange,
  onSubmit,
  onEditorCancel,
  onDelete,
  onDeleteConfirm,
  onDeleteCancel,
}: SkillDetailViewProps) => {
  const renderLoadedBy = (agents: string[]) =>
    agents.length === 0 ? (
      <Text variant="caption">Not loaded in any session.</Text>
    ) : (
      <div className="flex flex-wrap items-center gap-2">
        <Text variant="caption">Loaded by</Text>
        {agents.map((agent) => (
          <Badge key={agent} variant="secondary">
            {agent}
          </Badge>
        ))}
      </div>
    )

  const renderEditor = () => {
    switch (editor.mode) {
      case 'closed':
        return null
      case 'add':
      case 'edit':
        return (
          <RuleFormView
            title={editor.mode === 'add' ? 'Add a rule' : `Edit rule ${editor.index}`}
            submitLabel={editor.mode === 'add' ? 'Add rule' : 'Save rule'}
            draft={editor.draft}
            agentOptions={agentOptions}
            canSubmit={canSubmit}
            submitting={submitting}
            errorMessage={formError}
            onChange={onDraftChange}
            onSubmit={onSubmit}
            onCancel={onEditorCancel}
          />
        )
      default: {
        const exhaustive: never = editor
        return exhaustive
      }
    }
  }

  const renderRules = (rules: Rule[]) =>
    rules.length === 0 ? (
      <StateMessageView
        kind="empty"
        message="No rules configured. Add one to enforce this skill."
      />
    ) : (
      <RulesTableView rules={rules} onEdit={onEdit} onDelete={onDelete} />
    )

  const renderDetail = (data: SkillDetail | null) => {
    if (data === null) return null
    return (
      <div className="flex flex-col gap-4">
        <PageHeaderView
          title={data.skill.name}
          description={data.skill.description}
          actions={
            <Button onClick={onAdd} disabled={editor.mode === 'add'}>
              Add rule
            </Button>
          }
        />
        {renderLoadedBy(data.skill.loadedBy)}
        {deletion && (
          <ConfirmBarView
            message={`Delete the ${deletion.tool} rule for ${deletion.path} (${deletion.source})?`}
            confirmLabel="Delete rule"
            onConfirm={onDeleteConfirm}
            onCancel={onDeleteCancel}
          />
        )}
        {deleteError && <StateMessageView kind="error" message={deleteError} />}
        {renderEditor()}
        {renderRules(data.rules)}
      </div>
    )
  }

  return (
    <div className="flex flex-col gap-4">
      <Link to="/skills" className="text-muted-foreground text-sm hover:underline">
        Back to skills
      </Link>
      <QueryStateView
        state={detail}
        loadingMessage={`Loading ${name}...`}
        emptyMessage={`No skill named ${name} in this project.`}
        isEmpty={(data) => data === null}
      >
        {renderDetail}
      </QueryStateView>
    </div>
  )
}
