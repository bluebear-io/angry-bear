import { createFileRoute } from '@tanstack/react-router'
import { Heading } from '@components/base/Heading'

export const Route = createFileRoute('/')({
  component: () => <Heading variant="h2">Runs</Heading>,
})
