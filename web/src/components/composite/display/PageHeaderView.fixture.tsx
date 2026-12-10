import { Button } from '@components/base/Button'
import { PageHeaderView } from './PageHeaderView'

export default {
  Title: <PageHeaderView title="Events" />,
  WithDescriptionAndActions: (
    <PageHeaderView
      title="Events"
      description="Hook activity for this project."
      actions={<Button variant="outline">Clear</Button>}
    />
  ),
}
