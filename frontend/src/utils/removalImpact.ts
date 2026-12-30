import type { Workspace } from '../api/types'
export function removalImpact(w: Workspace, ids: string[]) {
  const courses = w.Courses.filter((c) => ids.includes(c.DocumentID))
  const tasks = w.Tasks.filter((t) => courses.some((c) => c.ID === t.CourseID))
  const refs = w.Messages.filter((m) => m.Sources?.some((r) => ids.includes(r.DocumentID)))
  return { courses, tasks, refs }
}
