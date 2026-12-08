import { useFixtureSelect, useValue } from 'react-cosmos/client'
import { Badge, BADGE_VARIANTS } from './Badge'

const BadgePlayground = () => {
  const [variant] = useFixtureSelect('variant', {
    options: [...BADGE_VARIANTS],
    defaultValue: 'default',
  })
  const [label] = useValue('label', { defaultValue: 'Badge' })

  return <Badge variant={variant}>{label}</Badge>
}

export default {
  Variants: (
    <div className="flex flex-wrap items-center gap-2">
      {BADGE_VARIANTS.map((variant) => (
        <Badge key={variant} variant={variant}>
          {variant}
        </Badge>
      ))}
    </div>
  ),
  Playground: <BadgePlayground />,
}
