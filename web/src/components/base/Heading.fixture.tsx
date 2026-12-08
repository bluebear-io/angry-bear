import { useFixtureSelect, useValue } from 'react-cosmos/client'
import { Heading, HEADING_COLORS, HEADING_VARIANTS } from './Heading'

const HeadingPlayground = () => {
  const [variant] = useFixtureSelect('variant', {
    options: [...HEADING_VARIANTS],
    defaultValue: 'h1',
  })
  const [color] = useFixtureSelect('color', {
    options: [...HEADING_COLORS],
    defaultValue: 'foreground',
  })
  const [text] = useValue('text', { defaultValue: 'The quick brown fox' })

  return (
    <Heading variant={variant} color={color}>
      {text}
    </Heading>
  )
}

export default {
  'Variant ladder': (
    <div className="flex flex-col gap-3">
      {HEADING_VARIANTS.map((variant) => (
        <Heading key={variant} variant={variant}>
          {variant}
        </Heading>
      ))}
    </div>
  ),
  Colors: (
    <div className="flex flex-col gap-3">
      {HEADING_COLORS.map((color) => (
        <Heading key={color} color={color}>
          {color}
        </Heading>
      ))}
    </div>
  ),
  Playground: <HeadingPlayground />,
}
