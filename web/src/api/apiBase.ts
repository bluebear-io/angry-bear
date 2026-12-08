import { createApi } from '@reduxjs/toolkit/query/react'
import { baseQuery } from '@api/baseQuery'
import { snakeizeKeys } from '@api/utils/keys'
import type {
  AddRuleArg,
  Anger,
  ApiResponse,
  AngerEvent,
  DeleteRuleArg,
  HookHealth,
  ProjectInfo,
  Projects,
  Rule,
  Run,
  RunListItem,
  Settings,
  Skill,
  UpdateRuleArg,
  UpdateSettingsArg,
} from '@api/apiTypes'

export const apiBase = createApi({
  reducerPath: 'baseApi',
  baseQuery,
  tagTypes: [],
  endpoints: (build) => ({
    getProjects: build.query<Projects, void>({
      query: () => '/projects',
      transformResponse: (response: ApiResponse<Projects>) => response.data,
    }),
    selectProject: build.mutation<ProjectInfo, { root: string }>({
      query: (body) => ({ url: '/projects/select', method: 'POST', body }),
      transformResponse: (response: ApiResponse<ProjectInfo>) => response.data,
    }),
    getSkills: build.query<Skill[], void>({
      query: () => '/skills',
      transformResponse: (response: ApiResponse<Skill[]>) => response.data,
    }),
    getRules: build.query<Rule[], void>({
      query: () => '/rules',
      transformResponse: (response: ApiResponse<Rule[]>) => response.data,
    }),
    addRule: build.mutation<Rule[], AddRuleArg>({
      query: (body) => ({ url: '/rules', method: 'POST', body }),
      transformResponse: (response: ApiResponse<Rule[]>) => response.data,
    }),
    updateRule: build.mutation<Rule[], UpdateRuleArg>({
      query: ({ index, ...body }) => ({ url: `/rules/${index}`, method: 'PUT', body }),
      transformResponse: (response: ApiResponse<Rule[]>) => response.data,
    }),
    deleteRule: build.mutation<Rule[], DeleteRuleArg>({
      query: ({ index, destination }) => ({
        url: `/rules/${index}`,
        method: 'DELETE',
        body: { destination },
      }),
      transformResponse: (response: ApiResponse<Rule[]>) => response.data,
    }),
    getEvents: build.query<AngerEvent[], void>({
      query: () => '/events',
      transformResponse: (response: ApiResponse<AngerEvent[]>) => response.data,
    }),
    clearEvents: build.mutation<{ cleared: boolean }, void>({
      query: () => ({ url: '/events', method: 'DELETE' }),
      transformResponse: (response: ApiResponse<{ cleared: boolean }>) => response.data,
    }),
    getSettings: build.query<Settings, void>({
      query: () => '/settings',
      transformResponse: (response: ApiResponse<Settings>) => response.data,
    }),
    updateSettings: build.mutation<Settings, UpdateSettingsArg>({
      query: (body) => ({ url: '/settings', method: 'PUT', body: snakeizeKeys(body) }),
      transformResponse: (response: ApiResponse<Settings>) => response.data,
    }),
    getHooks: build.query<HookHealth, void>({
      query: () => '/hooks',
      // Keyed by agent name: the whole payload is a dictionary, not a model.
      extraOptions: { rawKeys: ['data'] },
      transformResponse: (response: ApiResponse<HookHealth>) => response.data,
    }),
    getJudgeRuns: build.query<RunListItem[], void>({
      query: () => '/judge/runs',
      transformResponse: (response: ApiResponse<RunListItem[]>) => response.data,
    }),
    getJudgeRun: build.query<Run, string>({
      query: (id) => `/judge/runs/${encodeURIComponent(id)}`,
      transformResponse: (response: ApiResponse<Run>) => response.data,
    }),
    getAnger: build.query<Anger, void>({
      query: () => '/anger',
      transformResponse: (response: ApiResponse<Anger>) => response.data,
    }),
  }),
})
