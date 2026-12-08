import { cn } from '@shared/utils/cn'
import { SPARKLES, STEAM_PUFFS } from './consts'
import type { BearMood } from './types'

const INK_STROKE = 'stroke-bear-blue-900 fill-none'
const LOOPED_PART = 'transform-fill origin-center motion-reduce:animate-none'

// Degrees each ear folds back from upright.
const earTilt = (mood: BearMood): number => {
  switch (mood) {
    case 'calm':
    case 'happy':
      return 0
    case 'grumpy':
      return 20
    case 'angry':
      return 30
    case 'furious':
      return 38
    default: {
      const exhaustive: never = mood
      return exhaustive
    }
  }
}

// How far the outer end of each brow rises above the inner end; null draws no brows.
const browTilt = (mood: BearMood): number | null => {
  switch (mood) {
    case 'calm':
    case 'happy':
      return null
    case 'grumpy':
      return 2
    case 'angry':
      return 5
    case 'furious':
      return 8
    default: {
      const exhaustive: never = mood
      return exhaustive
    }
  }
}

export const renderEars = (mood: BearMood) => {
  const tilt = earTilt(mood)

  const renderEar = (cx: number, pivotX: number, angle: number) => (
    <g transform={`rotate(${angle} ${pivotX} 46)`}>
      <circle cx={cx} cy={34} r={14} className="fill-bear-blue-500" />
      <circle cx={cx} cy={34} r={7} className="fill-bear-blue-300" />
    </g>
  )

  return (
    <g data-part="ears">
      {renderEar(28, 38, -tilt)}
      {renderEar(92, 82, tilt)}
    </g>
  )
}

export const renderBrows = (mood: BearMood) => {
  const tilt = browTilt(mood)
  if (tilt === null) return null
  const width = mood === 'furious' ? 4 : 3

  return (
    <g data-part="brows" className={INK_STROKE} strokeWidth={width} strokeLinecap="round">
      <line x1={37} y1={54 - tilt} x2={52} y2={55} />
      <line x1={83} y1={54 - tilt} x2={68} y2={55} />
    </g>
  )
}

export const renderEyes = (mood: BearMood) => {
  switch (mood) {
    case 'happy':
      return (
        <g data-part="eyes" className={INK_STROKE} strokeWidth={3} strokeLinecap="round">
          <path d="M42 63 Q46 57 50 63" />
          <path d="M70 63 Q74 57 78 63" />
        </g>
      )
    case 'calm':
    case 'grumpy':
    case 'angry':
    case 'furious': {
      const r = mood === 'furious' ? 3.5 : 4
      return (
        <g data-part="eyes" className="fill-bear-blue-900">
          <circle cx={46} cy={62} r={r} />
          <circle cx={74} cy={62} r={r} />
        </g>
      )
    }
    default: {
      const exhaustive: never = mood
      return exhaustive
    }
  }
}

export const renderMouth = (mood: BearMood) => {
  const renderLine = (d: string) => (
    <path data-part="mouth" d={d} className={INK_STROKE} strokeWidth={3} strokeLinecap="round" />
  )

  switch (mood) {
    case 'calm':
      return renderLine('M51 87 Q60 94 69 87')
    case 'grumpy':
      return renderLine('M52 91 Q60 87 68 91')
    case 'angry':
      return renderLine('M50 93 Q60 85 70 93')
    case 'furious':
      return (
        <g data-part="mouth">
          <ellipse cx={60} cy={90} rx={10} ry={8} className="fill-bear-blue-900" />
          <path d="M52 84 L55 89 L58 84 Z M62 84 L65 89 L68 84 Z" className="fill-bear-blue-100" />
        </g>
      )
    case 'happy':
      return <path data-part="mouth" d="M48 86 Q60 102 72 86 Z" className="fill-bear-blue-900" />
    default: {
      const exhaustive: never = mood
      return exhaustive
    }
  }
}

export const renderCheeks = (mood: BearMood) => {
  switch (mood) {
    case 'calm':
    case 'grumpy':
    case 'happy':
      return null
    case 'angry':
    case 'furious':
      return (
        <g
          data-part="cheeks"
          className={cn('fill-bear-cheek', mood === 'angry' ? 'opacity-70' : 'opacity-100')}
        >
          <ellipse cx={36} cy={78} rx={6} ry={4} />
          <ellipse cx={84} cy={78} rx={6} ry={4} />
        </g>
      )
    default: {
      const exhaustive: never = mood
      return exhaustive
    }
  }
}

export const renderSteam = (mood: BearMood) => {
  switch (mood) {
    case 'calm':
    case 'grumpy':
    case 'happy':
      return null
    case 'angry':
    case 'furious':
      return (
        <g data-part="steam" className="fill-bear-steam">
          {STEAM_PUFFS.map((puff) => (
            <circle
              key={`${puff.x}-${puff.y}`}
              cx={puff.x}
              cy={puff.y}
              r={puff.r}
              className={cn('animate-bear-steam', LOOPED_PART, puff.delayClass)}
            />
          ))}
        </g>
      )
    default: {
      const exhaustive: never = mood
      return exhaustive
    }
  }
}

export const renderSparkles = (mood: BearMood) => {
  if (mood !== 'happy') return null

  return (
    <g className="fill-bear-sparkle">
      {SPARKLES.map(({ x, y, delayClass }) => (
        <path
          key={`${x}-${y}`}
          data-part="sparkle"
          d={`M${x} ${y - 6} L${x + 1.5} ${y - 1.5} L${x + 6} ${y} L${x + 1.5} ${y + 1.5} L${x} ${y + 6} L${x - 1.5} ${y + 1.5} L${x - 6} ${y} L${x - 1.5} ${y - 1.5} Z`}
          className={cn('animate-bear-sparkle opacity-0', LOOPED_PART, delayClass)}
        />
      ))}
    </g>
  )
}
