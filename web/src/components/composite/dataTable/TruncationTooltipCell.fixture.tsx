import { TruncationTooltipCell } from './TruncationTooltipCell'

export default {
  Fits: (
    <div className="w-64">
      <TruncationTooltipCell content="internal/tui/app.go" />
    </div>
  ),
  Clipped: (
    <div className="w-64">
      <TruncationTooltipCell content="services/deeply-nested-directory/another-nested-directory/generated/very_long_component_name.test.tsx" />
    </div>
  ),
}
