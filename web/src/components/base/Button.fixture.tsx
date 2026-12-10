import { Trash2 } from 'lucide-react'
import { useFixtureSelect, useValue } from 'react-cosmos/client'
import { Button, BUTTON_SIZES, BUTTON_VARIANTS } from './Button'

const ButtonPlayground = () => {
  const [variant] = useFixtureSelect('variant', {
    options: [...BUTTON_VARIANTS],
    defaultValue: 'default',
  })
  const [size] = useFixtureSelect('size', { options: [...BUTTON_SIZES], defaultValue: 'default' })
  const [disabled] = useValue('disabled', { defaultValue: false })
  const [label] = useValue('label', { defaultValue: 'Click me' })

  return (
    <Button variant={variant} size={size} disabled={disabled}>
      {label}
    </Button>
  )
}

export default {
  Variants: (
    <div className="flex flex-wrap items-center gap-3">
      {BUTTON_VARIANTS.map((variant) => (
        <Button key={variant} variant={variant}>
          {variant}
        </Button>
      ))}
    </div>
  ),
  Sizes: (
    <div className="flex flex-wrap items-center gap-3">
      {BUTTON_SIZES.map((size) => (
        <Button key={size} size={size}>
          {size}
        </Button>
      ))}
    </div>
  ),
  Disabled: <Button disabled>Disabled</Button>,
  Destructive: (
    <div className="flex flex-col gap-4">
      <div className="flex flex-wrap items-center gap-3">
        <Button variant="outline">Cancel</Button>
        <Button>Save</Button>
        <Button variant="destructive">Dismiss</Button>
        <Button variant="destructive">Dismiss incident</Button>
        <Button variant="destructive">Block member</Button>
      </div>
      <div className="flex flex-wrap items-center gap-3">
        <Button variant="outline" disabled>
          Cancel
        </Button>
        <Button variant="destructive" disabled>
          <Trash2 />
          Dismiss
        </Button>
        <Button variant="outline" size="icon" aria-label="More">
          <Trash2 />
        </Button>
        <Button variant="destructive" size="icon" aria-label="Delete">
          <Trash2 />
        </Button>
      </div>
    </div>
  ),
  Playground: <ButtonPlayground />,
}
