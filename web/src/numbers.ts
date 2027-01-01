import type { NumberName } from './api'
import { clock } from './effort'
import { useQuery } from './router'

// What the dashboard and the lists behind its numbers share. The period, and
// whether archived projects count, are in the address, so that the back button
// and a refresh keep them.

export const PERIODS = [
  { value: 'week', name: 'This week', words: 'this week' },
  { value: 'month', name: 'This month', words: 'this month' },
  { value: 'all', name: 'All time', words: 'all time' },
]

// Numbers as the scoreboard shows them.
export const two = (count: number) => String(count).padStart(2, '0')
/** Minutes, kept short. Opening the number gives the exact time. */
export const hours = (minutes: number) => (minutes < 6000 ? clock(minutes) : `${Math.round(minutes / 60)}h`)

export type Scope = ReturnType<typeof useScope>

export function useScope() {
  const query = useQuery()
  const chosen = PERIODS.find((p) => p.value === query.get('period')) ?? PERIODS[2]
  const archived = query.get('archived') === '1'
  const address = (path: string, project = '') => {
    const parts = new URLSearchParams()
    if (chosen.value !== 'all') parts.set('period', chosen.value)
    if (archived) parts.set('archived', '1')
    if (project) parts.set('project', project)
    return path + (parts.size ? `?${parts}` : '')
  }
  return {
    period: chosen.value,
    words: chosen.words,
    archived,
    project: query.get('project') ?? '',
    /** The dashboard with the same choices. */
    home: address('/'),
    /** The list behind a number, of one project or of all. */
    behind: (number: NumberName, project = '') => address(`/behind/${number}`, project),
  }
}
