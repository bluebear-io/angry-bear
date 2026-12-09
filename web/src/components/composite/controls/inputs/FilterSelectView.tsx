import { ALL_FILTER_VALUE } from './consts'
import { Label } from '@components/base/Label'
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from '@components/base/Select'
import { cn } from '@shared/utils/cn'

export type FilterOption = { value: string; label: string; disabled?: boolean }

export type FilterSelectViewProps = {
  id: string
  label: string
  value: string
  options: FilterOption[]
  // The label of the option that selects everything; without it there is none.
  allLabel?: string
  triggerClassName?: string
  onChange: (value: string) => void
}

export const FilterSelectView = ({
  id,
  label,
  value,
  options,
  allLabel,
  triggerClassName,
  onChange,
}: FilterSelectViewProps) => (
  <div className="flex flex-col gap-1">
    <Label htmlFor={id}>{label}</Label>
    <Select value={value} onValueChange={onChange}>
      <SelectTrigger id={id} variant="filter" className={cn('w-36', triggerClassName)}>
        <SelectValue />
      </SelectTrigger>
      <SelectContent>
        {allLabel !== undefined && <SelectItem value={ALL_FILTER_VALUE}>{allLabel}</SelectItem>}
        {options.map((option) => (
          <SelectItem key={option.value} value={option.value} disabled={option.disabled}>
            {option.label}
          </SelectItem>
        ))}
      </SelectContent>
    </Select>
  </div>
)
