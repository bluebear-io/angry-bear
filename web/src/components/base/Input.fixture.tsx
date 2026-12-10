import { useFixtureSelect, useValue } from 'react-cosmos/client'
import { Input } from './Input'

// Input has no cva variants; its meaningful axes are the HTML input type plus the
// disabled/invalid states, so the option list is HTML input types (not a cva union).
const INPUT_TYPES = ['text', 'email', 'password', 'number', 'search', 'tel', 'url'] as const

const InputPlayground = () => {
  const [type] = useFixtureSelect('type', { options: [...INPUT_TYPES], defaultValue: 'text' })
  const [placeholder] = useValue('placeholder', { defaultValue: 'Type here…' })
  const [disabled] = useValue('disabled', { defaultValue: false })
  const [invalid] = useValue('invalid', { defaultValue: false })

  return (
    <div className="max-w-xs">
      <Input type={type} placeholder={placeholder} disabled={disabled} aria-invalid={invalid} />
    </div>
  )
}

export default {
  States: (
    <div className="flex max-w-xs flex-col gap-3">
      <Input placeholder="Default" />
      <Input defaultValue="With value" />
      <Input disabled placeholder="Disabled" />
      <Input aria-invalid placeholder="Invalid" />
    </div>
  ),
  Playground: <InputPlayground />,
}
