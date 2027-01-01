import { useEffect, useRef, useState, type FormEvent } from 'react'
import {
  addCriterion, addItem, changeItem, getItem, getPlan, listTags, messageOf, moveItem, removeCriterion, tickCriterion,
  type Blocker, type Item, type ItemChange, type ItemDetail, type ItemType, type Status,
} from './api'
import { BlockedTag, canBeBlocked, OpenBlockers, RaiseDialog, ResolveDialog } from './blockers'
import { CommitsPanel } from './commits'
import { DropDialog } from './DropDialog'
import { EffortDialog, EffortPanel, hasNoEffort, type Logging } from './effort'
import { INSIDE, Lamp, QuickAdd, STATUS_NAMES } from './items'
import { PixelText } from './pixels'
import { lastView, Warning } from './project'
import { go, Link } from './router'
import { Timeline } from './Timeline'

const ABOVE: Partial<Record<ItemType, ItemType>> = { story: 'epic', feature: 'story', task: 'feature', bug: 'feature' }

/** Everything about one item, all of it editable. */
export function ItemPage({ id }: { id: string }) {
  const projectKey = id.split('-')[0]
  const [item, setItem] = useState<ItemDetail | null>(null)
  const [all, setAll] = useState<Item[]>([]) // to choose another parent from
  const [tags, setTags] = useState<string[]>([])
  const [problem, setProblem] = useState('')
  const [editing, setEditing] = useState(false)
  const [adding, setAdding] = useState<ItemType | null>(null)
  const [dropping, setDropping] = useState(false)
  const [logging, setLogging] = useState<Logging | null>(null)
  const [blocking, setBlocking] = useState<Blocker | 'new' | null>(null) // being resolved or raised

  /** Shows the item an action returns, or why it was refused. */
  async function show(action: Promise<ItemDetail>): Promise<boolean> {
    try {
      setItem(await action)
      setProblem('')
      return true
    } catch (error) {
      setProblem(messageOf(error))
      return false
    }
  }
  const change = (fields: ItemChange) => show(changeItem(id, fields))
  const isWork = item?.type === 'task' || item?.type === 'bug' // the levels with nothing inside

  async function changeStatus(status: Status) {
    if ((await change({ status })) && status === 'done' && hasNoEffort(item!)) setLogging({ finished: true })
  }

  useEffect(() => {
    show(getItem(id))
    getPlan(projectKey).then((plan) => setAll(plan.items), () => {}) // the item itself reports a problem
    listTags().then(setTags, () => {})
  }, [id, projectKey])
  useEffect(() => { document.title = item ? `${item.id} ${item.title}` : id }, [item, id])

  useEffect(() => {
    const onKey = (event: KeyboardEvent) => {
      const typing = (event.target as HTMLElement).closest('input:not([type=checkbox]), textarea, select, dialog')
      if (typing || event.defaultPrevented || event.ctrlKey || event.metaKey || event.altKey) return
      if (event.key === 'Escape') go(lastView(projectKey))
      if (event.key.toLowerCase() === 'e' && isWork) {
        event.preventDefault()
        setLogging({})
      }
    }
    window.addEventListener('keydown', onKey)
    return () => window.removeEventListener('keydown', onKey)
  }, [projectKey, isWork])

  async function saveText(event: FormEvent<HTMLFormElement>) {
    event.preventDefault()
    const typed = new FormData(event.currentTarget)
    const fields: ItemChange = { title: String(typed.get('title')), description: String(typed.get('description')) }
    if (typed.has('doneWhen')) fields.doneWhen = String(typed.get('doneWhen'))
    if (await change(fields)) setEditing(false)
  }

  async function addInside(type: ItemType, title: string) {
    const added = await addItem(projectKey, { type, parent: id, title })
    setItem((now) => now && { ...now, children: [...now.children, added] })
    return added
  }

  return (
    <>
      <main>
        <nav className="crumbs" aria-label="You are here">
          <Link to="/">All projects</Link> / <Link to={lastView(projectKey)}>{projectKey}</Link>
          {item?.path.map((above) => <span key={above.id}> / <Link to={`/i/${above.id}`}>{above.title}</Link></span>)}
        </nav>
        {problem && (item
          ? <Warning text={problem} action="Close" onAction={() => setProblem('')} />
          : <Warning text={problem} action="Try again" onAction={() => show(getItem(id))} />)}
        {!item && !problem && <p>Loading {id}…</p>}

        {item && (
          <div className="item">
            <div>
              <section className="panel">
                <div className="row">
                  <PixelText text={item.id} />
                  <span className="tag">{item.type}</span>
                </div>
                {editing ? (
                  <form onSubmit={saveText} noValidate>
                    <label>Title <input className="field" name="title" defaultValue={item.title} autoComplete="off" autoFocus /></label>
                    <label>Description <textarea className="field" name="description" defaultValue={item.description} rows={4} /></label>
                    {isWork && <label>Done when <textarea className="field" name="doneWhen" defaultValue={item.doneWhen} rows={2} /></label>}
                    <div className="buttons">
                      <button className="main-button">Save</button>
                      <button type="button" className="quiet-button" onClick={() => { setEditing(false); setProblem('') }}>Cancel</button>
                    </div>
                  </form>
                ) : (
                  <>
                    <h1 className="item-title">{item.title}</h1>
                    <p className={item.description ? 'written' : 'hint'}>{item.description || 'No description yet.'}</p>
                    {isWork && <p className="written"><strong>Done when:</strong> {item.doneWhen || <span className="hint">not written yet</span>}</p>}
                    <button className="quiet-button" onClick={() => setEditing(true)}>Edit text</button>
                  </>
                )}
              </section>

              <OpenBlockers item={item} onResolve={setBlocking} />

              {!isWork && <Criteria item={item} show={show} />}

              {!isWork && (
                <section className="panel">
                  <h2><PixelText text="Inside" /></h2>
                  <ul className="inside-list">
                    {item.children.map((child) => (
                      <li key={child.id} className={child.status === 'dropped' ? 'is-dropped' : ''}>
                        <span className="hint">{child.id}</span>
                        <span>{child.type === 'bug' && <span className="tag">bug</span>}{child.blocked > 0 && <BlockedTag />}<Link to={`/i/${child.id}`}>{child.title}</Link></span>
                        <Lamp status={child.status} />
                      </li>
                    ))}
                  </ul>
                  {item.status === 'dropped' ? null : adding ? (
                    <QuickAdd key={adding} type={adding} place={`in ${item.id}`} onAdd={(title) => addInside(adding, title)} onClose={() => setAdding(null)} />
                  ) : (
                    <div className="buttons">
                      {INSIDE[item.type].map((type) => <button key={type} className="add-button" onClick={() => setAdding(type)}>+ Add {type}</button>)}
                    </div>
                  )}
                </section>
              )}

              <EffortPanel item={item} show={show} onLog={() => setLogging({})} onEdit={(entry) => setLogging({ entry })} />

              <CommitsPanel item={item} onChanged={() => show(getItem(id))} />

              <Timeline item={item} />
            </div>

            <aside className="panel">
              {item.status === 'dropped' ? (
                <div className="dropped-note">
                  <Lamp status="dropped" />
                  <p>It no longer counts as work to do. Its history is kept.</p>
                  <button className="quiet-button" onClick={() => change({ status: 'backlog' })}>Bring back</button>
                </div>
              ) : (
                <label>
                  Status
                  <select className="field" value={item.status} onChange={(event) => changeStatus(event.target.value as Status)}>
                    {Object.entries(STATUS_NAMES).filter(([value]) => value !== 'dropped').map(([value, name]) => <option key={value} value={value}>{name}</option>)}
                  </select>
                </label>
              )}
              <Choice label="Priority" value={item.priority} options={['urgent', 'high', 'medium', 'low']} onChoose={(priority) => change({ priority })} />
              <Choice label="Size" value={item.size} options={['', 'S', 'M', 'L']} onChoose={(size) => change({ size })} />
              {item.type === 'bug' && (
                <Choice label="Severity" value={item.severity} options={['critical', 'major', 'minor']} onChoose={(severity) => change({ severity })} />
              )}
              {ABOVE[item.type] && (
                <label>
                  Part of
                  <select
                    className="field"
                    value={item.parent}
                    onChange={(event) => show(moveItem(id, { parent: event.target.value }))}
                  >
                    {all.length === 0 && <option value={item.parent}>{item.parent}</option>}
                    {all.filter((i) => i.type === ABOVE[item.type] && (i.status !== 'dropped' || i.id === item.parent)).map((i) => (
                      <option key={i.id} value={i.id}>{i.id} {i.title}</option>
                    ))}
                  </select>
                </label>
              )}
              <Tags item={item} known={tags} onChange={(chosen) => change({ tags: chosen })} />
              <div className="buttons">
                {canBeBlocked(item) && <button className="quiet-button" onClick={() => setBlocking('new')}>{item.blocked ? 'Add another blocker' : "It's blocked"}</button>}
                {item.status !== 'dropped' && <button className="quiet-button" onClick={() => setDropping(true)}>Drop this {item.type}</button>}
              </div>
            </aside>
          </div>
        )}
      </main>

      <footer><kbd>Esc</kbd> Back to the project {isWork && <><kbd>E</kbd> Log time</>}</footer>

      {logging && item && (
        <EffortDialog {...logging} item={item} onSaved={(now) => { setItem(now); setProblem(''); setLogging(null) }} onClose={() => setLogging(null)} />
      )}

      {blocking && item && (() => {
        const close = () => setBlocking(null)
        const saved = (now: ItemDetail) => { setItem(now); setProblem(''); close() }
        return blocking === 'new'
          ? <RaiseDialog item={item} all={all} onSaved={saved} onClose={close} />
          : <ResolveDialog item={item} blocker={blocking} onSaved={saved} onClose={close} />
      })()}

      {dropping && item && (
        <DropDialog
          item={item}
          hasItemsInside={item.children.length > 0}
          onClose={() => setDropping(false)}
          onDrop={async () => {
            setDropping(false)
            if (await change({ status: 'dropped' })) setAdding(null)
          }}
        />
      )}
    </>
  )
}

