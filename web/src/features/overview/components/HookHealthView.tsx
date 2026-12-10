import { Badge } from '@components/base/Badge'
import { Text } from '@components/base/Text'
import type { HookStatus } from '../types'

export type HookHealthViewProps = {
  hooks: HookStatus[]
}

export const HookHealthView = ({ hooks }: HookHealthViewProps) => (
  <ul className="flex flex-col gap-2">
    {hooks.map((hook) => (
      <li key={hook.agent} className="flex items-center justify-between gap-4">
        <Text variant="bodySmall">{hook.agent}</Text>
        <Badge variant={hook.installed ? 'secondary' : 'destructive'}>
          {hook.installed ? 'hooks installed' : 'hooks missing'}
        </Badge>
      </li>
    ))}
  </ul>
)
