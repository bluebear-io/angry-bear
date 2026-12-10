import { Link } from '@tanstack/react-router'
import { Card, CardContent } from '@components/base/Card'
import { Text } from '@components/base/Text'
import { MarkdownView } from '@components/composite/display/MarkdownView'
import { PageHeaderView } from '@components/composite/display/PageHeaderView'
import { QueryStateView } from '@components/composite/display/QueryStateView'
import type { QueryState } from '@shared/utils/queryState'
import type { SkillPage } from '../types'

export type SkillDetailViewProps = {
  name: string
  // Ready with null means the page was opened without a project.
  page: QueryState<SkillPage | null>
}

export const SkillDetailView = ({ name, page }: SkillDetailViewProps) => {
  const renderPage = (data: SkillPage | null) => {
    if (data === null) return null
    return (
      <div className="flex flex-col gap-4">
        <PageHeaderView title={data.name} description={data.description || undefined} />
        <div className="flex flex-wrap items-center gap-x-4 gap-y-1">
          <Text variant="bodySmall">
            <Text as="span" variant="bodySmall" color="muted">
              Project{' '}
            </Text>
            <Text as="span" variant="bodySmall" weight="medium">
              {data.projectLabel}
            </Text>
          </Text>
          <Link
            to="/projects/$key"
            params={{ key: data.project }}
            className="text-primary text-sm hover:underline"
          >
            Edit checks on the project page
          </Link>
        </div>
        <Card>
          <CardContent>
            <MarkdownView markdown={data.markdown} />
          </CardContent>
        </Card>
      </div>
    )
  }

  return (
    <div className="flex flex-col gap-4">
      <Link to="/skills" className="text-muted-foreground text-sm hover:underline">
        Back to skills
      </Link>
      <QueryStateView
        state={page}
        loadingMessage={`Loading ${name}...`}
        emptyMessage={`Open ${name} from the Skills page to see it.`}
        isEmpty={(data) => data === null}
      >
        {renderPage}
      </QueryStateView>
    </div>
  )
}
