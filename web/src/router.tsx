import { useSyncExternalStore, type AnchorHTMLAttributes, type MouseEvent } from 'react'

// Which page is shown follows from the address, so links, refresh and the
// browser's back button all work.

const MOVED = 'popstate' // the browser sends this on back and forward; we send it too

export function go(path: string) {
  history.pushState({ inside: true }, '', path)
  window.dispatchEvent(new Event(MOVED))
  window.scrollTo(0, 0)
}

/** Goes back to the page before, or to `otherwise` if this one was opened directly. */
export function goBack(otherwise: string) {
  if (history.state?.inside) history.back()
  else go(otherwise)
}

const subscribe = (onChange: () => void) => {
  window.addEventListener(MOVED, onChange)
  return () => window.removeEventListener(MOVED, onChange)
}

export const usePath = () => useSyncExternalStore(subscribe, () => location.pathname)

/** The part of the address after the question mark. */
export const useQuery = () => new URLSearchParams(useSyncExternalStore(subscribe, () => location.search))

/** Changes some of it, without adding a step for the back button. Empty removes. */
export function setQuery(change: Record<string, string>) {
  const query = new URLSearchParams(location.search)
  for (const [name, value] of Object.entries(change)) {
    if (value) query.set(name, value)
    else query.delete(name)
  }
  const text = query.toString()
  history.replaceState(history.state, '', location.pathname + (text && `?${text}`))
  window.dispatchEvent(new Event(MOVED))
}

/** A link inside the app. Ctrl-click and middle-click still open a new tab. */
export function Link({ to, ...rest }: { to: string } & AnchorHTMLAttributes<HTMLAnchorElement>) {
  function onClick(event: MouseEvent) {
    if (event.button !== 0 || event.ctrlKey || event.metaKey || event.shiftKey || event.altKey) return
    event.preventDefault()
    go(to)
  }
  return <a {...rest} href={to} onClick={onClick} />
}
