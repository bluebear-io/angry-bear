import type { ComponentProps } from 'react'
import {
  Select as ShadcnSelect,
  SelectContent as ShadcnSelectContent,
  SelectGroup as ShadcnSelectGroup,
  SelectItem as ShadcnSelectItem,
  SelectLabel as ShadcnSelectLabel,
  SelectScrollDownButton as ShadcnSelectScrollDownButton,
  SelectScrollUpButton as ShadcnSelectScrollUpButton,
  SelectSeparator as ShadcnSelectSeparator,
  SelectTrigger as ShadcnSelectTrigger,
  SelectValue as ShadcnSelectValue,
} from '@shadcn/components/ui/select'
import { cn } from '@shared/utils/cn'
import { INTERACTIVE_CURSOR_CLASS } from './interactiveCursorClass'

type SelectVariant = 'default' | 'filter'

export type SelectProps = ComponentProps<typeof ShadcnSelect>
export function Select(props: SelectProps) {
  return <ShadcnSelect {...props} />
}

export type SelectContentProps = ComponentProps<typeof ShadcnSelectContent>
export function SelectContent({ className, ...props }: SelectContentProps) {
  return <ShadcnSelectContent className={cn('scrollbar-visible z-[80]', className)} {...props} />
}

export type SelectGroupProps = ComponentProps<typeof ShadcnSelectGroup>
export function SelectGroup(props: SelectGroupProps) {
  return <ShadcnSelectGroup {...props} />
}

export type SelectItemProps = ComponentProps<typeof ShadcnSelectItem> & {
  variant?: SelectVariant
}
export function SelectItem({ className, variant = 'default', ...props }: SelectItemProps) {
  return (
    <ShadcnSelectItem
      className={cn(
        INTERACTIVE_CURSOR_CLASS,
        'focus:bg-hover',
        variant === 'filter' &&
          'hover:bg-hover hover:text-accent-foreground dark:hover:bg-zinc-800',
        className
      )}
      {...props}
    />
  )
}

export type SelectLabelProps = ComponentProps<typeof ShadcnSelectLabel>
export function SelectLabel(props: SelectLabelProps) {
  return <ShadcnSelectLabel {...props} />
}

export type SelectScrollDownButtonProps = ComponentProps<typeof ShadcnSelectScrollDownButton>
export function SelectScrollDownButton(props: SelectScrollDownButtonProps) {
  return <ShadcnSelectScrollDownButton {...props} />
}

export type SelectScrollUpButtonProps = ComponentProps<typeof ShadcnSelectScrollUpButton>
export function SelectScrollUpButton(props: SelectScrollUpButtonProps) {
  return <ShadcnSelectScrollUpButton {...props} />
}

export type SelectSeparatorProps = ComponentProps<typeof ShadcnSelectSeparator>
export function SelectSeparator(props: SelectSeparatorProps) {
  return <ShadcnSelectSeparator {...props} />
}

export type SelectTriggerProps = ComponentProps<typeof ShadcnSelectTrigger> & {
  variant?: SelectVariant
}
export function SelectTrigger({ className, variant = 'default', ...props }: SelectTriggerProps) {
  return (
    <ShadcnSelectTrigger
      className={cn(
        'bg-background dark:bg-background',
        variant === 'filter' && 'h-9 text-sm hover:bg-hover dark:hover:bg-zinc-800',
        className
      )}
      {...props}
    />
  )
}

export type SelectValueProps = ComponentProps<typeof ShadcnSelectValue>
export function SelectValue(props: SelectValueProps) {
  return <ShadcnSelectValue {...props} />
}
