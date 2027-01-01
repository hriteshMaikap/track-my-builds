import { useSyncExternalStore, type AnchorHTMLAttributes, type MouseEvent } from 'react'

// Which page is shown follows from the address, so links, refresh and the
// browser's back button all work.

const MOVED = 'popstate' // the browser sends this on back and forward; we send it too

export function go(path: string) {
  history.pushState(null, '', path)
  window.dispatchEvent(new Event(MOVED))
  window.scrollTo(0, 0)
}

const subscribe = (onChange: () => void) => {
  window.addEventListener(MOVED, onChange)
  return () => window.removeEventListener(MOVED, onChange)
}

export const usePath = () => useSyncExternalStore(subscribe, () => location.pathname)

/** A link inside the app. Ctrl-click and middle-click still open a new tab. */
export function Link({ to, ...rest }: { to: string } & AnchorHTMLAttributes<HTMLAnchorElement>) {
  function onClick(event: MouseEvent) {
    if (event.button !== 0 || event.ctrlKey || event.metaKey || event.shiftKey || event.altKey) return
    event.preventDefault()
    go(to)
  }
  return <a {...rest} href={to} onClick={onClick} />
}
