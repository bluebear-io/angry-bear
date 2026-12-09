import { apiBase } from '@api/apiBase'
import { logger } from '@shared/utils/logger'
import type { Rule, RuleGroup } from '@api/apiTypes'

const withIndexes = (rules: Rule[]): Rule[] => rules.map((rule, index) => ({ ...rule, index }))

type RulesRecipe = (rules: Rule[]) => Rule[]

type RuleMutationApi = {
  dispatch: (action: unknown) => unknown
  getState: () => unknown
  queryFulfilled: Promise<{ data: RuleGroup }>
}

// A rule edit touches one project; every cached rules list that holds that
// project's group is patched, then replaced with the server's group.
const editRules = async (
  { dispatch, getState, queryFulfilled }: RuleMutationApi,
  project: string,
  recipe: RulesRecipe,
  failure: string
): Promise<void> => {
  const { util } = apiBase
  const args = util.selectCachedArgsForQuery(
    getState() as Parameters<typeof util.selectCachedArgsForQuery>[0],
    'getRules'
  )
  const patchGroup = (update: RulesRecipe) =>
    args.map(
      (arg) =>
        dispatch(
          util.updateQueryData('getRules', arg, (draft) => {
            const group = draft.find((candidate) => candidate.project === project)
            if (group) group.rules = update(group.rules)
          })
        ) as { undo: () => void }
    )
  const patches = patchGroup(recipe)
  try {
    const { data } = await queryFulfilled
    patchGroup(() => data.rules)
  } catch (error) {
    for (const patch of patches) patch.undo()
    logger.error(failure, error)
  }
}

