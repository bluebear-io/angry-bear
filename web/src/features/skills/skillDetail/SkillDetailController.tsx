import { useEffect, useMemo, useState } from 'react'
import {
  useAddRuleMutation,
  useDeleteRuleMutation,
  useGetHooksQuery,
  useGetRulesQuery,
  useGetSettingsQuery,
  useGetSkillsQuery,
  useUpdateRuleMutation,
} from '@api/apiLogic'
import { errorMessage, toQueryState } from '@shared/utils/queryState'
import { SkillDetailView } from './SkillDetailView'
import { ALL_AGENTS } from '../consts'
import { destinationOf, draftFromRule, isDraftValid, newDraft, ruleArgFromDraft } from '../utils'
import type { Rule } from '@api/apiTypes'
import type { QueryState } from '@shared/utils/queryState'
import type { RuleDraft, RuleEditorState, SkillDetail } from '../types'

export type SkillDetailControllerProps = {
  name: string
}

const CLOSED: RuleEditorState = { mode: 'closed' }

export const SkillDetailController = ({ name }: SkillDetailControllerProps) => {
  const skills = useGetSkillsQuery()
  const rules = useGetRulesQuery()
  const hooks = useGetHooksQuery()
  const settings = useGetSettingsQuery()
  const [addRule, { isLoading: adding, isSuccess: added, error: addError, reset: resetAdd }] =
    useAddRuleMutation()
  const [
    updateRule,
    { isLoading: updating, isSuccess: updated, error: updateError, reset: resetUpdate },
  ] = useUpdateRuleMutation()
  const [deleteRule, { error: deleteError, reset: resetDelete }] = useDeleteRuleMutation()

  const [editor, setEditor] = useState<RuleEditorState>(CLOSED)
  const [deletion, setDeletion] = useState<Rule | null>(null)

  const detail = useMemo((): QueryState<SkillDetail | null> => {
    if (!skills.data || !rules.data)
      return toQueryState<SkillDetail | null>(undefined, [skills.error, rules.error])
    const skill = skills.data.find((candidate) => candidate.name === name)
    return toQueryState(
      skill ? { skill, rules: rules.data.filter((rule) => rule.skill === name) } : null,
      []
    )
  }, [skills.data, rules.data, skills.error, rules.error, name])

  const agentOptions = useMemo(
    () => [ALL_AGENTS, ...Object.keys(hooks.data ?? {}).sort()],
    [hooks.data]
  )

  useEffect(() => {
    if (!added && !updated) return
    setEditor(CLOSED)
    resetAdd()
    resetUpdate()
  }, [added, updated, resetAdd, resetUpdate])

  const clearMutationState = () => {
    resetAdd()
    resetUpdate()
    resetDelete()
  }

  const handleAdd = () => {
    clearMutationState()
    setDeletion(null)
    setEditor({ mode: 'add', draft: newDraft(settings.data?.defaultAgent ?? ALL_AGENTS) })
  }

  const handleEdit = (rule: Rule) => {
    const destination = destinationOf(rule)
    if (!destination) return
    clearMutationState()
    setDeletion(null)
    setEditor({ mode: 'edit', index: rule.index, draft: draftFromRule(rule, destination) })
  }

  const handleDraftChange = (patch: Partial<RuleDraft>) =>
    setEditor((current) =>
      current.mode === 'closed' ? current : { ...current, draft: { ...current.draft, ...patch } }
    )

  const handleSubmit = () => {
    if (editor.mode === 'closed') return
    const arg = ruleArgFromDraft(name, editor.draft)
    if (editor.mode === 'add') addRule(arg)
    else updateRule({ ...arg, index: editor.index })
  }

  const handleEditorCancel = () => {
    clearMutationState()
    setEditor(CLOSED)
  }

  const handleDelete = (rule: Rule) => {
    clearMutationState()
    setEditor(CLOSED)
    setDeletion(rule)
  }

  const handleDeleteConfirm = () => {
    const destination = deletion && destinationOf(deletion)
    if (!deletion || !destination) return
    deleteRule({ index: deletion.index, destination })
    setDeletion(null)
  }

  const handleDeleteCancel = () => setDeletion(null)

  const formFailure = addError ?? updateError

  return (
    <SkillDetailView
      name={name}
      detail={detail}
      editor={editor}
      agentOptions={agentOptions}
      canSubmit={editor.mode !== 'closed' && isDraftValid(editor.draft)}
      submitting={adding || updating}
      formError={formFailure ? errorMessage(formFailure) : undefined}
      deletion={deletion}
      deleteError={deleteError ? errorMessage(deleteError) : undefined}
      onAdd={handleAdd}
      onEdit={handleEdit}
      onDraftChange={handleDraftChange}
      onSubmit={handleSubmit}
      onEditorCancel={handleEditorCancel}
      onDelete={handleDelete}
      onDeleteConfirm={handleDeleteConfirm}
      onDeleteCancel={handleDeleteCancel}
    />
  )
}
