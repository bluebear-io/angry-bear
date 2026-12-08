import { Text } from '@components/base/Text'

export type StateMessageKind = 'loading' | 'empty' | 'error'

export type StateMessageViewProps = {
  kind: StateMessageKind
  message: string
}

const renderMessage = ({ kind, message }: StateMessageViewProps) => {
  switch (kind) {
    case 'loading':
      return (
        <Text variant="bodySmall" color="muted" role="status">
          {message}
        </Text>
      )
    case 'empty':
      return (
        <Text variant="bodySmall" color="muted">
          {message}
        </Text>
      )
    case 'error':
      return (
        <Text variant="bodySmall" color="destructive" role="alert">
          {message}
        </Text>
      )
    default: {
      const exhaustive: never = kind
      return exhaustive
    }
  }
}

export const StateMessageView = (props: StateMessageViewProps) => (
  <div className="border-border rounded-md border border-dashed px-4 py-8 text-center">
    {renderMessage(props)}
  </div>
)
