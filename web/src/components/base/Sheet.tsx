import type { ComponentProps } from 'react'
import {
  Sheet as ShadcnSheet,
  SheetClose as ShadcnSheetClose,
  SheetContent as ShadcnSheetContent,
  SheetDescription as ShadcnSheetDescription,
  SheetHeader as ShadcnSheetHeader,
  SheetTitle as ShadcnSheetTitle,
} from '@shadcn/components/ui/sheet'
import { cn } from '@shared/utils/cn'

export type SheetProps = ComponentProps<typeof ShadcnSheet>
export function Sheet(props: SheetProps) {
  return <ShadcnSheet {...props} />
}

export type SheetContentProps = ComponentProps<typeof ShadcnSheetContent>
// Wider than the vendored default: a drawer here holds diffs.
export function SheetContent({ className, ...props }: SheetContentProps) {
  return (
    <ShadcnSheetContent className={cn('bg-card w-full gap-0 sm:max-w-3xl', className)} {...props} />
  )
}

export type SheetHeaderProps = ComponentProps<typeof ShadcnSheetHeader>
export function SheetHeader({ className, ...props }: SheetHeaderProps) {
  return <ShadcnSheetHeader className={cn('border-b pr-12', className)} {...props} />
}

export type SheetTitleProps = ComponentProps<typeof ShadcnSheetTitle>
export function SheetTitle(props: SheetTitleProps) {
  return <ShadcnSheetTitle {...props} />
}

export type SheetDescriptionProps = ComponentProps<typeof ShadcnSheetDescription>
export function SheetDescription(props: SheetDescriptionProps) {
  return <ShadcnSheetDescription {...props} />
}

export type SheetCloseProps = ComponentProps<typeof ShadcnSheetClose>
export function SheetClose(props: SheetCloseProps) {
  return <ShadcnSheetClose {...props} />
}
