import { addBlocker, resolveBlocker, type Blocker, type Item, type ItemDetail } from './api'
import { lasted } from './dates'
import { FormDialog } from './FormDialog'
import { sendOnCtrlEnter, STATUS_NAMES } from './items'
import { PixelText } from './pixels'
import { Link } from './router'

// Raising, showing and resolving what stops work on an item.

const KINDS: Record<string, string> = {
  decision: 'Waiting for a decision', dependency: 'Other work comes first', technical: 'Technical problem', external: 'Waiting for someone else', time: 'Not enough time',
}

/** Only unfinished work can be blocked. */
export const canBeBlocked = (item: Item) => item.status !== 'done' && item.status !== 'dropped'

/** Marks a blocked item, or something closed that has one inside. */
export function BlockedTag({ inside = 0 }: { inside?: number }) {
  return <span className="tag blocked">{inside ? `${inside} blocked inside` : 'Blocked'}</span>
}

/** How many items below this one are blocked, at any depth. */
export function blockedInside(items: Item[], id: string): number {
  return items.filter((i) => i.parent === id).reduce((sum, i) => sum + (i.blocked ? 1 : 0) + blockedInside(items, i.id), 0)
}

/** What is in the way, and what causes it. */
export function BlockerText({ blocker: b }: { blocker: Blocker }) {
  return (
    <>
      <p className="written">{b.reason}</p>
      <p className="hint small">
        {KINDS[b.kind]}
        {b.causedBy && <>. Caused by <Link to={`/i/${b.causedBy}`}>{b.causedBy}</Link> ({STATUS_NAMES[b.causedByStatus]})</>}
      </p>
    </>
  )
}

/** What is open on an item now. Resolved ones are in the timeline. */
export function OpenBlockers({ item, onResolve }: { item: ItemDetail; onResolve: (blocker: Blocker) => void }) {
  const open = item.blockers.filter((b) => !b.resolvedAt)
  if (open.length === 0) return null
  return (
    <section className="panel blockers" aria-label="Open blockers">
      <h2><PixelText text="Blocked" /></h2>
      <ul>
        {open.map((b) => (
          <li key={b.id} className="row">
            <div>
              <p><strong>For {lasted(b.openMinutes)}</strong></p>
              <BlockerText blocker={b} />
            </div>
            <button className="main-button" onClick={() => onResolve(b)} aria-label={`Resolve "${b.reason}"`}>Resolve</button>
          </li>
        ))}
      </ul>
    </section>
  )
}

type RaiseProps = {
  item: Item
  /** The project's items, to choose the cause from. */
  all: Item[]
  onSaved: (item: ItemDetail) => void
  onClose: () => void
}

export function RaiseDialog({ item, all, onSaved, onClose }: RaiseProps) {
  return (
    <FormDialog
      title={`Block ${item.id}`}
      button="It's blocked"
      save={(typed) => addBlocker(item.id, typed('kind'), typed('reason'), typed('causedBy'))}
      onSaved={onSaved}
      onClose={onClose}
    >
      {(wrong) => (
        <>
          <p>{item.title}</p>
          <label>What is in the way? <textarea className="field" name="reason" rows={2} onKeyDown={sendOnCtrlEnter} {...wrong('reason')} /></label>
          <label>
            What kind of blocker is it?
            <select className="field" name="kind" {...wrong('kind')}>
              {Object.entries(KINDS).map(([value, name]) => <option key={value} value={value}>{name}</option>)}
            </select>
          </label>
          <label>
            Caused by an item? (optional)
            <input name="causedBy" list="possible-causes" placeholder="Its ID, such as LOOM-12" autoComplete="off" {...wrong('causedBy')} />
          </label>
          <datalist id="possible-causes">
            {all.filter((i) => i.id !== item.id && canBeBlocked(i)).map((i) => <option key={i.id} value={i.id}>{i.title}</option>)}
          </datalist>
        </>
      )}
    </FormDialog>
  )
}

type ResolveProps = { item: ItemDetail; blocker: Blocker; onSaved: (item: ItemDetail) => void; onClose: () => void }

export function ResolveDialog({ item, blocker, onSaved, onClose }: ResolveProps) {
  const others = item.blocked - 1
  return (
    <FormDialog
      title={`Unblock ${item.id}`}
      button="Resolve it"
      save={(typed) => resolveBlocker(item.id, blocker.id, typed('resolution'))}
      onSaved={onSaved}
      onClose={onClose}
    >
      {(wrong) => (
        <>
          <p><strong>Blocked for {lasted(blocker.openMinutes)}</strong></p>
          <BlockerText blocker={blocker} />
          {others > 0 && <p>{item.id} stays blocked after this: {others} more to resolve.</p>}
          <label>How was it resolved? <textarea className="field" name="resolution" rows={2} onKeyDown={sendOnCtrlEnter} {...wrong('resolution')} /></label>
        </>
      )}
    </FormDialog>
  )
}
