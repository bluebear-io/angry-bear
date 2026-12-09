import { Pencil, Plus, Trash2 } from 'lucide-react'
import { Badge } from '@components/base/Badge'
import { Button } from '@components/base/Button'
import { Heading } from '@components/base/Heading'
import { Text } from '@components/base/Text'
import { StateMessageView } from '@components/composite/display/StateMessageView'
import { DESTINATION_SHORT } from '../consts'
import type { Check, CheckSkill } from '@api/apiTypes'
import type { CheckRef } from '../types'

export type ChecksSectionViewProps = {
  skills: CheckSkill[]
  canAdd: boolean
  onAdd: () => void
  onEdit: (check: CheckRef) => void
  onDelete: (check: CheckRef) => void
}

export const ChecksSectionView = ({
  skills,
  canAdd,
  onAdd,
  onEdit,
  onDelete,
}: ChecksSectionViewProps) => {
  const renderCheck = (skill: CheckSkill, check: Check) => {
    const ref = { skill: skill.name, ...check }
    const what = `check ${check.pattern} of ${skill.name}`
    return (
      <li
        key={`${check.destination}:${check.pattern}`}
        className="flex items-center justify-between gap-4"
      >
        <div className="flex min-w-0 items-center gap-2">
          <Text as="span" variant="caption">
            checks:
          </Text>
          <Text as="code" variant="bodySmall" className="truncate font-mono">
            {check.pattern}
          </Text>
        </div>
        <div className="flex shrink-0 items-center gap-1">
          <Text as="span" variant="caption">
            {check.destination === 'repo'
              ? 'Saved in repo'
              : `Saved on ${DESTINATION_SHORT[check.destination]}`}
          </Text>
          <Button
            variant="ghost"
            size="icon"
            aria-label={`Edit ${what}`}
            onClick={() => onEdit(ref)}
          >
            <Pencil aria-hidden className="size-4" />
          </Button>
          <Button
            variant="ghost"
            size="icon"
            aria-label={`Remove ${what}`}
            onClick={() => onDelete(ref)}
          >
            <Trash2 aria-hidden className="size-4" />
          </Button>
        </div>
      </li>
    )
  }

  const renderSkill = (skill: CheckSkill) => (
    <li
      key={skill.name}
      aria-label={skill.name}
      className="border-border flex flex-col gap-2 border-b py-3 last:border-b-0"
    >
      <div className="flex flex-wrap items-baseline gap-2">
        <Text as="span" variant="label">
          {skill.name}
        </Text>
        {skill.global && <Badge variant="outline">global</Badge>}
        <Text as="span" variant="caption">
          {skill.description}
        </Text>
      </div>
      {skill.checks.length === 0 ? (
        <Text variant="caption">Checks no files yet.</Text>
      ) : (
        <ul className="flex flex-col gap-1 pl-4">
          {skill.checks.map((check) => renderCheck(skill, check))}
        </ul>
      )}
    </li>
  )

  return (
    <section className="flex flex-col gap-2">
      <Heading variant="h3">Skills in this project</Heading>
      {skills.length === 0 ? (
        <StateMessageView kind="empty" message="No skills found for this project." />
      ) : (
        <ul className="flex flex-col">{skills.map(renderSkill)}</ul>
      )}
      <div className="flex justify-end">
        <Button variant="outline" disabled={!canAdd || skills.length === 0} onClick={onAdd}>
          <Plus aria-hidden className="size-4" />
          Check files with a skill
        </Button>
      </div>
    </section>
  )
}
