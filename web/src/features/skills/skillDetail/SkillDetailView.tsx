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
import type { FilterOption } from '@components/composite/controls/inputs/FilterSelectView'
import type { QueryState } from '@shared/utils/queryState'
import type { ProjectRule, RuleDraft, RuleEditorState, SkillDetail } from '../types'

export type SkillDetailViewProps = {
  name: string
  // Ready with null means no such skill.
  detail: QueryState<SkillDetail | null>
  editor: RuleEditorState
  agentOptions: string[]
  // Projects a new rule can be saved for.
  projectOptions: FilterOption[]
  showProject: boolean
  canSubmit: boolean
  submitting: boolean
  formError: string | undefined
  deletion: ProjectRule | null
  deleteError: string | undefined
  onAdd: () => void
  onEdit: (rule: ProjectRule) => void
  onDraftChange: (patch: Partial<RuleDraft>) => void
  onSubmit: () => void
  onEditorCancel: () => void
  onDelete: (rule: ProjectRule) => void
  onDeleteConfirm: () => void
  onDeleteCancel: () => void
}

export const SkillDetailView = ({
  name,
  detail,
  editor,
  agentOptions,
  projectOptions,
  showProject,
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
            projectOptions={editor.mode === 'add' ? projectOptions : undefined}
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

  const renderRules = (rules: ProjectRule[]) =>
    rules.length === 0 ? (
      <StateMessageView
        kind="empty"
        message="No rules configured. Add one to enforce this skill."
      />
    ) : (
      <RulesTableView rules={rules} showProject={showProject} onEdit={onEdit} onDelete={onDelete} />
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
            message={`Delete the ${deletion.tool} rule for ${deletion.path} in ${deletion.projectName} (${deletion.source})?`}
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
        emptyMessage={`No skill named ${name} in the selected projects.`}
        isEmpty={(data) => data === null}
      >
        {renderDetail}
      </QueryStateView>
    </div>
  )
}
