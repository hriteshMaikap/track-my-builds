import { useEffect, useRef } from 'react'
import { Link } from './router'

// The pixel letters, drawn for this project. Each is 7 rows of 5 pixels,
// written as 7 pairs of hex digits.
const LETTERS: Record<string, string> = {
  A: '0E11111F111111', B: '1E11111E11111E', C: '0E11101010110E', D: '1E11111111111E', E: '1F10101E10101F',
  F: '1F10101E101010', G: '0E11101711110F', H: '1111111F111111', I: '0E04040404040E', J: '0702020202120C',
  K: '11121418141211', L: '1010101010101F', M: '111B1515111111', N: '11111915131111', O: '0E11111111110E',
  P: '1E11111E101010', Q: '0E11111115120D', R: '1E11111E141211', S: '0F10100E01011E', T: '1F040404040404',
  U: '1111111111110E', V: '11111111110A04', W: '1111111515150A', X: '11110A040A1111', Y: '11110A04040404',
  Z: '1F01020408101F', 0: '0E11131519110E', 1: '040C040404040E', 2: '0E11010204081F', 3: '1F02040201110E',
  4: '02060A121F0202', 5: '1F101E0101110E', 6: '0608101E11110E', 7: '1F010204080808', 8: '0E11110E11110E',
  9: '0E11110F01020C', '-': '0000001F000000', '/': '01010204081010',
}

/** The lit pixels of a text, as [x, y] pairs. */
function pixels(text: string): [number, number][] {
  const lit: [number, number][] = []
  ;[...text.toUpperCase()].forEach((character, index) => {
    const rows = LETTERS[character]
    if (!rows) return // a space, or a character we haven't drawn
    for (let y = 0; y < 7; y++) {
      const row = parseInt(rows.slice(y * 2, y * 2 + 2), 16)
      for (let x = 0; x < 5; x++) {
        if ((row >> (4 - x)) & 1) lit.push([index * 6 + x, y])
      }
    }
  })
  return lit
}

/** Pixel lettering, for titles only: it is hard to read when small. */
export function PixelText({ text, size = 3 }: { text: string; size?: number }) {
  const width = text.length * 6 - 1
  return (
    <svg className="pixel-text" role="img" aria-label={text} width={width * size} height={7 * size} viewBox={`0 0 ${width} 7`}>
      <path fill="currentColor" d={pixels(text).map(([x, y]) => `M${x} ${y}h1v1h-1z`).join('')} />
    </svg>
  )
}

const DOT = 6 // size of one scoreboard dot, in screen pixels
const HEIGHT = 78

type ScoreProps = { value: string; label: string; detail: string; to: string }

/** One number on the pinball scoreboard. It opens what is behind it. */
export function Score({ value, label, detail, to }: ScoreProps) {
  const canvas = useRef<HTMLCanvasElement>(null)

  useEffect(() => {
    const element = canvas.current!
    const draw = () => {
      const width = element.clientWidth
      const ratio = window.devicePixelRatio || 1
      element.width = width * ratio
      element.height = HEIGHT * ratio
      const pen = element.getContext('2d')!
      pen.scale(ratio, ratio)
      const lit = new Set(pixels(value).map(([x, y]) => `${x + 3},${y + 3}`))
      for (let y = 0; y * DOT < HEIGHT; y++) {
        for (let x = 0; x * DOT < width; x++) {
          pen.fillStyle = lit.has(`${x},${y}`) ? '#ffa63d' : '#1e1307'
          pen.fillRect(x * DOT + 0.5, y * DOT + 0.5, DOT - 1, DOT - 1)
        }
      }
    }
    const observer = new ResizeObserver(draw) // draws now, and after each resize
    observer.observe(element)
    return () => observer.disconnect()
  }, [value])

  return (
    <div className="score">
      <canvas ref={canvas} aria-hidden="true" />
      <p>
        <span className="hidden">{value} </span>
        {to.startsWith('#') ? <a href={to}>{label}</a> : <Link to={to}>{label}</Link>}
      </p>
      <p className="detail">{detail}</p>
    </div>
  )
}
