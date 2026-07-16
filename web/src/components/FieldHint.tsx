interface FieldHintProps {
  text: string
}

export function FieldHint({ text }: FieldHintProps) {
  return (
    <span className="field-hint">
      <button type="button" className="field-hint-trigger" aria-label={text}>?</button>
      <span className="field-hint-popover" role="tooltip">{text}</span>
    </span>
  )
}
