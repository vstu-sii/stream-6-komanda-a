import { Eye, SlidersHorizontal } from 'lucide-react'
import type { KeyboardEvent } from 'react'

export type EditorTab = 'data' | 'preview'

const tabs = [
  { id: 'data', label: 'Данные', Icon: SlidersHorizontal },
  { id: 'preview', label: 'Предпросмотр', Icon: Eye },
] as const

export function EditorTabs({ active, onSelect }: { active: EditorTab; onSelect: (tab: EditorTab) => void }) {
  function navigate(event: KeyboardEvent<HTMLButtonElement>) {
    let next: EditorTab
    switch (event.key) {
      case 'ArrowLeft':
      case 'ArrowRight': next = active === 'data' ? 'preview' : 'data'; break
      case 'Home': next = 'data'; break
      case 'End': next = 'preview'; break
      default: return
    }
    event.preventDefault()
    onSelect(next)
    document.getElementById('tab-' + next)?.focus()
  }

  return <div className="ae-tabs" role="tablist" aria-label="Редактор анонса">
    {tabs.map(({ id, label, Icon }) => <button key={id} type="button" role="tab" id={'tab-' + id}
      aria-controls={'panel-' + id} aria-selected={active === id} tabIndex={active === id ? 0 : -1}
      onClick={() => onSelect(id)} onKeyDown={navigate}>
      <Icon size={17} aria-hidden="true" />{label}
    </button>)}
  </div>
}
