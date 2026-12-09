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
  DeleteCheckArg,
  DeleteRuleArg,
  DetectedProject,
  FilterArg,
  ProjectChecks,
  ProjectContext,
  ProjectTree,
  ProjectTreeArg,
  ProjectsArg,
  RuleGroup,
  Run,
  RunListItem,
  SaveCheckArg,
  SetProjectContextArg,
  SetProjectSkippedArg,
  SettingsResponse,
  SkillContent,
  SkillContentArg,
  SkillGroup,
  UpdateRuleArg,
  UpdateSettingsArg,
} from '@api/apiTypes'

// The project key travels as one escaped path segment; these routes answer
// with the shape itself, not wrapped in data.
const projectUrl = (key: string, rest: string) => `/projects/${encodeURIComponent(key)}/${rest}`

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
    getProjectTree: build.query<ProjectTree, ProjectTreeArg>({
      query: ({ key, dir }) => ({ url: projectUrl(key, 'tree'), params: { dir } }),
    }),
    getProjectContext: build.query<ProjectContext, string>({
      query: (key) => projectUrl(key, 'context'),
    }),
    setProjectContext: build.mutation<ProjectContext, SetProjectContextArg>({
      query: ({ key, picked }) => ({
        url: projectUrl(key, 'context'),
        method: 'PUT',
        body: { picked },
      }),
    }),
    getProjectChecks: build.query<ProjectChecks, string>({
      query: (key) => projectUrl(key, 'checks'),
    }),
    saveProjectCheck: build.mutation<ProjectChecks, SaveCheckArg>({
      query: ({ key, ...body }) => ({ url: projectUrl(key, 'checks'), method: 'PUT', body }),
    }),
    deleteProjectCheck: build.mutation<ProjectChecks, DeleteCheckArg>({
      query: ({ key, ...body }) => ({ url: projectUrl(key, 'checks'), method: 'DELETE', body }),
    }),
    getAgents: build.query<AgentHealth[], void>({
      query: () => '/agents',
      transformResponse: (response: ApiResponse<AgentHealth[]>) => response.data,
    }),
    getSkills: build.query<SkillGroup[], FilterArg>({
      query: (filter) => withFilter('/skills', filter),
      transformResponse: (response: ApiResponse<SkillGroup[]>) => response.data,
    }),
    getSkillContent: build.query<SkillContent, SkillContentArg>({
      query: ({ name, project }) => ({
        url: `/skills/${encodeURIComponent(name)}/content`,
        params: { project },
      }),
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
