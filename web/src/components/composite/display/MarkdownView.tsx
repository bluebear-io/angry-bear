import Markdown from 'react-markdown'
import { Heading } from '@components/base/Heading'
import { Text } from '@components/base/Text'
import { cn } from '@shared/utils/cn'
import remarkGfm from 'remark-gfm'
import type { Components } from 'react-markdown'

export type MarkdownViewProps = {
  markdown: string
}

// Raw HTML in the source is never rendered: react-markdown drops it without
// rehype-raw, which this view leaves out on purpose.
const COMPONENTS: Components = {
  h1: ({ children }) => (
    <Heading as="h1" variant="h2" className="mt-6 mb-3 first:mt-0">
      {children}
    </Heading>
  ),
  h2: ({ children }) => (
    <Heading as="h2" variant="h3" className="mt-6 mb-3 border-b pb-1 first:mt-0">
      {children}
    </Heading>
  ),
  h3: ({ children }) => (
    <Heading as="h3" variant="h4" className="mt-5 mb-2 first:mt-0">
      {children}
    </Heading>
  ),
  h4: ({ children }) => (
    <Heading as="h4" variant="h4" className="mt-4 mb-2 text-base first:mt-0">
      {children}
    </Heading>
  ),
  p: ({ children }) => (
    <Text variant="bodySmall" className="my-3 leading-relaxed">
      {children}
    </Text>
  ),
  a: ({ href, title, children }) => (
    <a href={href} title={title} className="text-primary underline-offset-2 hover:underline">
      {children}
    </a>
  ),
  ul: ({ children }) => <ul className="my-3 list-disc space-y-1 pl-6">{children}</ul>,
  ol: ({ children, start }) => (
    <ol start={start} className="my-3 list-decimal space-y-1 pl-6">
      {children}
    </ol>
  ),
  blockquote: ({ children }) => (
    <blockquote className="text-muted-foreground my-3 border-l-4 pl-4 italic">
      {children}
    </blockquote>
  ),
  pre: ({ children }) => (
    <pre className="bg-muted my-3 overflow-x-auto rounded-md p-4 font-mono text-xs leading-relaxed [&_code]:bg-transparent [&_code]:p-0">
      {children}
    </pre>
  ),
  code: ({ children, className }) => (
    <code className={cn('bg-muted rounded px-1 py-0.5 font-mono text-[0.85em]', className)}>
      {children}
    </code>
  ),
  table: ({ children }) => (
    <div className="my-3 overflow-x-auto">
      <table className="w-full border-collapse text-left">{children}</table>
    </div>
  ),
  th: ({ children }) => <th className="border px-3 py-1.5 font-semibold">{children}</th>,
  td: ({ children }) => <td className="border px-3 py-1.5 align-top">{children}</td>,
  hr: () => <hr className="my-6" />,
}

export const MarkdownView = ({ markdown }: MarkdownViewProps) => (
  <div className="text-foreground text-sm break-words">
    <Markdown remarkPlugins={[remarkGfm]} components={COMPONENTS}>
      {markdown}
    </Markdown>
  </div>
)
