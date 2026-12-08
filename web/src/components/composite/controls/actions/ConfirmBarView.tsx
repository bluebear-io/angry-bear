import { Button } from '@components/base/Button'
import { Text } from '@components/base/Text'

export type ConfirmBarViewProps = {
  message: string
  confirmLabel: string
  onConfirm: () => void
  onCancel: () => void
}

export const ConfirmBarView = ({
  message,
  confirmLabel,
  onConfirm,
  onCancel,
}: ConfirmBarViewProps) => (
  <div
    role="alert"
    className="border-destructive/40 bg-destructive/10 flex items-center justify-between gap-4 rounded-md border px-4 py-3"
  >
    <Text variant="bodySmall">{message}</Text>
    <div className="flex gap-2">
      <Button variant="outline" size="sm" onClick={onCancel}>
        Cancel
      </Button>
      <Button variant="destructive" size="sm" onClick={onConfirm}>
        {confirmLabel}
      </Button>
    </div>
  </div>
)
