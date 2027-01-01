import { useCallback, useEffect, useRef, useState, type KeyboardEvent } from 'react'
import { addItem, getPlan, messageOf, moveItem, type Item, type ItemType, type Plan } from './api'
import { INSIDE, Lamp, QuickAdd } from './items'
import { PixelText } from './pixels'
import { Link } from './router'

/** Where something is being added. An empty parent means at the top. */
type Adding = { parent: string; type: ItemType }

/** Everything in a project as a tree, made for typing a plan in quickly. */
export function PlanPage({ projectKey }: { projectKey: string }) {
  const [plan, setPlan] = useState<Plan | null>(null)
  const [problem, setProblem] = useState('')
  const [adding, setAdding] = useState<Adding | null>(null)
  const [showDropped, setShowDropped] = useState(false)
  const [folds, setFolds] = useFolds(projectKey)
  const tree = useRef<HTMLDivElement>(null)
  const focusNext = useRef('') // the row to focus once the screen is up to date
  const queue = useRef<Promise<unknown>>(Promise.resolve())
  const moving = useRef(false)

  const load = useCallback(async () => {
    try {
      setPlan(await getPlan(projectKey))
      setProblem('')
    } catch (error) {
      setProblem(messageOf(error))
    }
  }, [projectKey])
  useEffect(() => void load(), [load])
  useEffect(() => { document.title = `${projectKey} plan` }, [projectKey])
  useEffect(() => {
    if (!focusNext.current) return
    tree.current?.querySelector<HTMLElement>(`[data-row="${focusNext.current}"]`)?.focus()
    focusNext.current = ''
  })

  const items = plan?.items ?? []
  const dropped = items.filter((i) => i.status === 'dropped').length
  const inside = (parent: string) => items.filter((i) => i.parent === parent && (showDropped || i.status !== 'dropped'))

  /** Features start closed, unless they are being worked on. */
  const isOpen = (item: Item) => folds[item.id] ?? (item.type !== 'feature' || item.status === 'in_progress')

  /** Saves in the order typed, even when typing is faster than saving. */
  function add({ parent, type }: Adding, title: string): Promise<Item> {
    const saved = queue.current.then(() => addItem(projectKey, { type, parent, title }))
    queue.current = saved.catch(() => {})
    return saved.then((item) => {
      setPlan((now) => now && { ...now, items: [...now.items, item] })
      return item
    })
  }

  function startAdding(parent: string, type: ItemType) {
    if (parent) setFolds(parent, true)
    setAdding({ parent, type })
  }

  function stopAdding() {
    focusNext.current = adding?.parent ?? ''
    setAdding(null)
  }

  async function move(item: Item, step: -1 | 1) {
    const all = inside(item.parent)
    const at = all.findIndex((i) => i.id === item.id)
    if (moving.current || !all[at + step]) return
    moving.current = true
    try {
      await moveItem(item.id, { before: step < 0 ? all[at - 1].id : (all[at + 2]?.id ?? '') })
      focusNext.current = item.id
      await load()
    } catch (error) {
      setProblem(messageOf(error))
    } finally {
      moving.current = false
    }
  }

  function onKeyDown(event: KeyboardEvent) {
    const row = event.target as HTMLElement
    const item = items.find((i) => i.id === row.dataset.row)
    if (!item || event.ctrlKey || event.metaKey) return
    const rows = [...tree.current!.querySelectorAll<HTMLElement>('[data-row]')]
    const focus = (id: string) => rows.find((r) => r.dataset.row === id)?.focus()
    const key = event.key.length === 1 ? event.key.toLowerCase() : event.key

    if (event.altKey) {
      if (key !== 'ArrowUp' && key !== 'ArrowDown') return
      move(item, key === 'ArrowUp' ? -1 : 1)
    } else if (key === 'ArrowDown') rows[rows.indexOf(row) + 1]?.focus()
    else if (key === 'ArrowUp') rows[rows.indexOf(row) - 1]?.focus()
    else if (key === 'ArrowRight' && INSIDE[item.type].length) {
      if (isOpen(item)) focus(inside(item.id)[0]?.id)
      else setFolds(item.id, true)
    } else if (key === 'ArrowLeft') {
      if (INSIDE[item.type].length && isOpen(item)) setFolds(item.id, false)
      else focus(item.parent)
    } else if (key === 'a') {
      if (INSIDE[item.type].length) startAdding(item.id, INSIDE[item.type][0])
      else startAdding(item.parent, item.type)
    } else if (key === 'b' && item.type === 'feature') startAdding(item.id, 'bug')
    else return
    event.preventDefault()
  }

  const quickAdd = (at: Adding) => (
    <QuickAdd
      key={at.parent + at.type}
      type={at.type}
      place={at.parent ? `in ${at.parent}` : 'in this project'}
      onAdd={(title) => add(at, title)}
      onClose={stopAdding}
      onInside={INSIDE[at.type].length ? (added) => startAdding(added.id, INSIDE[at.type][0]) : undefined}
    />
  )

  const branch = (parent: string) => (
    <ul>
      {inside(parent).map((item) => {
        const types = INSIDE[item.type]
        const open = types.length > 0 && isOpen(item)
        const below = items.filter((i) => i.parent === item.id && i.status !== 'dropped')
        return (
          <li key={item.id} className={`${item.type} ${item.status === 'dropped' ? 'is-dropped' : ''}`}>
            <div className="plan-row">
              {types.length > 0 ? (
                <button className="fold" tabIndex={-1} aria-expanded={open} aria-label={`${open ? 'Close' : 'Open'} ${item.title}`} onClick={() => setFolds(item.id, !open)}>
                  {open ? '−' : '+'}
                </button>
              ) : <span />}
              <span className="hint">{item.id}</span>
              <span className="plan-title">
                {item.type !== 'task' && <span className="tag">{item.type}</span>}
                <Link to={`/i/${item.id}`} data-row={item.id}>{item.title}</Link>
              </span>
              <span className="plan-moves">
                <button className="quiet-button" tabIndex={-1} onClick={() => move(item, -1)} aria-label={`Move ${item.title} up`}>↑</button>
                <button className="quiet-button" tabIndex={-1} onClick={() => move(item, 1)} aria-label={`Move ${item.title} down`}>↓</button>
              </span>
              <span className="hint count">{types.length > 0 ? `${below.filter((i) => i.status === 'done').length} / ${below.length}` : item.size}</span>
              <Lamp status={item.status} />
            </div>
            {open && (
              <div className="plan-inside">
                {branch(item.id)}
                {adding?.parent === item.id ? quickAdd(adding) : item.status !== 'dropped' && (
                  <div className="buttons">
                    {types.map((type) => (
                      <button key={type} className="add-button" onClick={() => startAdding(item.id, type)}>+ Add {type}</button>
                    ))}
                  </div>
                )}
              </div>
            )}
          </li>
        )
      })}
    </ul>
  )

  return (
    <>
      <main>
        <nav className="crumbs" aria-label="You are here"><Link to="/">All projects</Link> / <span>{projectKey}</span></nav>
        {problem && (
          <div className="warning" role="alert">
            <span>{problem}</span>
            <button onClick={load}>Try again</button>
          </div>
        )}
        {!plan && !problem && <p>Loading the plan…</p>}

        {plan && (
          <>
            <div className="row plan-head">
              <div>
                <h1><PixelText text={`${plan.project.key} plan`} size={4} /></h1>
                <p>{plan.project.name}</p>
              </div>
              {dropped > 0 && (
                <label className="check">
                  <input type="checkbox" checked={showDropped} onChange={(event) => setShowDropped(event.target.checked)} />
                  Show {dropped} dropped
                </label>
              )}
            </div>

            <div className="panel plan" ref={tree} onKeyDown={onKeyDown}>
              {items.length === 0 && (
                <p className="plan-start">Start with an epic: the big goal. Inside it go stories, then features, then tasks.</p>
              )}
              {branch('')}
              {adding?.parent === '' || items.length === 0 ? quickAdd({ parent: '', type: 'epic' }) : (
                <button className="add-button" onClick={() => startAdding('', 'epic')}>+ Add epic</button>
              )}
            </div>
          </>
        )}
      </main>

      <footer>
        <kbd>↑ ↓</kbd> Move <kbd>← →</kbd> Close, open <kbd>A</kbd> Add inside <kbd>B</kbd> Add bug <kbd>Enter</kbd> Open item <kbd>Alt ↑ ↓</kbd> Reorder
      </footer>
    </>
  )
}

/** Remembers what is open and closed until the browser tab is closed. */
function useFolds(projectKey: string) {
  const name = `folds-${projectKey}`
  const [folds, setFolds] = useState<Record<string, boolean>>(() => JSON.parse(sessionStorage.getItem(name) ?? '{}'))
  useEffect(() => sessionStorage.setItem(name, JSON.stringify(folds)), [name, folds])
  return [folds, (id: string, open: boolean) => setFolds((now) => ({ ...now, [id]: open }))] as const
}
