import { useFixtureSelect, useValue } from 'react-cosmos/client'
import { Text, TEXT_ALIGNS, TEXT_COLORS, TEXT_SIZES, TEXT_VARIANTS, TEXT_WEIGHTS } from './Text'

// The override props (size/weight/color/align) default to "inherit" so the chosen
// variant's own styling shows through until the user deliberately overrides one.
const INHERIT = 'inherit (from variant)' as const

const TextPlayground = () => {
  const [variant] = useFixtureSelect('variant', {
    options: [...TEXT_VARIANTS],
    defaultValue: 'body',
  })
  const [size] = useFixtureSelect('size', {
    options: [INHERIT, ...TEXT_SIZES],
    defaultValue: INHERIT,
  })
  const [weight] = useFixtureSelect('weight', {
    options: [INHERIT, ...TEXT_WEIGHTS],
    defaultValue: INHERIT,
  })
  const [color] = useFixtureSelect('color', {
    options: [INHERIT, ...TEXT_COLORS],
    defaultValue: INHERIT,
  })
  const [align] = useFixtureSelect('align', {
    options: [INHERIT, ...TEXT_ALIGNS],
    defaultValue: INHERIT,
  })
  const [text] = useValue('text', {
    defaultValue: 'The quick brown fox jumps over the lazy dog.',
  })

  return (
    <Text
      variant={variant}
      size={size === INHERIT ? undefined : size}
      weight={weight === INHERIT ? undefined : weight}
      color={color === INHERIT ? undefined : color}
      align={align === INHERIT ? undefined : align}
    >
      {text}
    </Text>
  )
}

export default {
  'Variant roles': (
    <div className="flex flex-col gap-2">
      {TEXT_VARIANTS.map((variant) => (
        <Text key={variant} variant={variant}>
          {variant}
        </Text>
      ))}
    </div>
  ),
  Colors: (
    <div className="flex flex-col gap-2">
      {TEXT_COLORS.map((color) => (
        <Text key={color} color={color}>
          {color}
        </Text>
      ))}
    </div>
  ),
  Playground: <TextPlayground />,
}
