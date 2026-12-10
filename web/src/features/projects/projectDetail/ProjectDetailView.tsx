import { Link } from '@tanstack/react-router'
import type { ReactNode } from 'react'
import { Heading } from '@components/base/Heading'
import { Label } from '@components/base/Label'
import { Switch } from '@components/base/Switch'
import { Text } from '@components/base/Text'
import { ConfirmBarView } from '@components/composite/controls/actions/ConfirmBarView'
import { QueryStateView } from '@components/composite/display/QueryStateView'
import { StateMessageView } from '@components/composite/display/StateMessageView'
import { CheckFormView } from './components/CheckFormView'
import { ChecksSectionView } from './components/ChecksSectionView'
import { ContextFormView } from './components/ContextFormView'
import { ContextSectionView } from './components/ContextSectionView'
import { DESTINATION_SHORT } from './consts'
import type { CheckSkill, ProjectContext } from '@api/apiTypes'
import type { QueryState } from '@shared/utils/queryState'
import type { CheckDraft, CheckRef, EditorState, ProjectSummary } from './types'

export type ProjectDetailViewProps = {
  // Ready with null means no such project.
  project: QueryState<ProjectSummary | null>
  checks: QueryState<CheckSkill[]>
  context: QueryState<ProjectContext>
  editor: EditorState
  // The file picker of the open editor.
  picker: ReactNode
  machineUnavailable: string | undefined
  canSubmitCheck: boolean
  submitting: boolean
  checkError: string | undefined
  contextError: string | undefined
  skipError: string | undefined
  deletion: CheckRef | null
  onToggleSkip: (skipped: boolean) => void
  onAddCheck: () => void
  onEditCheck: (check: CheckRef) => void
  onDraftChange: (patch: Partial<CheckDraft>) => void
  onSubmitCheck: () => void
  onDeleteCheck: (check: CheckRef) => void
  onDeleteConfirm: () => void
  onDeleteCancel: () => void
  onPickContext: () => void
  onRemoveContext: (path: string) => void
  onSubmitContext: () => void
  onEditorCancel: () => void
}

export const ProjectDetailView = ({
  project,
  checks,
  context,
  editor,
  picker,
  machineUnavailable,
  canSubmitCheck,
  submitting,
  checkError,
  contextError,
  skipError,
  deletion,
  onToggleSkip,
  onAddCheck,
  onEditCheck,
  onDraftChange,
  onSubmitCheck,
  onDeleteCheck,
  onDeleteConfirm,
  onDeleteCancel,
  onPickContext,
  onRemoveContext,
  onSubmitContext,
  onEditorCancel,
}: ProjectDetailViewProps) => {
  const editorClosed = editor.mode === 'closed'

  const renderHeader = (summary: ProjectSummary) => (
    <header className="flex items-start justify-between gap-4">
      <div className="flex min-w-0 items-baseline gap-2">
        <Link to="/projects" className="text-muted-foreground text-sm hover:underline">
          Projects
        </Link>
        <Text as="span" color="muted" aria-hidden>
          ›
        </Text>
        <Heading variant="h2" className="truncate">
          {summary.name}
        </Heading>
      </div>
      <div className="flex shrink-0 items-center gap-2">
        <Label htmlFor="project-on">On</Label>
        <Switch
          id="project-on"
          aria-label={`Run angry-bear in ${summary.name}`}
          checked={!summary.skipped}
          disabled={summary.pending}
          onCheckedChange={(checked) => onToggleSkip(!checked)}
        />
      </div>
    </header>
  )

  const renderChecks = (skills: CheckSkill[]) => (
    <ChecksSectionView
      skills={skills}
      canAdd={editorClosed}
      onAdd={onAddCheck}
      onEdit={onEditCheck}
      onDelete={onDeleteCheck}
    />
  )

  const renderChecksArea = () => (
    <div className="flex flex-col gap-3">
      <QueryStateView
        state={checks}
        loadingMessage="Loading skills..."
        emptyMessage=""
        isEmpty={() => false}
      >
        {renderChecks}
      </QueryStateView>
      {deletion && (
        <ConfirmBarView
          message={`Stop ${deletion.skill} checking ${deletion.pattern} (saved in ${DESTINATION_SHORT[deletion.destination]})?`}
          confirmLabel="Remove check"
          onConfirm={onDeleteConfirm}
          onCancel={onDeleteCancel}
        />
      )}
      {editor.mode === 'check' ? (
        <CheckFormView
          draft={editor.draft}
          skillNames={checks.kind === 'ready' ? checks.data.map((skill) => skill.name) : []}
          machineUnavailable={machineUnavailable}
          picker={picker}
          canSubmit={canSubmitCheck}
          submitting={submitting}
          errorMessage={checkError}
          onChange={onDraftChange}
          onSubmit={onSubmitCheck}
          onCancel={onEditorCancel}
        />
      ) : (
        checkError && <StateMessageView kind="error" message={checkError} />
      )}
    </div>
  )

  const renderContextArea = () => (
    <div className="flex flex-col gap-3">
      <QueryStateView
        state={context}
        loadingMessage="Loading context files..."
        emptyMessage=""
        isEmpty={() => false}
      >
        {(data) => (
          <ContextSectionView
            context={data}
            canPick={editorClosed}
            onPick={onPickContext}
            onRemove={onRemoveContext}
          />
        )}
      </QueryStateView>
      {editor.mode === 'context' ? (
        <ContextFormView
          picked={editor.picked}
          picker={picker}
          submitting={submitting}
          errorMessage={contextError}
          onSubmit={onSubmitContext}
          onCancel={onEditorCancel}
        />
      ) : (
        contextError && <StateMessageView kind="error" message={contextError} />
      )}
    </div>
  )

  const renderProject = (summary: ProjectSummary | null) => {
    if (summary === null) return null
    return (
      <div className="flex flex-col gap-8">
        {renderHeader(summary)}
        {skipError && <StateMessageView kind="error" message={skipError} />}
        {summary.skipped ? (
          <StateMessageView
            kind="empty"
            message="angry-bear is off for this project. Turn it on to see and edit its checks and context files."
          />
        ) : (
          <>
            {renderChecksArea()}
            {renderContextArea()}
          </>
        )}
      </div>
    )
  }

  return (
    <QueryStateView
      state={project}
      loadingMessage="Loading project..."
      emptyMessage="No such project. Projects appear after an agent's first hook."
      isEmpty={(data) => data === null}
    >
      {renderProject}
    </QueryStateView>
  )
}
