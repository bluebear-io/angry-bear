import { apiBase } from '@api/apiBase'
import { logger } from '@shared/utils/logger'
import type { Rule } from '@api/apiTypes'

// An event list is bounded server-side; the live stream keeps the same bound.
export const MAX_CACHED_EVENTS = 500

const withIndexes = (rules: Rule[]): Rule[] => rules.map((rule, index) => ({ ...rule, index }))

export const apiLogic = apiBase.enhanceEndpoints({
  addTagTypes: ['Projects', 'ProjectData', 'Anger', 'Runs', 'RunDetail', 'ProjectState'],
  endpoints: {
    getProjects: { providesTags: ['Projects', 'ProjectState'] },
    selectProject: { invalidatesTags: ['Projects', 'ProjectData'] },
    getSkills: { providesTags: ['ProjectData'] },
    getRules: { providesTags: ['ProjectData', 'ProjectState'] },
    getEvents: { providesTags: ['ProjectData'] },
    getSettings: { providesTags: ['ProjectData', 'ProjectState'] },
    getJudgeRuns: { providesTags: ['ProjectData', 'Runs'] },
    getJudgeRun: {
      providesTags: (_result, _error, id) => ['ProjectData', { type: 'RunDetail', id }],
    },
    getAnger: {
      providesTags: ['ProjectData', 'Anger'],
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
      onQueryStarted: async (arg, { dispatch, queryFulfilled }) => {
        const patch = dispatch(
          apiBase.util.updateQueryData('getRules', undefined, (draft) => {
            draft.push({ ...arg.rule, index: draft.length, source: arg.destination })
          })
        )
        try {
          const { data } = await queryFulfilled
          dispatch(apiBase.util.updateQueryData('getRules', undefined, () => data))
        } catch (error) {
          patch.undo()
          logger.error('Failed to add rule', error)
        }
      },
    },
    updateRule: {
      onQueryStarted: async (arg, { dispatch, queryFulfilled }) => {
        const patch = dispatch(
          apiBase.util.updateQueryData('getRules', undefined, (draft) => {
            const current = draft[arg.index]
            if (current)
              draft[arg.index] = { ...arg.rule, index: arg.index, source: arg.destination }
          })
        )
        try {
          const { data } = await queryFulfilled
          dispatch(apiBase.util.updateQueryData('getRules', undefined, () => data))
        } catch (error) {
          patch.undo()
          logger.error('Failed to update rule', error)
        }
      },
    },
    deleteRule: {
      onQueryStarted: async (arg, { dispatch, queryFulfilled }) => {
        const patch = dispatch(
          apiBase.util.updateQueryData('getRules', undefined, (draft) =>
            withIndexes(draft.filter((rule) => rule.index !== arg.index))
          )
        )
        try {
          const { data } = await queryFulfilled
          dispatch(apiBase.util.updateQueryData('getRules', undefined, () => data))
        } catch (error) {
          patch.undo()
          logger.error('Failed to delete rule', error)
        }
      },
    },

    clearEvents: {
      invalidatesTags: ['Anger'],
      onQueryStarted: async (_arg, { dispatch, queryFulfilled }) => {
        const patch = dispatch(apiBase.util.updateQueryData('getEvents', undefined, () => []))
        try {
          await queryFulfilled
        } catch (error) {
          patch.undo()
          logger.error('Failed to clear events', error)
        }
      },
    },

    updateSettings: {
      invalidatesTags: ['Runs', 'RunDetail'],
      onQueryStarted: async (arg, { dispatch, queryFulfilled }) => {
        const patch = dispatch(
          apiBase.util.updateQueryData('getSettings', undefined, () => arg.settings)
        )
        try {
          const { data } = await queryFulfilled
          dispatch(apiBase.util.updateQueryData('getSettings', undefined, () => data))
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
  useSelectProjectMutation,
  useGetSkillsQuery,
  useGetRulesQuery,
  useAddRuleMutation,
  useUpdateRuleMutation,
  useDeleteRuleMutation,
  useGetEventsQuery,
  useClearEventsMutation,
  useGetSettingsQuery,
  useUpdateSettingsMutation,
  useGetHooksQuery,
  useGetJudgeRunsQuery,
  useGetJudgeRunQuery,
  useGetAngerQuery,
} = apiLogic
