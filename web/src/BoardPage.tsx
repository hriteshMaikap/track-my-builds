import { useRef, useState, type KeyboardEvent } from 'react'
import { changeItem, getItem, messageOf, type Item, type ItemDetail, type Status } from './api'
import { BlockedTag, blockedInside, canBeBlocked, RaiseDialog, ResolveDialog } from './blockers'
import { CardMenu } from './CardMenu'
import { DropDialog } from './DropDialog'
import { EffortDialog, hasNoEffort, spent, takesEffort } from './effort'
import { STATUS_NAMES } from './items'
import { ProjectHead, useFocusNext, useNumbers, usePlan, Warning } from './project'
import { Link, setQuery, useQuery } from './router'

type Level = 'task' | 'feature' | 'story'
const LEVELS: Record<Level, string> = { task: 'Tasks', feature: 'Features', story: 'Stories' }
const LANES: Status[] = ['backlog', 'ready', 'in_progress', 'in_review', 'done']
const PRIORITY = ['urgent', 'high', 'medium', 'low']
const SHOWN = 5 // cards in a lane before "Show more"

const finished = (item: Item) => item.status === 'done' || item.status === 'dropped'

/** One project's work in a lane for each status. */
export function BoardPage({ projectKey }: { projectKey: string }) {
  const { plan, setPlan, problem, setProblem, load } = usePlan(projectKey)
  const { numbers, problem: noNumbers, reload } = useNumbers(projectKey)
  const query = useQuery()
  const { area, focusNext } = useFocusNext()
  const [over, setOver] = useState<Status | null>(null) // the lane a card is held above
  const [full, setFull] = useState<Partial<Record<Status, boolean>>>({}) // lanes showing every card
  const [dropping, setDropping] = useState<Item | null>(null)
  const [blocking, setBlocking] = useState<Item | null>(null)
  const [resolving, setResolving] = useState<ItemDetail | null>(null)
  const [logging, setLogging] = useState<{ item: Item; finished?: boolean } | null>(null)
  const [suggested, setSuggested] = useState('') // the ID of an item that looks finished
  const [news, setNews] = useState('') // read out by screen readers
  const queue = useRef<Promise<unknown>>(Promise.resolve())

  // The chosen view is in the address, so it survives a refresh.
  const wanted = query.get('show') as Level
  const level: Level = wanted in LEVELS ? wanted : 'task'
  const showDropped = query.get('dropped') === 'yes'

  const items = plan?.items ?? []
  const find = (id: string) => items.find((i) => i.id === id)
  const isInside = (item: Item, id: string): boolean => item.parent === id || (!!find(item.parent) && isInside(find(item.parent)!, id))

  // Tasks can be filtered by story or feature, features only by story.
  const stories = level === 'story' ? [] : items.filter((i) => i.type === 'story' && i.status !== 'dropped')
  const featuresIn = (story: Item) => (level === 'task' ? items.filter((i) => i.type === 'feature' && i.parent === story.id && i.status !== 'dropped') : [])
  const asked = query.get('in') ?? ''
  const filter = stories.some((s) => s.id === asked || featuresIn(s).some((f) => f.id === asked)) ? asked : ''

  const inPlanOrder = (parent: string): Item[] => items.filter((i) => i.parent === parent).flatMap((i) => [i, ...inPlanOrder(i.id)])
  const cards = inPlanOrder('')
    .filter((i) => (i.type === level || (level === 'task' && i.type === 'bug')) && (!filter || isInside(i, filter)))
    .sort((a, b) => PRIORITY.indexOf(a.priority) - PRIORITY.indexOf(b.priority)) // equal priorities stay in plan order
  const lanes = showDropped ? [...LANES, 'dropped' as const] : LANES
  const dropped = cards.filter((i) => i.status === 'dropped').length

  /** Moves the card at once. If the move is refused, it goes back and says why. */
  function move(item: Item, to: Status) {
    if (item.status === to) return
    if (to === 'dropped') return setDropping(item)
    save(item, to)
  }

  function save(item: Item, to: Status) {
    const after = items.map((i) => (i.id === item.id ? { ...i, status: to } : i))
    setPlan((now) => now && { ...now, items: now.items.map((i) => (i.id === item.id ? { ...i, status: to } : i)) })
    setFull((now) => ({ ...now, [to]: true })) // so the moved card can't land out of sight
    setProblem('')
    setSuggested('')
    focusNext(item.id)

    queue.current = queue.current.then(async () => {
      try {
        const moved = await changeItem(item.id, { status: to })
        setNews(`${item.id} moved to ${STATUS_NAMES[to]}`)
        reload()
        if (to === 'dropped') await load() // what was inside it is dropped too
        suggestParent(item, after)
        if (to === 'done' && hasNoEffort(moved)) setLogging({ item: moved, finished: true })
      } catch (error) {
        setProblem(messageOf(error))
        await load()
        focusNext(item.id)
      }
    })
  }

  /** When the last item inside something is finished, offers to move that too. */
  function suggestParent(item: Item, all: Item[]) {
    const parent = all.find((i) => i.id === item.parent)
    const inside = all.filter((i) => i.parent === item.parent)
    if (parent && !finished(parent) && parent.status !== 'in_review' && inside.every(finished) && inside.some((i) => i.status === 'done')) {
      setSuggested(parent.id)
    }
  }

  /** Opens the oldest open blocker. Its text isn't on the board, so it is fetched. */
  async function resolve(item: Item) {
    try {
      await queue.current // a move may still be saving
      setResolving(await getItem(item.id))
    } catch (error) {
      setProblem(messageOf(error))
    }
  }

  function blockersChanged(item: ItemDetail) {
    setBlocking(null)
    setResolving(null)
    setPlan((now) => now && { ...now, items: now.items.map((i) => (i.id === item.id ? { ...i, blocked: item.blocked } : i)) })
    setNews(item.blocked ? `${item.id} is blocked` : `${item.id} is not blocked any more`)
    reload()
    focusNext(item.id)
  }

  function onKeyDown(event: KeyboardEvent) {
    const card = event.target as HTMLElement
    const item = find(card.dataset.row ?? '')
    if (!item || event.ctrlKey || event.metaKey || event.altKey) return
    const key = event.key.toLowerCase()
    if (key === 'e' && takesEffort(item)) {
      event.preventDefault()
      setLogging({ item })
      return
    }
    if ((key === 'b' && canBeBlocked(item)) || (key === 'r' && item.blocked)) {
      event.preventDefault()
      if (key === 'b') setBlocking(item)
      else resolve(item)
      return
    }
    const step = { '[': -1, ']': 1, ArrowLeft: -1, ArrowRight: 1, ArrowUp: -1, ArrowDown: 1 }[event.key]
    if (!step) return
    event.preventDefault()
    if (event.key === '[' || event.key === ']') {
      const to = LANES[LANES.indexOf(item.status) + step]
      if (to) move(item, to)
      return
    }
    const columns = [...area.current!.querySelectorAll('.lane')].map((lane) => [...lane.querySelectorAll<HTMLElement>('[data-row]')])
    const x = columns.findIndex((column) => column.includes(card))
    const y = columns[x].indexOf(card)
    if (event.key === 'ArrowUp' || event.key === 'ArrowDown') columns[x][y + step]?.focus()
    else {
      let next = x + step
      while (columns[next]?.length === 0) next += step // pass over empty lanes
      if (columns[next]) columns[next][Math.min(y, columns[next].length - 1)].focus()
    }
  }

  const card = (item: Item) => {
    const inside = items.filter((i) => i.parent === item.id && i.status !== 'dropped')
    const hidden = blockedInside(items, item.id)
    const facts = [item.id, item.size, level !== 'task' && `${inside.filter((i) => i.status === 'done').length} / ${inside.length} done`].filter(Boolean)
    return (
      <li
        key={item.id}
        className={item.blocked ? 'card is-blocked' : 'card'}
        draggable
        onDragStart={(event) => {
          event.dataTransfer.setData('text/plain', item.id)
          event.dataTransfer.effectAllowed = 'move'
        }}
        onDragEnd={() => setOver(null)}
      >
        <Link to={`/i/${item.id}`} data-row={item.id} draggable={false}>{item.title}</Link>
        <div className="row card-facts">
          <p className="hint">{facts.join(', ')}</p>
          <CardMenu item={item} onMove={(to) => move(item, to)} onLog={() => setLogging({ item })} onBlock={() => setBlocking(item)} onResolve={() => resolve(item)} />
        </div>
        {!takesEffort(item) && spent(item) && <p className="hint">{spent(item)}</p>}
        {(item.blocked > 0 || hidden > 0 || item.type === 'bug' || item.priority === 'urgent' || item.priority === 'high') && (
          <p>
            {item.blocked > 0 && <BlockedTag />}
            {hidden > 0 && <BlockedTag inside={hidden} />}
            {item.type === 'bug' && <span className="tag">{item.severity} bug</span>}
            {(item.priority === 'urgent' || item.priority === 'high') && <span className="tag loud">{item.priority}</span>}
          </p>
        )}
      </li>
    )
  }

  const suggestion = find(suggested)
  return (
    <>
      <main>
        <ProjectHead projectKey={projectKey} project={plan?.project} page="board" numbers={numbers}>
          {items.length > 0 && (
            <div className="board-tools">
              <div className="switch" role="group" aria-label="What to show">
                {(Object.keys(LEVELS) as Level[]).map((name) => (
                  <button key={name} aria-pressed={level === name} onClick={() => setQuery({ show: name === 'task' ? '' : name })}>{LEVELS[name]}</button>
                ))}
              </div>
              {level !== 'story' && (
                <select className="field" aria-label="Only show work in" value={filter} onChange={(event) => setQuery({ in: event.target.value })}>
                  <option value="">Whole project</option>
                  {stories.flatMap((story) => [
                    <option key={story.id} value={story.id}>{story.title}</option>,
                    ...featuresIn(story).map((feature) => <option key={feature.id} value={feature.id}>{'\u00a0\u00a0\u00a0'}{feature.title}</option>),
                  ])}
                </select>
              )}
            </div>
          )}
        </ProjectHead>

        {problem && (plan
          ? <Warning text={problem} action="Close" onAction={() => setProblem('')} />
          : <Warning text={problem} action="Try again" onAction={() => { setProblem(''); load() }} />)}
        {noNumbers && !problem && <Warning text={noNumbers} action="Try again" onAction={reload} />}
        {suggestion && (
          <div className="suggestion" role="status">
            <span>Everything in {suggestion.id} {suggestion.title} is finished. Move the {suggestion.type} to In review?</span>
            <span className="buttons">
              <button className="main-button" onClick={() => save(suggestion, 'in_review')}>Move it</button>
              <button className="quiet-button" onClick={() => setSuggested('')}>Not now</button>
            </span>
          </div>
        )}
        {!plan && !problem && <p>Loading the board…</p>}

        {plan && items.length === 0 && (
          <section className="panel">
            <p>There is nothing on the board yet. Write the plan first, and its work appears here.</p>
            <p className="board-start"><Link to={`/p/${projectKey}/plan`}>Write the plan</Link></p>
          </section>
        )}

        {plan && items.length > 0 && (
          <>
            <div className="lanes" ref={area} onKeyDown={onKeyDown}>
              {lanes.map((lane) => {
                const inLane = cards.filter((i) => i.status === lane)
                const shown = full[lane] ? inLane : inLane.slice(0, SHOWN)
                return (
                  <section
                    key={lane}
                    className={`lane ${lane} ${over === lane ? 'is-over' : ''}`}
                    aria-label={STATUS_NAMES[lane]}
                    onDragEnter={(event) => event.preventDefault()}
                    onDragOver={(event) => { event.preventDefault(); setOver(lane) }}
                    onDragLeave={(event) => { if (!event.currentTarget.contains(event.relatedTarget as Node)) setOver(null) }}
                    onDrop={(event) => {
                      event.preventDefault()
                      setOver(null)
                      const item = find(event.dataTransfer.getData('text/plain'))
                      if (item) move(item, lane)
                    }}
                  >
                    <h2><span className={`lamp ${lane}`}>{STATUS_NAMES[lane]}</span> <span className="hint">{inLane.length}</span></h2>
                    <ul>{shown.map(card)}</ul>
                    {inLane.length > shown.length && (
                      <button className="add-button" onClick={() => setFull((now) => ({ ...now, [lane]: true }))}>Show {inLane.length - shown.length} more</button>
                    )}
                  </section>
                )
              })}
            </div>
            {(dropped > 0 || showDropped) && (
              <button className="add-button" onClick={() => setQuery({ dropped: showDropped ? '' : 'yes' })}>
                {showDropped ? 'Hide dropped' : `Show ${dropped} dropped`}
              </button>
            )}
          </>
        )}
        <p className="hidden" role="status">{news}</p>
      </main>

      <footer>
        <kbd>← ↑ ↓ →</kbd> Choose a card <kbd>[ ]</kbd> Move it left, right <kbd>E</kbd> Log time <kbd>B</kbd> Block it <kbd>R</kbd> Resolve <kbd>Enter</kbd> Open it
      </footer>

      {logging && (
        <EffortDialog
          {...logging}
          onClose={() => setLogging(null)}
          onSaved={async (item) => {
            setLogging(null)
            setNews(`Time logged on ${item.id}`)
            reload()
            await load() // the totals above it change too
            focusNext(item.id)
          }}
        />
      )}
      {blocking && <RaiseDialog item={blocking} all={items} onSaved={blockersChanged} onClose={() => setBlocking(null)} />}
      {resolving?.blocked ? (
        <ResolveDialog item={resolving} blocker={resolving.blockers.find((b) => !b.resolvedAt)!} onSaved={blockersChanged} onClose={() => setResolving(null)} />
      ) : null}

      {dropping && (
        <DropDialog
          item={dropping}
          hasItemsInside={items.some((i) => i.parent === dropping.id)}
          onClose={() => setDropping(null)}
          onDrop={() => {
            setDropping(null)
            save(dropping, 'dropped')
          }}
        />
      )}
    </>
  )
}
