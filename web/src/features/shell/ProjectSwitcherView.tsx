import { Label } from '@components/base/Label'
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from '@components/base/Select'
import { Text } from '@components/base/Text'

export type ProjectOption = { path: string; name: string }

export type ProjectSwitcherViewProps = {
  currentName: string
  selectedPath: string
  projects: ProjectOption[]
  disabled: boolean
  errorMessage: string | undefined
  onSelect: (path: string) => void
}

export const ProjectSwitcherView = ({
  currentName,
  selectedPath,
  projects,
  disabled,
  errorMessage,
  onSelect,
}: ProjectSwitcherViewProps) => (
  <div className="flex flex-col gap-1 pt-4">
    <Label htmlFor="project-switcher">Project</Label>
    <Select value={selectedPath} onValueChange={onSelect} disabled={disabled}>
      <SelectTrigger id="project-switcher" className="w-full">
        <SelectValue placeholder={currentName} />
      </SelectTrigger>
      <SelectContent>
        {projects.map((project) => (
          <SelectItem key={project.path} value={project.path}>
            {project.name}
          </SelectItem>
        ))}
      </SelectContent>
    </Select>
    {errorMessage && (
      <Text variant="caption" color="destructive" role="alert">
        {errorMessage}
      </Text>
    )}
  </div>
)
