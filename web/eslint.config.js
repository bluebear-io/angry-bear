import js from '@eslint/js'
import globals from 'globals'
import reactHooks from 'eslint-plugin-react-hooks'
import reactRefresh from 'eslint-plugin-react-refresh'
import tseslint from 'typescript-eslint'
import boundaries from 'eslint-plugin-boundaries'
import { defineConfig, globalIgnores } from 'eslint/config'

// Design-system syntax bans, shared by the app-wide block and the
// stricter *View.tsx block. Kept in one const because a later flat-config block
// REPLACES (does not merge) no-restricted-syntax, so the View block must re-list
// these alongside its extra rule.
const designSystemSyntax = [
  {
    selector: 'JSXOpeningElement[name.name=/^(button|span|p|h[1-6]|label|input|select|textarea)$/]',
    message:
      'Use a @components/base primitive (Button, Text, Heading, Label, Input, Select) instead of a raw HTML tag — raw tags carry no design tokens. See frontend-coding-standards → Use base components.',
  },
  {
    selector: "JSXAttribute[name.name='style']",
    message:
      'No inline style prop — style with Tailwind utility classes / design tokens. See frontend-coding-standards → Design system.',
  },
  {
    selector: 'Literal[value=/(#[0-9a-fA-F]{3,8}\\b)|(\\b(rgb|hsl)a?\\()/]',
    message:
      'No raw hex/rgb/hsl color (incl. Tailwind arbitrary values like bg-[#fff]) — use a design-system color token (--color-*). Official brand-logo SVG fills are the only sanctioned exception; opt out per line with `// eslint-disable-next-line no-restricted-syntax -- official brand color`.',
  },
]

