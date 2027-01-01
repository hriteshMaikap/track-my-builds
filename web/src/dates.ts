// Moments arrive in UTC and are shown in local time. Days have no time zone.

const midnight = (date: Date) => new Date(date.getFullYear(), date.getMonth(), date.getDate()).getTime()

/** A moment as "today", "yesterday" or "5 days ago", counted in local days. */
export function ago(moment: string): string {
  const days = Math.round((midnight(new Date()) - midnight(new Date(moment))) / 86_400_000)
  return days <= 0 ? 'today' : days === 1 ? 'yesterday' : `${days} days ago`
}

/** A moment as "31 Mar 2027, 14:05". */
export function exactly(moment: string): string {
  return new Date(moment).toLocaleString('en-GB', { day: 'numeric', month: 'short', year: 'numeric', hour: '2-digit', minute: '2-digit' })
}

/** "2027-03-31" as "31 March 2027". */
export function longDate(day: string): string {
  return new Date(`${day}T00:00`).toLocaleDateString('en-GB', { day: 'numeric', month: 'long', year: 'numeric' })
}

/** "2027-03-31" as "31 Mar". */
export function shortDate(day: string): string {
  return new Date(`${day}T00:00`).toLocaleDateString('en-GB', { day: 'numeric', month: 'short' })
}

/** How many days after `from` a day is. A day without a time is read as UTC, where all days are equally long. */
export function daysBetween(from: string, to: string): number {
  return (Date.parse(to) - Date.parse(from)) / 86_400_000
}

/** The local day, such as "2027-03-31". */
export function today(): string {
  return new Date().toLocaleDateString('sv-SE') // Swedish dates are written this way
}

/** A length of time in its largest whole unit, such as "3 hours". */
export function lasted(minutes: number): string {
  if (minutes < 1) return 'less than a minute'
  const [count, unit] = minutes < 60 ? [minutes, 'minute'] : minutes < 1440 ? [Math.floor(minutes / 60), 'hour'] : [Math.floor(minutes / 1440), 'day']
  return `${count} ${unit}${count === 1 ? '' : 's'}`
}
