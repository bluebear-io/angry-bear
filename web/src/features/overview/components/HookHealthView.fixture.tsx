import { HookHealthView } from './HookHealthView'

export default {
  Mixed: (
    <HookHealthView
      hooks={[
        { agent: 'claude', installed: true },
        { agent: 'cursor', installed: false },
      ]}
    />
  ),
}
