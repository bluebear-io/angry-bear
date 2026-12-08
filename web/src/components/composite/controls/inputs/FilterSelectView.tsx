import { ALL_FILTER_VALUE } from './consts'
import { Label } from '@components/base/Label'
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from '@components/base/Select'

export type FilterSelectViewProps = {
  id: string
  label: string
  value: string
  options: string[]
  onChange: (value: string) => void
}

export const FilterSelectView = ({
  id,
  label,
  value,
  options,
  onChange,
}: FilterSelectViewProps) => (
  <div className="flex flex-col gap-1">
    <Label htmlFor={id}>{label}</Label>
    <Select value={value} onValueChange={onChange}>
      <SelectTrigger id={id} variant="filter" className="w-36">
        <SelectValue />
      </SelectTrigger>
      <SelectContent>
        <SelectItem value={ALL_FILTER_VALUE}>All</SelectItem>
        {options.map((option) => (
          <SelectItem key={option} value={option}>
            {option}
          </SelectItem>
        ))}
      </SelectContent>
    </Select>
  </div>
)
