import type { ReactNode } from 'react'
import '@app/index.css'

// Cosmos applies this to every fixture. Importing the app stylesheet gives fixtures the real
// Tailwind utilities and design tokens; the .dark wrapper matches the app, which is dark only.
type CosmosDecoratorProps = {
  children: ReactNode
}

const CosmosDecorator = ({ children }: CosmosDecoratorProps) => (
  <div className="dark bg-background text-foreground min-h-screen p-8">{children}</div>
)

export default CosmosDecorator
