import { ConfirmBarView } from './ConfirmBarView'

export default {
  ClearEvents: (
    <ConfirmBarView
      message="Clear every logged event for this machine? This cannot be undone."
      confirmLabel="Clear events"
      onConfirm={() => {}}
      onCancel={() => {}}
    />
  ),
}
