import { useEffect, useRef, useState, type KeyboardEvent } from 'react'
import { messageOf, type Item, type ItemType, type Status } from './api'

// What the plan page and the item page share.

export const STATUS_NAMES: Record<Status, string> = {
  backlog: 'Backlog', ready: 'Ready', in_progress: 'In progress', in_review: 'In review', done: 'Done', dropped: 'Dropped',
}

/** What can be added inside each type of item. */
export const INSIDE: Record<ItemType, ItemType[]> = {
  epic: ['story'], story: ['feature'], feature: ['task', 'bug'], task: [], bug: [],
}

/** Ctrl+Enter sends the form. Enter alone starts a new line. */
export function sendOnCtrlEnter(event: KeyboardEvent<HTMLTextAreaElement>) {
  if (event.key !== 'Enter' || !(event.ctrlKey || event.metaKey)) return
  event.preventDefault()
  event.currentTarget.form!.requestSubmit()
}

/** A status as a cabinet lamp, always with its name. */
export function Lamp({ status }: { status: Status }) {
  return <span className={`lamp ${status}`}>{STATUS_NAMES[status]}</span>
}

type QuickAddProps = {
  type: ItemType
  /** Where the new items go, such as "in LOOM-3". */
  place: string
  onAdd: (title: string) => Promise<Item>
  onClose: () => void
  /** Starts adding inside the item that was just added. */
  onInside?: (added: Item) => void
}

/** One line to type items in, one after another. */
export function QuickAdd({ type, place, onAdd, onClose, onInside }: QuickAddProps) {
  const input = useRef<HTMLInputElement>(null)
  const [problem, setProblem] = useState('')
  useEffect(() => input.current!.focus(), [])

  async function add(title: string, inside: boolean) {
    input.current!.value = '' // ready for the next one straight away
    setProblem('')
    try {
      const added = await onAdd(title)
      if (inside) onInside?.(added)
    } catch (error) {
      setProblem(`"${title}" wasn't saved. ${messageOf(error)}`)
      if (input.current && !input.current.value) input.current.value = title
    }
  }

  function onKeyDown(event: KeyboardEvent<HTMLInputElement>) {
    if (event.nativeEvent.isComposing) return // Enter is choosing a word, in some languages
    const title = event.currentTarget.value.trim()
    if (event.key === 'Enter') {
      event.preventDefault()
      if (title) add(title, event.shiftKey)
    } else if (event.key === 'Escape') {
      event.preventDefault()
      event.stopPropagation() // on the item page, Escape also leaves the page
      onClose()
    }
  }

  return (
    <div className="quick-add">
      <input ref={input} className="field" aria-label={`New ${type} ${place}`} placeholder={`New ${type}`} autoComplete="off" onKeyDown={onKeyDown} />
      <p className="hint">
        <kbd>Enter</kbd> save, then the next {onInside && <><kbd>Shift+Enter</kbd> save and go inside </>}<kbd>Esc</kbd> stop
      </p>
      {problem && <p className="problem" role="alert">{problem}</p>}
    </div>
  )
}
