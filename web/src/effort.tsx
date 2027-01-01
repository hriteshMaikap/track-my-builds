import { correctEffort, logEffort, removeEffort, type Effort, type Item, type ItemDetail } from './api'
import { longDate, today } from './dates'
import { FormDialog } from './FormDialog'
import { PixelText } from './pixels'

// Logging time and showing it. Mine and the agent's are never added together.

/** Time is logged on tasks and bugs. Everything above shows their total. */
export const takesEffort = (item: Item) => item.type === 'task' || item.type === 'bug'
export const hasNoEffort = (item: Item) => takesEffort(item) && item.myMinutes + item.agentMinutes === 0

/** Minutes as 45m, 2h or 1h 30m, which can also be typed back in. */
export function clock(minutes: number): string {
  const hours = Math.floor(minutes / 60)
  const rest = minutes % 60
  return hours === 0 ? `${rest}m` : rest === 0 ? `${hours}h` : `${hours}h ${rest}m`
}

/** The time spent on an item or project, in one line. Nothing if there is none. */
export function spent({ myMinutes, agentMinutes }: { myMinutes: number; agentMinutes: number }): string {
  return [myMinutes > 0 && `me ${clock(myMinutes)}`, agentMinutes > 0 && `agent ${clock(agentMinutes)}`].filter(Boolean).map((part) => String(part).replaceAll(' ', '\u00a0')).join(', ') // each stays on one line
}

type PanelProps = {
  item: ItemDetail
  onLog: () => void
  onEdit: (entry: Effort) => void
  show: (action: Promise<ItemDetail>) => Promise<boolean>
}

/** The totals, and on a task or bug each entry. */
export function EffortPanel({ item, onLog, onEdit, show }: PanelProps) {
  const own = takesEffort(item)
  return (
    <section className="panel" aria-label="Time spent">
      <div className="row">
        <h2><PixelText text="Time spent" /></h2>
        {own && <button className="quiet-button" onClick={onLog}>Log time</button>}
      </div>
      {item.myMinutes + item.agentMinutes > 0 ? (
        <dl className="totals">
          <div><dt>Me</dt><dd>{clock(item.myMinutes)}</dd></div>
          <div><dt>Agent</dt><dd>{clock(item.agentMinutes)}</dd></div>
        </dl>
      ) : <p className="hint">{own ? 'Nothing logged yet.' : 'Nothing logged yet on the tasks inside.'}</p>}
      <ul className="entries">
        {item.effort.map((e) => (
          <li key={e.id} className="row">
            <div>
              <p><strong>{clock(e.minutes)}</strong> by {e.who === 'agent' ? 'the agent' : 'me'} <span className="hint small">{longDate(e.workedOn)}</span></p>
              {e.note && <p className="written">{e.note}</p>}
            </div>
            <span className="buttons">
              <button className="add-button" onClick={() => onEdit(e)} aria-label={`Edit ${clock(e.minutes)} on ${longDate(e.workedOn)}`}>Edit</button>
              <button className="add-button" onClick={() => show(removeEffort(item.id, e.id))} aria-label={`Remove ${clock(e.minutes)} on ${longDate(e.workedOn)}`}>Remove</button>
            </span>
          </li>
        ))}
      </ul>
    </section>
  )
}

/** What the dialog is open for: a new entry, one to correct, or a task just finished. */
export type Logging = { entry?: Effort; finished?: boolean }

type DialogProps = Logging & { item: Item; onSaved: (item: ItemDetail) => void; onClose: () => void }

export function EffortDialog({ item, entry, finished, onSaved, onClose }: DialogProps) {
  return (
    <FormDialog
      title={entry ? 'Correct time' : finished ? `${item.id} is done` : `Time on ${item.id}`}
      button="Save"
      cancel={finished ? 'Skip' : 'Cancel'}
      save={(typed) => {
        const text = { who: typed('who'), time: typed('time'), workedOn: typed('workedOn'), note: typed('note') }
        return entry ? correctEffort(item.id, entry.id, text) : logEffort(item.id, text)
      }}
      onSaved={onSaved}
      onClose={onClose}
    >
      {(wrong) => (
        <>
          <p>{item.title}</p>
          <div className="side-by-side">
            <label>How long did it take? <input name="time" defaultValue={entry && clock(entry.minutes)} placeholder="45m or 1h 30m" autoComplete="off" {...wrong('time')} /></label>
            <label>
              Whose time?
              <select className="field" name="who" defaultValue={entry?.who ?? 'me'}>
                <option value="me">Mine</option>
                <option value="agent">The agent's</option>
              </select>
            </label>
          </div>
          <details open={!!entry}>
            <summary>Another day, or a note</summary>
            <label>Day <input name="workedOn" type="date" max={today()} defaultValue={entry?.workedOn ?? today()} {...wrong('workedOn')} /></label>
            <label>Note <input name="note" defaultValue={entry?.note} autoComplete="off" /></label>
          </details>
        </>
      )}
    </FormDialog>
  )
}
