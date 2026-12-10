import { useState } from 'react'
import { Switch } from './Switch'

const SwitchPlayground = () => {
  const [checked, setChecked] = useState(true)
  return <Switch aria-label="Playground" checked={checked} onCheckedChange={setChecked} />
}

export default {
  Playground: <SwitchPlayground />,
  On: <Switch aria-label="On" checked />,
  Off: <Switch aria-label="Off" checked={false} />,
  Disabled: <Switch aria-label="Disabled" checked disabled />,
}
