import { Outlet } from '@tanstack/react-router'
import { AppShellView } from '@components/composite/layout/AppShellView'
import { SidebarView } from '@components/composite/layout/SidebarView'
import { useGetProjectsQuery, useSelectProjectMutation } from '@api/apiLogic'
import { errorMessage } from '@shared/utils/queryState'
import { HeaderBearController } from './HeaderBearController'
import { ProjectSwitcherView } from './ProjectSwitcherView'
import { SIDEBAR_ITEMS } from './consts'

export const AppShellController = () => {
  const projects = useGetProjectsQuery()
  const [selectProject, selection] = useSelectProjectMutation()

  const current = projects.data?.current
  const known = projects.data?.projects ?? []
  const selectedPath =
    known.find(
      (project) =>
        project.path === current?.root || project.localPaths.includes(current?.root ?? '')
    )?.path ?? ''

  const handleSelect = (root: string) => selectProject({ root })

  const switcherError = projects.error
    ? errorMessage(projects.error)
    : selection.isError
      ? errorMessage(selection.error)
      : undefined

  const renderSwitcher = () => (
    <ProjectSwitcherView
      currentName={current?.name ?? 'Loading...'}
      selectedPath={selectedPath}
      projects={known.map((project) => ({ path: project.path, name: project.name }))}
      disabled={projects.isLoading || selection.isLoading}
      errorMessage={switcherError}
      onSelect={handleSelect}
    />
  )

  return (
    <AppShellView
      sidebar={
        <SidebarView
          items={SIDEBAR_ITEMS}
          brand={<HeaderBearController />}
          footer={renderSwitcher()}
        />
      }
    >
      <Outlet />
    </AppShellView>
  )
}
