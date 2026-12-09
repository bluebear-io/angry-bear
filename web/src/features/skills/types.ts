export type SkillRow = {
  name: string
  description: string
  // A project key whose skill scan lists the skill: the skill page reads it there.
  project: string
  // The project's name, or 'global' for a user-level skill.
  projectLabel: string
  checks: string[]
  loadedBy: string[]
}

export type SkillPage = {
  name: string
  description: string
  // The project key the page was opened for; its project page edits the checks.
  project: string
  projectLabel: string
  markdown: string
}
