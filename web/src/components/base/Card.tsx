import type { ComponentProps } from 'react'
import {
  Card as ShadcnCard,
  CardHeader as ShadcnCardHeader,
  CardFooter as ShadcnCardFooter,
  CardTitle as ShadcnCardTitle,
  CardAction as ShadcnCardAction,
  CardDescription as ShadcnCardDescription,
  CardContent as ShadcnCardContent,
} from '@shadcn/components/ui/card'

export type CardProps = ComponentProps<typeof ShadcnCard>
export function Card(props: CardProps) {
  return <ShadcnCard {...props} />
}

export type CardHeaderProps = ComponentProps<typeof ShadcnCardHeader>
export function CardHeader(props: CardHeaderProps) {
  return <ShadcnCardHeader {...props} />
}

export type CardFooterProps = ComponentProps<typeof ShadcnCardFooter>
export function CardFooter(props: CardFooterProps) {
  return <ShadcnCardFooter {...props} />
}

export type CardTitleProps = ComponentProps<typeof ShadcnCardTitle>
export function CardTitle(props: CardTitleProps) {
  return <ShadcnCardTitle {...props} />
}

export type CardActionProps = ComponentProps<typeof ShadcnCardAction>
export function CardAction(props: CardActionProps) {
  return <ShadcnCardAction {...props} />
}

export type CardDescriptionProps = ComponentProps<typeof ShadcnCardDescription>
export function CardDescription(props: CardDescriptionProps) {
  return <ShadcnCardDescription {...props} />
}

export type CardContentProps = ComponentProps<typeof ShadcnCardContent>
export function CardContent(props: CardContentProps) {
  return <ShadcnCardContent {...props} />
}
