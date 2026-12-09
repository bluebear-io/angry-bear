import { createApi } from '@reduxjs/toolkit/query/react'
import { baseQuery } from '@api/baseQuery'
import { withFilter } from '@api/utils/filterParams'
import { snakeizeKeys } from '@api/utils/keys'
import type {
  AddRuleArg,
  AgentHealth,
  Anger,
  ApiResponse,
  AngerEvent,
  CheckerReview,
  CheckerReviewArg,
  DeleteRuleArg,
  DetectedProject,
  FilterArg,
  ProjectsArg,
  RuleGroup,
  Run,
  RunListItem,
  SetProjectSkippedArg,
  SettingsResponse,
  SkillGroup,
  UpdateRuleArg,
  UpdateSettingsArg,
} from '@api/apiTypes'

export const apiBase = createApi({
  reducerPath: 'baseApi',
  baseQuery,
  tagTypes: [],
  endpoints: (build) => ({
    getProjects: build.query<DetectedProject[], void>({
      query: () => '/projects',
      // Keyed by agent name: a dictionary, not a model.
      extraOptions: { rawKeys: ['agents'] },
      transformResponse: (response: ApiResponse<DetectedProject[]>) => response.data,
    }),
    setProjectSkipped: build.mutation<DetectedProject[], SetProjectSkippedArg>({
      query: (body) => ({ url: '/projects/skip', method: 'PUT', body }),
      extraOptions: { rawKeys: ['agents'] },
      transformResponse: (response: ApiResponse<DetectedProject[]>) => response.data,
    }),
    getAgents: build.query<AgentHealth[], void>({
      query: () => '/agents',
      transformResponse: (response: ApiResponse<AgentHealth[]>) => response.data,
    }),
    getSkills: build.query<SkillGroup[], FilterArg>({
      query: (filter) => withFilter('/skills', filter),
      transformResponse: (response: ApiResponse<SkillGroup[]>) => response.data,
    }),
    getRules: build.query<RuleGroup[], ProjectsArg>({
      query: (filter) => withFilter('/rules', filter),
      transformResponse: (response: ApiResponse<RuleGroup[]>) => response.data,
    }),
    addRule: build.mutation<RuleGroup, AddRuleArg>({
      query: (body) => ({ url: '/rules', method: 'POST', body }),
      transformResponse: (response: ApiResponse<RuleGroup>) => response.data,
    }),
    updateRule: build.mutation<RuleGroup, UpdateRuleArg>({
      query: ({ project, index, ...body }) => ({
        url: withFilter(`/rules/${index}`, { projects: [project] }),
        method: 'PUT',
        body,
      }),
      transformResponse: (response: ApiResponse<RuleGroup>) => response.data,
    }),
    deleteRule: build.mutation<RuleGroup, DeleteRuleArg>({
      query: ({ project, index, destination }) => ({
        url: withFilter(`/rules/${index}`, { projects: [project] }),
        method: 'DELETE',
        body: { destination },
      }),
      transformResponse: (response: ApiResponse<RuleGroup>) => response.data,
    }),
    getEvents: build.query<AngerEvent[], FilterArg>({
      query: (filter) => withFilter('/events', filter),
      transformResponse: (response: ApiResponse<AngerEvent[]>) => response.data,
    }),
    clearEvents: build.mutation<{ cleared: boolean }, void>({
      query: () => ({ url: '/events', method: 'DELETE' }),
      transformResponse: (response: ApiResponse<{ cleared: boolean }>) => response.data,
    }),
    getSettings: build.query<SettingsResponse, ProjectsArg>({
      query: (filter) => withFilter('/settings', filter),
      transformResponse: (response: ApiResponse<SettingsResponse>) => response.data,
    }),
    updateSettings: build.mutation<SettingsResponse, UpdateSettingsArg>({
      query: ({ projects, settings }) => ({
        url: withFilter('/settings', { projects }),
        method: 'PUT',
        body: snakeizeKeys(settings),
      }),
      transformResponse: (response: ApiResponse<SettingsResponse>) => response.data,
    }),
    getJudgeRuns: build.query<RunListItem[], FilterArg>({
      query: (filter) => withFilter('/judge/runs', filter),
      transformResponse: (response: ApiResponse<RunListItem[]>) => response.data,
    }),
    getJudgeRun: build.query<Run, string>({
      query: (id) => `/judge/runs/${encodeURIComponent(id)}`,
      transformResponse: (response: ApiResponse<Run>) => response.data,
    }),
    getJudgeCheckerReview: build.query<CheckerReview, CheckerReviewArg>({
      query: ({ runId, index }) => `/judge/runs/${encodeURIComponent(runId)}/checkers/${index}`,
      transformResponse: (response: ApiResponse<CheckerReview>) => response.data,
    }),
    getAnger: build.query<Anger, Omit<FilterArg, 'range'>>({
      query: (filter) => withFilter('/anger', filter),
      transformResponse: (response: ApiResponse<Anger>) => response.data,
    }),
  }),
})
