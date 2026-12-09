import { useMemo, useState } from 'react'
import {
  useDeleteProjectCheckMutation,
  useGetProjectChecksQuery,
  useGetProjectContextQuery,
  useGetProjectsQuery,
  useSaveProjectCheckMutation,
  useSetProjectContextMutation,
  useSetProjectSkippedMutation,
} from '@api/apiLogic'
import { errorMessage, toQueryState } from '@shared/utils/queryState'
import { FilePickerController } from './components/FilePickerController'
import { ProjectDetailView } from './ProjectDetailView'
import { effectivePattern, isCheckDraftValid, patternOf, toggled } from './utils'
import type { TreeEntry } from '@api/apiTypes'
import type { CheckDraft, CheckRef, EditorState, ProjectSummary } from './types'

export type ProjectDetailControllerProps = {
  projectKey: string
}

const CLOSED: EditorState = { mode: 'closed' }

const statusOf = (error: unknown): unknown =>
  typeof error === 'object' && error !== null && 'status' in error ? error.status : undefined

export const ProjectDetailController = ({ projectKey }: ProjectDetailControllerProps) => {
  const projects = useGetProjectsQuery()
  const [setSkipped, { isLoading: skipping }] = useSetProjectSkippedMutation()
  const [saveCheck, { isLoading: savingCheck }] = useSaveProjectCheckMutation()
  const [deleteCheck] = useDeleteProjectCheckMutation()
  const [setContext, { isLoading: savingContext }] = useSetProjectContextMutation()

  const [editor, setEditor] = useState<EditorState>(CLOSED)
  const [deletion, setDeletion] = useState<CheckRef | null>(null)
  const [checkError, setCheckError] = useState<string>()
  const [contextError, setContextError] = useState<string>()
  const [skipError, setSkipError] = useState<string>()
  const [machineUnavailable, setMachineUnavailable] = useState<string>()

  const project = useMemo(() => {
    const found = projects.data?.find((candidate) => candidate.key === projectKey)
    const summary: ProjectSummary | null | undefined =
      projects.data &&
      (found
        ? { key: found.key, name: found.name, skipped: found.skipped, pending: skipping }
        : null)
    return toQueryState(summary, [projects.error])
  }, [projects.data, projects.error, projectKey, skipping])

  // A skipped or unknown project has no checks or context to load.
  const loadable = project.kind === 'ready' && project.data !== null && !project.data.skipped
  const checks = useGetProjectChecksQuery(projectKey, { skip: !loadable })
  const context = useGetProjectContextQuery(projectKey, { skip: !loadable })

  const clearErrors = () => {
    setCheckError(undefined)
    setContextError(undefined)
  }

  const open = (next: EditorState) => {
    clearErrors()
    setDeletion(null)
    setEditor(next)
  }

  const handleToggleSkip = async (skipped: boolean) => {
    setSkipError(undefined)
    try {
      await setSkipped({ key: projectKey, skipped }).unwrap()
    } catch (error) {
      setSkipError(errorMessage(error))
    }
  }

  const handleAddCheck = () =>
    open({
      mode: 'check',
      draft: { skill: '', destination: 'repo', pattern: '', custom: '' },
      open: [],
    })

  const handleEditCheck = ({ skill, pattern, destination }: CheckRef) =>
    open({
      mode: 'check',
      draft: { skill, destination, pattern, custom: '', replace: { pattern, destination } },
      open: [],
    })

  const handleDraftChange = (patch: Partial<CheckDraft>) =>
    setEditor((current) =>
      current.mode === 'check' ? { ...current, draft: { ...current.draft, ...patch } } : current
    )

  const handleSubmitCheck = async () => {
    if (editor.mode !== 'check') return
    const { draft } = editor
    setCheckError(undefined)
    try {
      await saveCheck({
        key: projectKey,
        skill: draft.skill,
        pattern: effectivePattern(draft),
        destination: draft.destination,
        ...(draft.replace && { replace: draft.replace }),
      }).unwrap()
      setEditor(CLOSED)
    } catch (error) {
      const message = errorMessage(error)
      // The server refuses this machine only for a project with no remote.
      if (draft.destination === 'machine' && statusOf(error) === 400) {
        setMachineUnavailable(message)
      }
      setCheckError(message)
    }
  }

  const handleDeleteCheck = (check: CheckRef) => {
    clearErrors()
    setEditor(CLOSED)
    setDeletion(check)
  }

  const handleDeleteConfirm = async () => {
    if (!deletion) return
    setDeletion(null)
    try {
      await deleteCheck({ key: projectKey, ...deletion }).unwrap()
    } catch (error) {
      setCheckError(errorMessage(error))
    }
  }

  const savePicked = async (picked: string[]) => {
    setContextError(undefined)
    try {
      await setContext({ key: projectKey, picked }).unwrap()
      setEditor(CLOSED)
    } catch (error) {
      setContextError(errorMessage(error))
    }
  }

  const pickedNow = context.data?.picked.map((file) => file.path) ?? []

  const handlePickContext = () => open({ mode: 'context', picked: pickedNow, open: [] })

  const handleRemoveContext = (path: string) =>
    void savePicked(pickedNow.filter((candidate) => candidate !== path))

  const handleSubmitContext = () => {
    if (editor.mode === 'context') void savePicked(editor.picked)
  }

  const handleToggleOpen = (path: string) =>
    setEditor((current) =>
      current.mode === 'closed' ? current : { ...current, open: toggled(current.open, path) }
    )

  const handlePick = (entry: TreeEntry) =>
    setEditor((current) => {
      switch (current.mode) {
        case 'check':
          return { ...current, draft: { ...current.draft, pattern: patternOf(entry), custom: '' } }
        case 'context':
          return { ...current, picked: toggled(current.picked, entry.path) }
        case 'closed':
          return current
        default: {
          const exhaustive: never = current
          return exhaustive
        }
      }
    })

  const picker =
    editor.mode === 'closed' ? null : (
      <FilePickerController
        projectKey={projectKey}
        mode={editor.mode === 'check' ? 'one' : 'files'}
        selected={editor.mode === 'check' ? [effectivePattern(editor.draft)] : editor.picked}
        open={editor.open}
        onToggleOpen={handleToggleOpen}
        onPick={handlePick}
      />
    )

  const canSubmitCheck =
    editor.mode === 'check' &&
    isCheckDraftValid(editor.draft) &&
    !(editor.draft.destination === 'machine' && machineUnavailable !== undefined)

  return (
    <ProjectDetailView
      project={project}
      checks={toQueryState(checks.data?.skills, [checks.error])}
      context={toQueryState(context.data, [context.error])}
      editor={editor}
      picker={picker}
      machineUnavailable={machineUnavailable}
      canSubmitCheck={canSubmitCheck}
      submitting={savingCheck || savingContext}
      checkError={checkError}
      contextError={contextError}
      skipError={skipError}
      deletion={deletion}
      onToggleSkip={(skipped) => void handleToggleSkip(skipped)}
      onAddCheck={handleAddCheck}
      onEditCheck={handleEditCheck}
      onDraftChange={handleDraftChange}
      onSubmitCheck={() => void handleSubmitCheck()}
      onDeleteCheck={handleDeleteCheck}
      onDeleteConfirm={() => void handleDeleteConfirm()}
      onDeleteCancel={() => setDeletion(null)}
      onPickContext={handlePickContext}
      onRemoveContext={handleRemoveContext}
      onSubmitContext={handleSubmitContext}
      onEditorCancel={() => open(CLOSED)}
    />
  )
}
