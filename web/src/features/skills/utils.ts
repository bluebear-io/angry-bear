import { GLOBAL_PROJECT } from './consts'
import type { SkillGroup } from '@api/apiTypes'
import type { SkillRow } from './types'

const union = (a: string[], b: string[]): string[] => [...new Set([...a, ...b])]

// One row per skill. A user-level skill is listed by every project in view;
// it shows once, as global, with the checks and loads of all of them.
export const buildSkillRows = (groups: SkillGroup[]): SkillRow[] => {
  const rows: SkillRow[] = []
  const globals = new Map<string, SkillRow>()
  for (const group of groups) {
    for (const skill of group.skills) {
      const isGlobal = skill.project === GLOBAL_PROJECT
      const seen = isGlobal ? globals.get(skill.name) : undefined
      if (seen) {
        seen.checks = union(seen.checks, skill.checks)
        seen.loadedBy = union(seen.loadedBy, skill.loadedBy)
        continue
      }
      const row: SkillRow = {
        key: `${isGlobal ? GLOBAL_PROJECT : group.project}/${skill.name}`,
        name: skill.name,
        description: skill.description,
        project: group.project,
        projectLabel: isGlobal ? GLOBAL_PROJECT : group.name,
        checks: skill.checks,
        loadedBy: skill.loadedBy,
      }
      if (isGlobal) globals.set(skill.name, row)
      rows.push(row)
    }
  }
  return rows.sort(
    (a, b) => a.name.localeCompare(b.name) || a.projectLabel.localeCompare(b.projectLabel)
  )
}
