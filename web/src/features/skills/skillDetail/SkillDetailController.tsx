import { useEffect, useMemo, useState } from 'react'
import {
  useAddRuleMutation,
  useDeleteRuleMutation,
  useGetAgentsQuery,
  useGetProjectsQuery,
  useGetRulesQuery,
  useGetSettingsQuery,
  useGetSkillsQuery,
  useUpdateRuleMutation,
} from '@api/apiLogic'
import { useGlobalFilters } from '@shared/hooks/useGlobalFilters'
import { errorMessage, toQueryState } from '@shared/utils/queryState'
import { SkillDetailView } from './SkillDetailView'
import { ALL_AGENTS } from '../consts'
import {
  destinationOf,
  draftFromRule,
  isDraftValid,
  newDraft,
  ruleArgFromDraft,
  skillRules,
} from '../utils'
import type { QueryState } from '@shared/utils/queryState'
import type { ProjectRule, RuleDraft, RuleEditorState, SkillDetail } from '../types'

export type SkillDetailControllerProps = {
  name: string
  // The project the Skills page linked from; preselected when adding a rule.
  project: string | undefined
}

const CLOSED: RuleEditorState = { mode: 'closed' }

export const SkillDetailController = ({ name, project }: SkillDetailControllerProps) => {
  const { queryArg, projectsInView } = useGlobalFilters()
  const projects = useGetProjectsQuery()
  const skills = useGetSkillsQuery(queryArg)
  const rules = useGetRulesQuery({ projects: queryArg.projects })
  const agents = useGetAgentsQuery()
  const settings = useGetSettingsQuery({ projects: queryArg.projects })
  const [addRule, { isLoading: adding, isSuccess: added, error: addError, reset: resetAdd }] =
    useAddRuleMutation()
  const [
    updateRule,
    { isLoading: updating, isSuccess: updated, error: updateError, reset: resetUpdate },
  ] = useUpdateRuleMutation()
  const [deleteRule, { error: deleteError, reset: resetDelete }] = useDeleteRuleMutation()

  const [editor, setEditor] = useState<RuleEditorState>(CLOSED)
  const [deletion, setDeletion] = useState<ProjectRule | null>(null)

  const listing = useMemo(
    () => (skills.data ?? []).filter((group) => group.skills.some((skill) => skill.name === name)),
    [skills.data, name]
  )

  const detail = useMemo((): QueryState<SkillDetail | null> => {
    if (!skills.data || !rules.data)
      return toQueryState<SkillDetail | null>(undefined, [skills.error, rules.error])
    const group = listing.find((candidate) => candidate.project === project) ?? listing[0]
    const skill = group?.skills.find((candidate) => candidate.name === name)
    if (!skill) return toQueryState<SkillDetail | null>(null, [])
    return toQueryState<SkillDetail | null>(
      { skill, rules: skillRules(rules.data, skills.data, name) },
      []
    )
  }, [skills.data, rules.data, skills.error, rules.error, listing, project, name])

  // Any project that is not skipped can take a rule, not only those listing the skill.
  const projectOptions = useMemo(
    () =>
      (projects.data ?? [])
        .filter((candidate) => !candidate.skipped)
        .map((candidate) => ({ value: candidate.key, label: candidate.name })),
    [projects.data]
  )

  const defaultProject = useMemo(() => {
    const pickable = new Set(projectOptions.map((option) => option.value))
    const candidates = [
      project,
      queryArg.projects.length === 1 ? queryArg.projects[0] : undefined,
      ...listing.map((group) => group.project),
      ...projectOptions.map((option) => option.value),
    ]
    return candidates.find((key) => key !== undefined && pickable.has(key)) ?? ''
  }, [projectOptions, project, queryArg.projects, listing])

  const agentOptions = useMemo(
    () => [ALL_AGENTS, ...(agents.data ?? []).map((health) => health.agent).sort()],
    [agents.data]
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
    setEditor({
      mode: 'add',
      draft: newDraft(defaultProject, settings.data?.settings.defaultAgent ?? ALL_AGENTS),
    })
  }

  const handleEdit = (rule: ProjectRule) => {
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

  const handleDelete = (rule: ProjectRule) => {
    clearMutationState()
    setEditor(CLOSED)
    setDeletion(rule)
  }

  const handleDeleteConfirm = () => {
    const destination = deletion && destinationOf(deletion)
    if (!deletion || !destination) return
    deleteRule({ project: deletion.project, index: deletion.index, destination })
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
      projectOptions={projectOptions}
      showProject={projectsInView.length > 1}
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
