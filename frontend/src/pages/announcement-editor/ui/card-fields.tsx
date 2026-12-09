import { Plus, Trash2 } from 'lucide-react'
import { parseRubles } from '@/entities/event'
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
  function changeTariff(index: number, patch: Partial<TariffFields>) {
    const tariffs = fields.tariffs.map((tariff, position) => position === index ? { ...tariff, ...patch } : tariff)
    onChange({ ...fields, tariffs })
  }
  return (
    <fieldset className="ae-fields" disabled={disabled}>
      <label className="ae-field">Название мероприятия
        <input value={fields.title} onChange={e => changeField('title', e.target.value)} />
      </label>
      <div className="ae-pair">
        <label className="ae-field">Дата
          <input type="date" value={fields.date} onChange={e => changeField('date', e.target.value)} />
        </label>
        <label className="ae-field">Время
          <input type="time" value={fields.time} onChange={e => changeField('time', e.target.value)} />
        </label>
      </div>
      <label className="ae-field">Часовой пояс
        <input value={fields.timeZone} placeholder="Например, Europe/Volgograd"
          onChange={e => changeField('timeZone', e.target.value)} />
      </label>
      <label className="ae-field">Место
        <input value={fields.location} placeholder="Адрес или онлайн-площадка"
          onChange={e => changeField('location', e.target.value)} />
      </label>
      <div className="ae-tariffs">
        <h3>Тарифы</h3>
        {fields.tariffs.length === 0 && <p className="ae-note">Стоимость требует уточнения. Для бесплатного участия добавьте тариф с ценой 0 ₽.</p>}
        {fields.tariffs.map((tariff, i) => <fieldset className="ae-tariff" key={i}>
          <legend>Тариф {i + 1}</legend>
          <div className="ae-tariff-row">
            <label className="ae-field">Название тарифа
              <input aria-label={'Название тарифа ' + (i + 1)} value={tariff.label}
                onChange={e => changeTariff(i, { label: e.target.value })} />
            </label>
            <label className="ae-field">Стоимость, ₽
              <input aria-label={'Стоимость тарифа ' + (i + 1) + ', ₽'} inputMode="decimal" value={tariff.price}
                aria-invalid={parseRubles(tariff.price) === null} placeholder="0,00"
                onChange={e => changeTariff(i, { price: e.target.value })} />
            </label>
          </div>
          <label className="ae-field">Условие
            <input aria-label={'Условие тарифа ' + (i + 1)} value={tariff.condition}
              placeholder="Если есть" onChange={e => changeTariff(i, { condition: e.target.value })} />
          </label>
          <button type="button" className="ae-text-button" aria-label={'Удалить тариф ' + (i + 1)}
            onClick={() => onChange({ ...fields, tariffs: fields.tariffs.filter((_, n) => n !== i) })}>
            <Trash2 size={15} aria-hidden="true" /> Удалить тариф
          </button>
        </fieldset>)}
        <button type="button" className="ae-button ae-secondary" onClick={() => onChange({
          ...fields, tariffs: [...fields.tariffs, { label: '', price: '', currency: 'RUB', condition: '' }],
        })}><Plus size={16} aria-hidden="true" />Добавить тариф</button>
      </div>
    </fieldset>
  )
}
