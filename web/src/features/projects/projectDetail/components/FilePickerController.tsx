import { useGetProjectTreeQuery } from '@api/apiLogic'
import { toQueryState } from '@shared/utils/queryState'
import { FileTreeView } from './FileTreeView'
import type { TreeEntry } from '@api/apiTypes'
import type { PickMode } from '../types'

export type FilePickerControllerProps = {
  projectKey: string
  // The folder whose level this lists; empty for the project root.
  dir?: string
  mode: PickMode
  selected: string[]
  open: string[]
  onToggleOpen: (path: string) => void
  onPick: (entry: TreeEntry) => void
}

// Lists one folder level; each open folder lists its own level when opened.
export const FilePickerController = ({
  projectKey,
  dir = '',
  ...picker
}: FilePickerControllerProps) => {
  const tree = useGetProjectTreeQuery({ key: projectKey, dir })
  return (
    <FileTreeView
      {...picker}
      entries={toQueryState(tree.data?.entries, [tree.error])}
      renderFolder={(path) => (
        <FilePickerController {...picker} projectKey={projectKey} dir={path} />
      )}
    />
  )
}
