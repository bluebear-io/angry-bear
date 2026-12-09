import { useState } from 'react'
import { ChevronDown, ChevronRight } from 'lucide-react'
import { Button } from '@components/base/Button'
import { Text } from '@components/base/Text'
import { cn } from '@shared/utils/cn'
import { DiffHunkView } from './DiffHunkView'
import { fileStatusText, fileStatusTone, violatesText } from './review'
import { ReviewCommentView } from './ReviewCommentView'
import { plural, tagToneClass, toneBorderClass } from './utils'
import type { ReviewFile } from '@api/apiTypes'

export type ReviewFileViewProps = {
  file: ReviewFile
  skill: string
  // False for a run recorded before the judge kept its checkers' patches.
  diffKept: boolean
}

// A file a checker was given, as a pull request review shows it: files with
// findings start open, passed files start collapsed.
export const ReviewFileView = ({ file, skill, diffKept }: ReviewFileViewProps) => {
  const [open, setOpen] = useState(file.status !== 'pass')
  const tone = fileStatusTone(file.status)
  const Chevron = open ? ChevronDown : ChevronRight

  const renderHeader = () => (
    <header className="bg-muted/40 flex flex-col gap-1 border-b px-3 py-2">
      <div className="flex items-center gap-2">
        <Button
          variant="ghost"
          size="sm"
          aria-expanded={open}
          aria-label={`${file.path}, ${fileStatusText(file.status)}`}
          onClick={() => setOpen((value) => !value)}
          className="aria-expanded:bg-transparent dark:aria-expanded:bg-transparent h-auto min-w-0 flex-1 justify-start gap-1.5 px-1 py-1 text-left whitespace-normal"
        >
          <Chevron aria-hidden className="text-muted-foreground size-4 shrink-0" />
          <Text as="span" variant="label" className="font-mono break-all">
            {file.path}
          </Text>
          {file.oldPath && (
            <Text as="span" variant="caption" className="font-mono break-all">
              (from {file.oldPath})
            </Text>
          )}
        </Button>
        <Text variant="caption" className="shrink-0">
          {plural(file.findings, 'finding')}
          {file.dropped > 0 && ` · ${file.dropped} dropped`}
        </Text>
        <Text
          as="span"
          size="xs"
          weight="bold"
          className={cn(
            'shrink-0 rounded px-1.5 uppercase',
            tagToneClass(tone),
            tone === 'pass' && 'bg-success/20 text-success'
          )}
        >
          {fileStatusText(file.status)}
        </Text>
      </div>
      {file.rules.length > 0 && (
        <Text
          variant="caption"
          title={file.rules.join('\n')}
          className={cn('pl-5.5', open ? 'break-words' : 'truncate')}
        >
          {violatesText(file)}
        </Text>
      )}
    </header>
  )

  const renderBody = () => (
    <div className="flex flex-col">
      {file.status === 'pass' && (
        <Text variant="bodySmall" className="text-success px-3 py-2">
          No issues against {skill}
        </Text>
      )}
      {file.comments.length > 0 && (
        <section
          aria-label={`File comments on ${file.path}`}
          className="bg-page-canvas flex flex-col gap-2 border-b px-3 py-2"
        >
          <Text variant="caption" weight="semibold">
            File comments
          </Text>
          {file.comments.map((comment, index) => (
            <ReviewCommentView key={index} comment={comment} showLine />
          ))}
        </section>
      )}
      {file.hunks.map((hunk, index) => (
        <DiffHunkView key={index} path={file.path} header={hunk.header} lines={hunk.lines} />
      ))}
      {diffKept && file.hunks.length === 0 && (
        <Text variant="caption" className="px-3 py-2">
          The patch has no lines for this file.
        </Text>
      )}
    </div>
  )

  return (
    <section
      aria-label={`Review of ${file.path}`}
      data-status={file.status}
      className={cn(
        'bg-card overflow-hidden rounded-lg border',
        file.status !== 'pass' && toneBorderClass(tone)
      )}
    >
      {renderHeader()}
      {open && renderBody()}
    </section>
  )
}
