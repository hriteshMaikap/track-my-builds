import { useEffect, useRef, useState, type KeyboardEvent, type PointerEvent } from 'react'
import { getBurndown, messageOf, type Burndown, type BurndownDay, type Pace, type StoryEffort } from './api'
import { daysBetween, longDate, shortDate } from './dates'
import { PixelText } from './pixels'
import { Warning } from './project'
import { setQuery, useQuery } from './router'

// The rules are in docs/burndown.md.

const tasks = (count: number) => `${count} ${count === 1 ? 'task' : 'tasks'}`

/** Tasks left at the end of each day, for the project or one story. */
export function BurndownPanel({ projectKey, stories }: { projectKey: string; stories: StoryEffort[] }) {
  const story = useQuery().get('story') ?? '' // in the address, so it survives a refresh
  const [data, setData] = useState<Burndown | null>(null)
  const [problem, setProblem] = useState('')

  useEffect(() => {
    let current = true // false once another story is chosen
    setProblem('')
    getBurndown(projectKey, story).then(
      (fresh) => { if (current) setData(fresh) },
      (error) => { if (current) setProblem(messageOf(error)) },
    )
    return () => { current = false }
  }, [projectKey, story])

  const days = data?.days ?? []
  return (
    <section className="panel burndown" aria-label="Burndown">
      <div className="row">
        <h2><PixelText text="Burndown" /></h2>
        {stories.length > 0 && (
          <select className="field" aria-label="Tasks in" value={story} onChange={(event) => setQuery({ story: event.target.value })}>
            <option value="">Whole project</option>
            {stories.map((s) => <option key={s.id} value={s.id}>{s.title}</option>)}
          </select>
        )}
      </div>
      {problem && <Warning text={problem} action="Whole project" onAction={() => setQuery({ story: '' })} />}
      {data && !problem && days.length === 0 && <p>There are no tasks here yet. They are counted from the day you add them.</p>}
      {data && !problem && days.length === 1 && <p>{tasks(days[0].left)} left. This is the first day, so the chart starts tomorrow.</p>}
      {data && !problem && days.length > 1 && (
        <>
          <p className="verdict">{verdict(days[days.length - 1], data.pace)}</p>
          <Chart key={story} days={days} pace={data.pace} />
          <DayTable days={days} />
        </>
      )}
    </section>
  )
}

function verdict(today: BurndownDay, pace: Pace | null): string {
  if (today.left === 0) return 'Nothing is left.'
  if (!pace) return `${tasks(today.left)} left.`
  const target = longDate(pace.target)
  if (today.day > pace.target) return `${tasks(today.left)} left, and the target was ${target}.`
  const gap = pace.behind > 0 ? `${tasks(pace.behind)} behind` : pace.behind < 0 ? `${tasks(-pace.behind)} ahead of` : 'on'
  return `${tasks(today.left)} left, ${gap} the steady pace for ${target}.`
}

/** What happened on a day, such as "5 tasks added, 1 dropped". */
function happened(day: BurndownDay, kinds: ('added' | 'reopened' | 'finished' | 'dropped')[]): string {
  return kinds.filter((kind) => day[kind] > 0).map((kind, index) => `${index === 0 ? tasks(day[kind]) : day[kind]} ${kind}`).join(', ')
}

const HEIGHT = 340
const ROWS = 3 // rows of labels above the columns
const ROW = 20
const TOP = ROWS * ROW + 14
const BOTTOM = 30
const LEFT = 44
const PLOT = HEIGHT - TOP - BOTTOM
const LETTER = 9 // about the width of one letter
const WIDEST = 64 // a column, so that a few days don't become huge blocks

/** The smallest of 1, 2, 5, 10, 20, 50 and so on that is at least this much. */
function round(least: number): number {
  for (let size = 1; ; size *= 10) {
    for (const step of [1, 2, 5]) if (step * size >= least) return step * size
  }
}