function Choice({ label, value, options, onChoose }: { label: string; value: string; options: string[]; onChoose: (value: string) => void }) {
  return (
    <label>
      {label}
      <select className="field" value={value} onChange={(event) => onChoose(event.target.value)}>
        {options.map((option) => <option key={option} value={option}>{option === '' ? 'Not set' : option[0].toUpperCase() + option.slice(1)}</option>)}
      </select>
    </label>
  )
}

function Criteria({ item, show }: { item: ItemDetail; show: (action: Promise<ItemDetail>) => Promise<boolean> }) {
  const input = useRef<HTMLInputElement>(null)

  async function add(event: FormEvent<HTMLFormElement>) {
    event.preventDefault()
    const text = input.current!.value.trim()
    if (!text) return
    if (await show(addCriterion(item.id, text))) input.current!.value = ''
  }

  return (
    <section className="panel">
      <h2><PixelText text="Acceptance criteria" /></h2>
      <p className="hint">{item.criteriaTotal ? `${item.criteriaMet} of ${item.criteriaTotal} met` : `What must be true before this ${item.type} is finished?`}</p>
      <ul className="criteria">
        {item.criteria.map((c) => (
          <li key={c.id} className="row">
            <label className="check">
              <input type="checkbox" checked={c.met} onChange={() => show(tickCriterion(item.id, c.id, !c.met))} />
              {c.text}
            </label>
            <button
              className="add-button"
              aria-label={`Remove "${c.text}"`}
              onClick={async () => { if (await show(removeCriterion(item.id, c.id))) input.current?.focus() }}
            >
              Remove
            </button>
          </li>
        ))}
      </ul>
      <form className="one-line" onSubmit={add}>
        <input ref={input} className="field" aria-label="New criterion" placeholder="New criterion" autoComplete="off" />
        <button className="quiet-button">Add</button>
      </form>
    </section>
  )
}

function Tags({ item, known, onChange }: { item: ItemDetail; known: string[]; onChange: (tags: string[]) => Promise<boolean> }) {
  async function add(event: FormEvent<HTMLFormElement>) {
    event.preventDefault()
    const input = event.currentTarget.elements.namedItem('tag') as HTMLInputElement
    const tag = input.value.trim()
    if (tag && (await onChange([...item.tags, tag]))) input.value = ''
  }
  return (
    <form onSubmit={add}>
      <p>Tags</p>
      <div className="buttons tags">
        {item.tags.map((tag) => (
          <button key={tag} type="button" className="tag" aria-label={`Remove the tag ${tag}`} onClick={() => onChange(item.tags.filter((t) => t !== tag))}>{tag} ×</button>
        ))}
      </div>
      <div className="one-line">
        <input className="field" name="tag" list="known-tags" aria-label="Add a tag" placeholder="Add a tag" autoComplete="off" />
        <button className="quiet-button">Add</button>
      </div>
      <datalist id="known-tags">{known.filter((tag) => !item.tags.includes(tag)).map((tag) => <option key={tag} value={tag} />)}</datalist>
    </form>
  )
}
