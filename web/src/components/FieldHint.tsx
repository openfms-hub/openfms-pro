import { useEffect, useRef, useState } from 'react'

interface FieldHintProps {
  text: string
}

export function FieldHint({ text }: FieldHintProps) {
  const [open, setOpen] = useState(false)
  const rootRef = useRef<HTMLSpanElement>(null)

  useEffect(() => {
    if (!open) return

    function handlePointerDown(event: PointerEvent) {
      if (!rootRef.current?.contains(event.target as Node)) {
        setOpen(false)
      }
    }

    function handleKeyDown(event: KeyboardEvent) {
      if (event.key === 'Escape') {
        setOpen(false)
      }
    }

    document.addEventListener('pointerdown', handlePointerDown)
    document.addEventListener('keydown', handleKeyDown)
    return () => {
      document.removeEventListener('pointerdown', handlePointerDown)
      document.removeEventListener('keydown', handleKeyDown)
    }
  }, [open])

  return (
    <span className={`field-hint${open ? ' is-open' : ''}`} ref={rootRef}>
      <button
        type="button"
        className="field-hint-trigger"
        aria-label={text}
        aria-expanded={open}
        onClick={() => setOpen(value => !value)}
      >
        ?
      </button>
      <span className="field-hint-popover" role="tooltip">{text}</span>
    </span>
  )
}
