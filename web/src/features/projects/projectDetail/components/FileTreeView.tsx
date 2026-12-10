import { ChevronDown, ChevronRight, FileText, Folder } from 'lucide-react'
import type { ReactNode } from 'react'
import { Button } from '@components/base/Button'
import { Text } from '@components/base/Text'
import { cn } from '@shared/utils/cn'
import { patternOf } from '../utils'
import type { TreeEntry } from '@api/apiTypes'
import type { QueryState } from '@shared/utils/queryState'
import type { PickMode } from '../types'

export type FileTreeViewProps = {
  entries: QueryState<TreeEntry[]>
  mode: PickMode
  // In mode one, the chosen pattern; in mode files, the chosen paths.
  selected: string[]
  open: string[]
  onToggleOpen: (path: string) => void
  onPick: (entry: TreeEntry) => void
  // Renders an open folder's own level, loaded when it opens.
  renderFolder: (path: string) => ReactNode
}

export const FileTreeView = ({
  entries,
  mode,
  selected,
  open,
  onToggleOpen,
  onPick,
  renderFolder,
}: FileTreeViewProps) => {
  const isPicked = (entry: TreeEntry) =>
    mode === 'one' ? selected.includes(patternOf(entry)) : selected.includes(entry.path)

  const renderName = (entry: TreeEntry) => {
    const pickable = mode === 'one' || !entry.dir
    const picked = pickable && isPicked(entry)
    const Icon = entry.dir ? Folder : FileText
    return (
      <Button
        variant="ghost"
        size="xs"
        aria-pressed={pickable ? picked : undefined}
        className={cn('justify-start font-normal', picked && 'bg-primary/15 text-primary')}
        onClick={() => (pickable ? onPick(entry) : onToggleOpen(entry.path))}
      >
        <Icon aria-hidden className="size-3.5" />
        {entry.name}
      </Button>
    )
  }

  const renderEntry = (entry: TreeEntry) => {
    const isOpen = open.includes(entry.path)
    const Chevron = isOpen ? ChevronDown : ChevronRight
    return (
      <li key={entry.path} className="flex flex-col">
        <div className="flex items-center gap-1">
          {entry.dir ? (
            <Button
              variant="ghost"
              size="icon"
              className="size-6"
              aria-label={`${isOpen ? 'Close' : 'Open'} ${entry.name}`}
              onClick={() => onToggleOpen(entry.path)}
            >
              <Chevron aria-hidden className="size-3.5" />
            </Button>
          ) : (
            <div className="size-6" />
          )}
          {renderName(entry)}
        </div>
        {entry.dir && isOpen && <div className="pl-5">{renderFolder(entry.path)}</div>}
      </li>
    )
  }

  switch (entries.kind) {
    case 'loading':
      return (
        <Text variant="caption" role="status" className="px-2 py-1">
          Loading files...
        </Text>
      )
    case 'error':
      return (
        <Text variant="caption" color="destructive" role="alert" className="px-2 py-1">
          {entries.message}
        </Text>
      )
    case 'ready':
      return entries.data.length === 0 ? (
        <Text variant="caption" className="px-2 py-1">
          No files here.
        </Text>
      ) : (
        <ul className="flex flex-col">{entries.data.map(renderEntry)}</ul>
      )
    default: {
      const exhaustive: never = entries
      return exhaustive
    }
  }
}
