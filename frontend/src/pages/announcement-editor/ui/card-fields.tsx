import { useRef, useState } from 'react'
import { ChevronDown, Plus, Trash2 } from 'lucide-react'
import { displayPrice, parseRubles } from '@/entities/event'
import type { CardFields, TariffFields } from '../model/form'

interface Props {
  fields: CardFields
  onChange: (fields: CardFields) => void
  disabled: boolean
}

export function EventFields({ fields, onChange, disabled }: Props) {
  function changeField(name: Exclude<keyof CardFields, 'tariffs'>, value: string) {
    onChange({ ...fields, [name]: value })
  }

  return <fieldset className="ae-fields" disabled={disabled} aria-label="Данные мероприятия">
    <section className="ae-section">
      <h2>Мероприятие</h2>
      <div className="ae-inputs">
        <label className="ae-field">Название мероприятия
          <input value={fields.title} onChange={e => changeField('title', e.target.value)} />
        </label>
        <div className="ae-when">
          <label className="ae-field">Дата
            <input type="date" value={fields.date} onChange={e => changeField('date', e.target.value)} />
          </label>
          <label className="ae-field">Время
            <input type="time" value={fields.time} onChange={e => changeField('time', e.target.value)} />
          </label>
          <label className="ae-field">Часовой пояс
            <input value={fields.timeZone} placeholder="Europe/Volgograd" onChange={e => changeField('timeZone', e.target.value)} />
          </label>
        </div>
        <label className="ae-field">Место
          <input value={fields.location} placeholder="Адрес или онлайн-площадка" onChange={e => changeField('location', e.target.value)} />
        </label>
      </div>
    </section>
    <section className="ae-section">
      <h2>Тарифы</h2>
      <TariffList tariffs={fields.tariffs} onChange={tariffs => onChange({ ...fields, tariffs })} />
    </section>
  </fieldset>
}

function TariffList({ tariffs, onChange }: { tariffs: TariffFields[]; onChange: (tariffs: TariffFields[]) => void }) {
  const [expanded, setExpanded] = useState<number | null>(null)
  const addButton = useRef<HTMLButtonElement>(null)
  const focusNewName = useRef(false)

  function update(index: number, patch: Partial<TariffFields>) {
    onChange(tariffs.map((tariff, i) => i === index ? { ...tariff, ...patch } : tariff))
  }
  function add() {
    focusNewName.current = true
    setExpanded(tariffs.length)
    onChange([...tariffs, { label: '', price: '', currency: 'RUB', condition: '' }])
  }
  function remove(index: number) {
    setExpanded(null)
    onChange(tariffs.filter((_, i) => i !== index))
    addButton.current?.focus()
  }

  return <div className="ae-tariffs">
    {tariffs.length === 0 && <p className="ae-note">Стоимость требует уточнения. Для бесплатного участия добавьте тариф с ценой 0 ₽.</p>}
    {tariffs.map((tariff, i) => {
      const amount = parseRubles(tariff.price)
      const open = expanded === i
      const number = i + 1
      return <div className="ae-tariff" key={i}>
        <button type="button" className="ae-tariff-summary" aria-expanded={open} aria-controls={'tariff-' + number}
          onClick={() => setExpanded(open ? null : i)}>
          <strong>{tariff.label.trim() || 'Тариф ' + number}</strong>
          <span>{amount === null ? 'Уточните цену' : displayPrice(amount)}</span><ChevronDown size={17} aria-hidden="true" />
        </button>
        <div className="ae-tariff-body" id={'tariff-' + number} hidden={!open}>
          <div className="ae-tariff-row">
            <label className="ae-field">Название тарифа
              <input aria-label={'Название тарифа ' + number} value={tariff.label}
                onChange={e => update(i, { label: e.target.value })}
                ref={element => {
                  if (element && open && focusNewName.current) {
                    focusNewName.current = false
                    element.focus()
                  }
                }} />
            </label>
            <label className="ae-field">Стоимость, ₽
              <input aria-label={'Стоимость тарифа ' + number + ', ₽'} inputMode="decimal" value={tariff.price}
                aria-invalid={amount === null} placeholder="0,00" onChange={e => update(i, { price: e.target.value })} />
            </label>
          </div>
          <label className="ae-field">Условие
            <input aria-label={'Условие тарифа ' + number} value={tariff.condition}
              placeholder="Если есть" onChange={e => update(i, { condition: e.target.value })} />
          </label>
          <button type="button" className="ae-link-button" aria-label={'Удалить тариф ' + number} onClick={() => remove(i)}>
            <Trash2 size={15} aria-hidden="true" />Удалить тариф
          </button>
        </div>
      </div>
    })}
    <button type="button" className="ae-link-button" ref={addButton} onClick={add}>
      <Plus size={16} aria-hidden="true" />Добавить тариф
    </button>
  </div>
}