export default defineConfig([
  globalIgnores(['dist', 'src/routeTree.gen.ts']),
  {
    files: ['**/*.{ts,tsx}'],
    extends: [
      js.configs.recommended,
      tseslint.configs.recommended,
      reactHooks.configs.flat.recommended,
      reactRefresh.configs.vite,
    ],
    languageOptions: {
      globals: globals.browser,
    },
    rules: {
      // @shadcn primitives are internal to the design system. App code must go
      // through the wrappers in @components/base instead of importing shadcn directly.
      'no-restricted-imports': [
        'error',
        {
          patterns: [
            {
              group: ['@shadcn/*'],
              message:
                'Import from @components/base instead. @shadcn is internal to the design system.',
            },
            {
              group: ['../../../**'],
              message:
                'No deep relative climbs (../../..) — use a path alias (@features/*, @shared/*, @components/*, …).',
            },
            {
              group: ['axios'],
              message:
                'No direct HTTP client — data fetching goes through @api (RTK Query), never axios/fetch in components.',
            },
          ],
        },
      ],
      // Seeding prop-derived state via a guarded useEffect (the wizard/dialog
      // "seed from a resumed/loaded record" pattern) is allowed app-wide.
      'react-hooks/set-state-in-effect': 'off',
      // Arrow consts, not function declarations, for components/hooks/
      // handlers. Applied app-wide (vendored shadcn is exempt below); the existing
      // function declarations are grandfathered in eslint-suppressions.json.
      'func-style': ['error', 'expression'],
      // Never console.* directly. Vendored shadcn is exempt below.
      'no-console': 'error',
    },
  },
  {
    // TypeScript house-style: no `any`, no non-null `!` assertions
    // (recommended sets no-explicit-any to warn; we make both errors). No
    // type-aware rules, so lint stays fast. `import type` / no-`enum` are already
    // enforced by tsconfig's verbatimModuleSyntax / erasableSyntaxOnly;
    // exhaustive-switch stays review-enforced (the skill's manual `never` default).
    files: ['src/**/*.{ts,tsx}'],
    rules: {
      '@typescript-eslint/no-explicit-any': 'error',
      '@typescript-eslint/no-non-null-assertion': 'error',
    },
  },
  {
    // Tests assert presence with `!` (idiomatic in test code). The design-system
    // syntax exemption for tests is done via the `ignores` on the blocks below
    // (a rule set here would be overridden by those later same-glob blocks).
    files: ['**/*.test.{ts,tsx}'],
    rules: {
      '@typescript-eslint/no-non-null-assertion': 'off',
    },
  },
  {
    // Design-system enforcement. App/feature code composes from
    // @components/base — never raw HTML tags (which carry no design tokens) or
    // inline styles. base/ and libs/shadcn/ are the design system's own
    // internals, and test files render raw markup in fixtures, so all are exempt.
    // Blocks (`error`); the pre-existing violations are grandfathered in
    // eslint-suppressions.json so only NEW ones fail. A deliberate per-line
    // escape hatch is `// eslint-disable-next-line no-restricted-syntax -- reason`.
    files: ['**/*.{ts,tsx}'],
    ignores: ['src/components/base/**', 'src/libs/shadcn/**', '**/*.test.{ts,tsx}'],
    rules: {
      'no-restricted-syntax': ['error', ...designSystemSyntax],
    },
  },
  {
    // Smart/UI split: a *View.tsx is presentational — RTK Query hooks
    // (use*Query / use*Mutation) belong in its paired *Controller. A later
    // flat-config block replaces (doesn't merge) no-restricted-syntax, so the
    // design-system bans are re-listed here alongside the query-hook ban.
    files: ['src/**/*View.tsx'],
    rules: {
      'no-restricted-syntax': [
        'error',
        ...designSystemSyntax,
        {
          selector: 'CallExpression[callee.name=/^use[A-Z][A-Za-z]*(Query|Mutation)$/]',
          message:
            'Views are presentational — call RTK Query hooks in the paired *Controller and pass data/handlers down as props, not in the View.',
        },
      ],
    },
  },
  {
    // consts.ts holds values/static data only — functions/validators
    // belong in a sibling utils.ts. Re-lists the design-system bans because a
    // later flat-config block replaces (doesn't merge) no-restricted-syntax.
    files: ['**/consts.ts'],
    rules: {
      'no-restricted-syntax': [
        'error',
        ...designSystemSyntax,
        {
          selector: 'ExportNamedDeclaration > FunctionDeclaration',
          message:
            'consts.ts holds values only — move functions/validators to a sibling utils.ts. See frontend-coding-standards → Feature-based modular structure.',
        },
        {
          selector:
            'ExportNamedDeclaration > VariableDeclaration > VariableDeclarator > :matches(ArrowFunctionExpression, FunctionExpression)',
          message:
            'consts.ts holds values only — move functions/validators to a sibling utils.ts. See frontend-coding-standards → Feature-based modular structure.',
        },
      ],
    },
  },
  {
    // Components/features never call fetch directly — data fetching
    // goes through @api (RTK Query) hooks. (@api may use fetch.)
    files: ['src/features/**', 'src/components/**'],
    rules: {
      'no-restricted-globals': [
        'error',
        {
          name: 'fetch',
          message:
            'Components must not call fetch directly — use an @api (RTK Query) hook. See frontend-coding-standards → API layer.',
        },
      ],
    },
  },
  {
    // The design-system wrappers and shadcn's own source are the only places
    // allowed to import @shadcn directly. They're also shadcn-generated
    // primitives, so — like libs/shadcn — they follow shadcn's function-
    // declaration style rather than our arrow-const convention.
    files: ['src/components/base/**', 'src/libs/shadcn/**'],
    rules: {
      'no-restricted-imports': 'off',
      'func-style': 'off',
    },
  },
  {
    // Module-boundary enforcement: layer dependency direction and
    // cross-feature isolation. eslint-plugin-boundaries classifies each file by
    // src/ area; the TS-path resolver lets @alias imports resolve to their
    // element type. Intentional cross-feature compositions (a layout/tab mounting
    // another feature's entry Controller) opt out per line.
    files: ['src/**/*.{ts,tsx}'],
    plugins: { boundaries },
    settings: {
      'import/resolver': {
        typescript: { alwaysTryTypes: true, project: './tsconfig.json' },
      },
      'boundaries/elements': [
        { type: 'shadcn', mode: 'folder', pattern: 'src/libs/shadcn' },
        { type: 'base', mode: 'folder', pattern: 'src/components/base' },
        { type: 'composite', mode: 'folder', pattern: 'src/components/composite' },
        { type: 'api', mode: 'folder', pattern: 'src/api' },
        { type: 'store', mode: 'folder', pattern: 'src/store' },
        { type: 'shared', mode: 'folder', pattern: 'src/shared' },
        { type: 'app', mode: 'folder', pattern: 'src/app' },
        { type: 'routes', mode: 'folder', pattern: 'src/routes' },
        { type: 'feature', mode: 'folder', pattern: 'src/features/*', capture: ['name'] },
      ],
    },
    rules: {
      'boundaries/dependencies': [
        'error',
        {
          default: 'allow',
          rules: [
            {
              from: [{ type: 'feature' }],
              allow: [{ to: { type: 'feature', captured: { name: '{{from.captured.name}}' } } }],
            },
            {
              from: [{ type: 'feature' }],
              disallow: [{ to: { type: 'feature' } }],
              message: 'No cross-feature imports — lift shared code to @shared or @components.',
            },
            {
              from: [{ type: ['shared', 'api', 'store', 'base', 'composite'] }],
              disallow: [{ to: { type: ['feature', 'routes', 'app'] } }],
              message:
                'Wrong dependency direction — lower layers must not import features/routes/app.',
            },
          ],
        },
      ],
    },
  },
  {
    // primitives export cva variants, and the @components/base wrappers re-export
    // those same cva variants (badgeVariants, tabsListVariants) and the sidebar
    // hook alongside their component wrappers — all intentional, so Fast Refresh's
    // single-export rule doesn't apply.
    files: ['src/routes/**', 'src/libs/shadcn/**', 'src/components/base/**'],
    rules: {
      'react-refresh/only-export-components': 'off',
    },
  },
  {
    // React Cosmos fixtures default-export a map of fixtures (a non-component
    // value), often alongside a local demo component, so Fast Refresh's
    // single-component-export rule doesn't apply.
    files: ['**/*.fixture.tsx'],
    rules: {
      'react-refresh/only-export-components': 'off',
    },
  },
  {
    // Test files and the shared test harness export helpers/stores/constants
    // alongside any wrapper components — they are never HMR entry points, so Fast
    // Refresh's single-component-export rule doesn't apply.
    files: ['**/*.{test,spec}.{ts,tsx}', 'src/test/**'],
    rules: {
      'react-refresh/only-export-components': 'off',
    },
  },
  {
    // Vendored shadcn primitives carry upstream patterns (e.g. use-mobile calls
    // setState in an effect) that trip strict react-hooks rules. We don't
    // hand-edit vendored code, so relax that rule for the shadcn tree only.
    files: ['src/libs/shadcn/**'],
    rules: {
      'react-hooks/set-state-in-effect': 'off',
      'func-style': 'off',
      'no-console': 'off',
    },
  },
])