export const apiLogic = apiBase.enhanceEndpoints({
  addTagTypes: [
    'Projects',
    'Agents',
    'Events',
    'Runs',
    'RunDetail',
    'CheckerReview',
    'Anger',
    'Skills',
    'Rules',
    'Settings',
    'ProjectChecks',
    'ProjectContext',
  ],
  endpoints: {
    getProjects: { providesTags: ['Projects'] },
    getAgents: { providesTags: ['Agents'] },
    getProjectContext: {
      providesTags: (_result, _error, key) => [{ type: 'ProjectContext', id: key }],
    },
    setProjectContext: {
      invalidatesTags: (_result, error, { key }) =>
        error ? [] : [{ type: 'ProjectContext', id: key }],
    },
    getProjectChecks: {
      providesTags: (_result, _error, key) => [{ type: 'ProjectChecks', id: key }],
    },
    // A check is a pair of rules: the skill and rule lists show it too.
    saveProjectCheck: {
      invalidatesTags: (_result, error, { key }) =>
        error ? [] : [{ type: 'ProjectChecks', id: key }, 'Rules', 'Skills'],
    },
    deleteProjectCheck: {
      invalidatesTags: (_result, error, { key }) =>
        error ? [] : [{ type: 'ProjectChecks', id: key }, 'Rules', 'Skills'],
    },
    // Skipping a project hides its data from every filtered view.
    setProjectSkipped: {
      invalidatesTags: (_result, error) =>
        error ? [] : ['Projects', 'Skills', 'Rules', 'Settings', 'Events', 'Runs', 'Anger'],
      onQueryStarted: async ({ key, skipped }, { dispatch, getState, queryFulfilled }) => {
        const { util, endpoints } = apiBase
        const state = getState() as Parameters<typeof util.selectCachedArgsForQuery>[0]
        const setSkipped = (arg: void, value: boolean) =>
          dispatch(
            util.updateQueryData('getProjects', arg, (draft) => {
              const project = draft.find((candidate) => candidate.key === key)
              if (project) project.skipped = value
            })
          )
        // Restored by key, not by patch inverse: a refetch may have reordered the list.
        const previous = util.selectCachedArgsForQuery(state, 'getProjects').map((arg) => ({
          arg,
          skipped: endpoints.getProjects
            .select(arg)(state)
            .data?.find((project) => project.key === key)?.skipped,
        }))
        for (const { arg } of previous) setSkipped(arg, skipped)
        try {
          await queryFulfilled
        } catch (error) {
          for (const entry of previous) {
            if (entry.skipped !== undefined) setSkipped(entry.arg, entry.skipped)
          }
          logger.error('Failed to change whether a project is skipped', error)
        }
      },
    },
    getSkills: { providesTags: ['Skills'] },
    getSkillContent: { providesTags: ['Skills'] },
    getRules: { providesTags: ['Rules'] },
    getEvents: { providesTags: ['Events'] },
    getSettings: { providesTags: ['Settings'] },
    getJudgeRuns: { providesTags: ['Runs'] },
    getJudgeRun: { providesTags: (_result, _error, id) => [{ type: 'RunDetail', id }] },
    getJudgeCheckerReview: {
      providesTags: (_result, _error, { runId }) => [
        { type: 'RunDetail', id: runId },
        { type: 'CheckerReview', id: runId },
      ],
    },
    getAnger: {
      providesTags: ['Anger'],
      // Logged here, once per request, rather than by each bear that reads the query.
      onQueryStarted: async (_arg, { queryFulfilled }) => {
        try {
          await queryFulfilled
        } catch (error) {
          logger.error('Failed to load the bear anger', error)
        }
      },
    },
    addRule: {
      onQueryStarted: (arg, api) =>
        editRules(
          api,
          arg.project,
          (rules) => [...rules, { ...arg.rule, index: rules.length, source: arg.destination }],
          'Failed to add rule'
        ),
    },
    updateRule: {
      onQueryStarted: (arg, api) =>
        editRules(
          api,
          arg.project,
          (rules) =>
            rules.map((rule) =>
              rule.index === arg.index
                ? { ...arg.rule, index: arg.index, source: arg.destination }
                : rule
            ),
          'Failed to update rule'
        ),
    },
    deleteRule: {
      onQueryStarted: (arg, api) =>
        editRules(
          api,
          arg.project,
          (rules) => withIndexes(rules.filter((rule) => rule.index !== arg.index)),
          'Failed to delete rule'
        ),
    },
    clearEvents: { invalidatesTags: ['Events', 'Anger'] },
    updateSettings: {
      // Settings are cached per selection and merge machine values, so every
      // selection refetches. skill_paths and ignore_patterns decide which
      // skills load, and the judge's state dir decides where runs live and
      // which verdicts the anger counts.
      invalidatesTags: (_result, error) =>
        error ? [] : ['Settings', 'Skills', 'Rules', 'Runs', 'RunDetail', 'Anger'],
      onQueryStarted: async (arg, { dispatch, queryFulfilled }) => {
        const key = { projects: arg.projects }
        const patch = dispatch(
          apiBase.util.updateQueryData('getSettings', key, (draft) => {
            draft.settings = arg.settings
          })
        )
        try {
          const { data } = await queryFulfilled
          dispatch(apiBase.util.updateQueryData('getSettings', key, () => data))
        } catch (error) {
          patch.undo()
          logger.error('Failed to update settings', error)
        }
      },
    },
  },
})

export const {
  useGetProjectsQuery,
  useSetProjectSkippedMutation,
  useGetAgentsQuery,
  useGetProjectTreeQuery,
  useGetProjectContextQuery,
  useSetProjectContextMutation,
  useGetProjectChecksQuery,
  useSaveProjectCheckMutation,
  useDeleteProjectCheckMutation,
  useGetSkillsQuery,
  useGetSkillContentQuery,
  useGetRulesQuery,
  useAddRuleMutation,
  useUpdateRuleMutation,
  useDeleteRuleMutation,
  useGetEventsQuery,
  useClearEventsMutation,
  useGetSettingsQuery,
  useUpdateSettingsMutation,
  useGetJudgeRunsQuery,
  useGetJudgeRunQuery,
  useGetJudgeCheckerReviewQuery,
  useGetAngerQuery,
} = apiLogic
