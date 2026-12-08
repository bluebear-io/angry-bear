import { ProjectSwitcherView } from './ProjectSwitcherView'

const projects = [
  { path: '/work/angry-bear', name: 'angry-bear' },
  { path: '/work/blueden', name: 'blueden' },
]

export default {
  Default: (
    <div className="w-56">
      <ProjectSwitcherView
        currentName="angry-bear"
        selectedPath="/work/angry-bear"
        projects={projects}
        disabled={false}
        errorMessage={undefined}
        onSelect={() => {}}
      />
    </div>
  ),
  Failed: (
    <div className="w-56">
      <ProjectSwitcherView
        currentName="angry-bear"
        selectedPath="/work/angry-bear"
        projects={projects}
        disabled={false}
        errorMessage="root is not a directory"
        onSelect={() => {}}
      />
    </div>
  ),
}
