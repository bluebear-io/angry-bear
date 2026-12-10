import type { ComponentProps } from 'react'
import { Input as ShadcnInput } from '@shadcn/components/ui/input'
import { cn } from '@shared/utils/cn'

export type InputProps = ComponentProps<typeof ShadcnInput>
export function Input({ className, ...props }: InputProps) {
  return <ShadcnInput className={cn('bg-background dark:bg-background', className)} {...props} />
}
