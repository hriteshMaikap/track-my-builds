import { useEffect, useState } from 'react'

type Health = { status: string; goVersion: string }

export function App() {
  const [health, setHealth] = useState<Health | null>(null)
  const [failed, setFailed] = useState(false)

  useEffect(() => {
    fetch('/api/health')
      .then((reply) => {
        if (!reply.ok) throw new Error(`status ${reply.status}`)
        return reply.json() as Promise<Health>
      })
      .then(setHealth)
      .catch(() => setFailed(true))
  }, [])

  return (
    <main>
      <h1>track-my-builds</h1>
      <section className="panel" role="status">
        {failed ? (
          <p>The Go program isn't answering. Start it with "go run ." and reload this page.</p>
        ) : health ? (
          <>
            <p className="big">It works.</p>
            <p>This page is React. The answer came from {health.goVersion}.</p>
          </>
        ) : (
          <p>Asking the Go program…</p>
        )}
      </section>
    </main>
  )
}
