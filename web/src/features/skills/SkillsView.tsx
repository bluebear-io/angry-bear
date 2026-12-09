import { Heading } from '@components/base/Heading'
import { DataTableView } from '@components/composite/dataTable/DataTableView'
import { PageHeaderView } from '@components/composite/display/PageHeaderView'
import { QueryStateView } from '@components/composite/display/QueryStateView'
import { StateMessageView } from '@components/composite/display/StateMessageView'
import { SKILL_COLUMNS } from './skillColumns'
import type { QueryState } from '@shared/utils/queryState'
import type { SkillSection } from './types'

export type SkillsViewProps = {
  sections: QueryState<SkillSection[]>
}

export const SkillsView = ({ sections }: SkillsViewProps) => {
  const renderSection = (section: SkillSection) => (
    <section key={section.project} aria-label={section.name} className="flex flex-col gap-2">
      <Heading as="h2" variant="h4">
        {section.name}
      </Heading>
      {section.rows.length === 0 ? (
        <StateMessageView kind="empty" message="No skills discovered for this project." />
      ) : (
        <DataTableView
          columns={SKILL_COLUMNS}
          rows={section.rows}
          getRowKey={(row) => `${row.project}/${row.name}`}
        />
      )}
    </section>
  )

  return (
    <div className="flex flex-col gap-4">
      <PageHeaderView
        title="Skills"
        description="Skills discovered for each project the filter selects, with the agents that have loaded them."
      />
      <QueryStateView
        state={sections}
        loadingMessage="Loading skills..."
        emptyMessage="No skills discovered. Add skill paths in Settings."
        isEmpty={(items) => items.every((section) => section.rows.length === 0)}
      >
        {(items) => <div className="flex flex-col gap-6">{items.map(renderSection)}</div>}
      </QueryStateView>
    </div>
  )
}