function Chart({ days, pace }: { days: BurndownDay[]; pace: Pace | null }) {
  const area = useRef<HTMLDivElement>(null)
  const [width, setWidth] = useState(0)
  const [chosen, setChosen] = useState<number | null>(null) // a day being read, or today
  useEffect(() => {
    const observer = new ResizeObserver(([entry]) => setWidth(entry.contentRect.width))
    observer.observe(area.current!)
    return () => observer.disconnect()
  }, [])

  const last = days.length - 1
  const target = pace ? daysBetween(days[0].day, pace.target) : 0
  const count = Math.max(last, target) + 1 // days from left to right
  const column = Math.min(WIDEST, (width - LEFT) / count)
  const right = LEFT + count * column
  const middle = (day: number) => LEFT + (day + 0.5) * column

  const most = Math.max(...days.map((d) => d.left), pace?.from ?? 0, 1)
  const step = round(most / 5)
  const top = Math.ceil(most / step) * step
  const y = (left: number) => TOP + PLOT * (1 - left / top)
  const block = round((top * 7) / PLOT) // tasks in one block, so that a block is at least 7 pixels high

  const at = chosen ?? last
  const day = days[at]
  const gap = column > 5 ? 1 : 0

  function read(event: PointerEvent<SVGSVGElement>) {
    const x = event.clientX - event.currentTarget.getBoundingClientRect().left - LEFT
    setChosen(Math.min(last, Math.max(0, Math.floor(x / column))))
  }
  function onKeyDown(event: KeyboardEvent) {
    const to = { ArrowLeft: at - 1, ArrowRight: at + 1, Home: 0, End: last }[event.key]
    if (to === undefined) return
    event.preventDefault()
    setChosen(Math.min(last, Math.max(0, to)))
  }

  // The first and the target day are named only where today leaves room.
  const names = [{ x: middle(last), text: 'today' }]
  if (middle(last) - LEFT > 110) names.push({ x: LEFT, text: shortDate(days[0].day) })
  if (target - last > 0 && right - middle(last) > 170) names.push({ x: right, text: `target ${shortDate(pace!.target)}` })

  return (
    <div ref={area}>
      <p className="reading" aria-live="polite">
        <strong>{at === last ? 'Today' : longDate(day.day)}: {tasks(day.left)} left</strong>
        <span className="hint">{happened(day, ['added', 'reopened', 'finished', 'dropped']) || 'no change'}</span>
      </p>
      {width > 0 && (
        <svg
          width={width} height={HEIGHT} tabIndex={0} role="img"
          aria-label={`Tasks left each day since ${longDate(days[0].day)}. Use the left and right arrow keys to read each day.`}
          onPointerMove={read} onPointerDown={read} onPointerLeave={() => setChosen(null)} onKeyDown={onKeyDown} onBlur={() => setChosen(null)}
        >
          {Array.from({ length: top / step + 1 }, (_, i) => i * step).map((left) => (
            <g key={left}>
              <line className="grid" x1={LEFT} x2={right} y1={y(left)} y2={y(left)} />
              <text x={LEFT - 10} y={y(left) + 5} textAnchor="end">{left}</text>
            </g>
          ))}
          <rect className="reader" x={LEFT + at * column} y={TOP} width={column} height={PLOT} />
          <path className="columns" d={days.map((d, i) => `M${LEFT + i * column + gap} ${y(0)}V${y(d.left)}h${column - 2 * gap}V${y(0)}z`).join('')} />
          <path className="seams" d={days.flatMap((d, i) => Array.from({ length: Math.max(0, Math.ceil(d.left / block) - 1) }, (_, b) => `M${LEFT + i * column} ${y((b + 1) * block)}h${column}`)).join('')} />
          {pace && [0, 1].map((layer) => <line key={layer} className={layer === 0 ? 'pace-edge' : 'pace'} x1={middle(0)} y1={y(pace.from)} x2={middle(target)} y2={y(0)} />)}
          {marks(days, middle, width).map(({ index, x, text, row, toLeft }) => (
            <g key={index}>
              <path className="mark-head" d={`M${x - 5} ${TOP - 10}h10l-5 7z`} />
              {row < ROWS && (
                <>
                  <line className="mark" x1={x} x2={x} y1={row * ROW + 2} y2={y(days[index].left) - 2} />
                  <text x={toLeft ? x - 7 : x + 7} y={row * ROW + 15} textAnchor={toLeft ? 'end' : 'start'}>{text}</text>
                </>
              )}
            </g>
          ))}
          {names.map((n) => <text key={n.text} x={n.x} y={HEIGHT - 6} textAnchor={n.x === LEFT ? 'start' : n.x > right - 40 ? 'end' : 'middle'}>{n.text}</text>)}
        </svg>
      )}
      <p className="hint">
        Each block is {tasks(block)}. {pace ? 'The dashed line is the steady pace to the target date.' : 'Give the project a target date to see the steady pace.'}
      </p>
    </div>
  )
}

type Mark = { index: number; x: number; text: string; row: number; toLeft: boolean; size: number }

/**
 * Days on which work was added, reopened or dropped. Each gets a mark. The
 * biggest also get a label, like a flag on a pole, as long as the rows last.
 */
function marks(days: BurndownDay[], middle: (day: number) => number, width: number): Mark[] {
  const all = days.map((d, index) => {
    const text = happened(d, ['added', 'reopened', 'dropped'])
    const x = middle(index)
    return { index, x, text, row: ROWS, toLeft: x + text.length * LETTER > width, size: d.added + d.reopened + d.dropped }
  }).filter((m) => m.index > 0 && m.size > 0) // on the first day, everything is new

  let flags: Mark[] = []
  for (const mark of [...all].sort((a, b) => b.size - a.size)) {
    const more = inRows([...flags, mark])
    if (more) flags = more
  }
  return all.map((mark) => flags.find((f) => f.index === mark.index) ?? mark)
}

/** Puts a flag lower than every flag that its pole would cut through. Returns null if that takes too many rows. */
function inRows(flags: Mark[]): Mark[] | null {
  const placed = flags.map((f) => ({ ...f, row: 0 }))
  const covers = (f: Mark, x: number) => {
    const length = (f.text.length + 2) * LETTER
    return f.toLeft ? x < f.x && x > f.x - length : x > f.x && x < f.x + length
  }
  for (let changed = true; changed;) {
    changed = false
    for (const upper of placed) {
      for (const lower of placed) {
        if (!covers(upper, lower.x) || lower.row > upper.row) continue
        lower.row = upper.row + 1
        if (lower.row >= ROWS) return null
        changed = true
      }
    }
  }
  return placed
}

/** The same days as text, the newest first. */
function DayTable({ days }: { days: BurndownDay[] }) {
  return (
    <details>
      <summary>Show every day as a table</summary>
      <div className="day-table" tabIndex={0} role="region" aria-label="Every day">
        <table>
          <thead><tr><th>Day</th><th>Left</th><th>Added</th><th>Reopened</th><th>Finished</th><th>Dropped</th></tr></thead>
          <tbody>
            {[...days].reverse().map((d) => (
              <tr key={d.day}>
                <th>{shortDate(d.day)}</th>
                {[d.left, d.added, d.reopened, d.finished, d.dropped].map((n, i) => <td key={i}>{i > 0 && n === 0 ? '' : n}</td>)}
              </tr>
            ))}
          </tbody>
        </table>
      </div>
    </details>
  )
}
