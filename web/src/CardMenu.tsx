import type { ToggleEvent } from 'react'
import type { Item, Status } from './api'
import { canBeBlocked } from './blockers'
import { takesEffort } from './effort'
import { STATUS_NAMES } from './items'

type Props = { item: Item; onMove: (to: Status) => void; onLog: () => void; onBlock: () => void; onResolve: () => void }

const ROOM = 420 // enough for the longest menu
const WIDTH = 230

/**
 * What can be done with a card. It opens on top of the board, so that no card
 * ever changes size.
 */
export function CardMenu({ item, onMove, onLog, onBlock, onResolve }: Props) {
  const id = `menu-${item.id}`

  /** Puts the menu under its button, or above it near the bottom of the window. */
  function place(event: ToggleEvent<HTMLDivElement>) {
    if (event.newState !== 'open') return
    const button = document.getElementById(`${id}-button`)!.getBoundingClientRect()
    const popover = event.currentTarget
    const menu = popover.style
    const above = innerHeight - button.bottom < ROOM && button.top > innerHeight - button.bottom
    menu.top = above ? 'auto' : `${button.bottom + 4}px`
    menu.bottom = above ? `${innerHeight - button.top + 4}px` : 'auto'
    menu.maxHeight = `${(above ? button.top : innerHeight - button.bottom) - 12}px`
    menu.left = `${Math.max(8, button.right - WIDTH)}px`
    menu.width = `${WIDTH}px`
    addEventListener('scroll', () => popover.hidePopover(), { once: true }) // its card moves away
  }

  const choice = (name: string, act: () => void) => (
    <button key={name} popoverTarget={id} popoverTargetAction="hide" onClick={act}>{name}</button>
  )
  return (
    <>
      <button id={`${id}-button`} className="card-button" popoverTarget={id} aria-label={`Actions for ${item.title}`}>⋯</button>
      <div id={id} className="card-menu" popover="auto" onBeforeToggle={place}>
        <p className="hint">Move to</p>
        {(Object.keys(STATUS_NAMES) as Status[]).filter((to) => to !== item.status).map((to) => (
          <button key={to} popoverTarget={id} popoverTargetAction="hide" onClick={() => onMove(to)}><span className={`lamp ${to}`}>{STATUS_NAMES[to]}</span></button>
        ))}
        {(takesEffort(item) || canBeBlocked(item)) && <hr />}
        {takesEffort(item) && choice('Log time', onLog)}
        {item.blocked > 0 && choice('Resolve blocker', onResolve)}
        {canBeBlocked(item) && choice(item.blocked ? 'Add another blocker' : "It's blocked", onBlock)}
      </div>
    </>
  )
}
