import type { ReactNode } from 'react'
import { Heading } from '@components/base/Heading'
import { Text } from '@components/base/Text'

export type PageHeaderViewProps = {
  title: string
  description?: string
  actions?: ReactNode
}

export const PageHeaderView = ({ title, description, actions }: PageHeaderViewProps) => (
  <header className="mb-6 flex items-start justify-between gap-4">
    <div className="flex flex-col gap-1">
      <Heading variant="h2">{title}</Heading>
      {description && (
        <Text variant="bodySmall" color="muted">
          {description}
        </Text>
      )}
    </div>
    {actions && <div className="flex shrink-0 gap-2">{actions}</div>}
  </header>
)
