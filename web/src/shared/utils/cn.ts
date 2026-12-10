import { clsx, type ClassValue } from 'clsx'
import { twMerge } from 'tailwind-merge'

// Merge conditional class lists and resolve conflicting Tailwind utilities
// (later wins). The app-wide className helper.
export const cn = (...inputs: ClassValue[]): string => twMerge(clsx(inputs))
