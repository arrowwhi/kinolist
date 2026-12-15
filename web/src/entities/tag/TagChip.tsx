import type { MovieTag } from '../../api/types'
import { tagEmoji } from '../../features/tags/model'
import { PlusIcon } from './PlusIcon'

// Чип тега «эмодзи + название»: в карточке фильма — нейтральный,
// в фильтрах — обычный или выбранный. Длинное название не обрезается.
export function TagChip({
  tag,
  variant,
  active = false,
  onClick,
}: {
  tag: MovieTag
  variant: 'card' | 'filter'
  active?: boolean
  onClick: () => void
}) {
  return (
    <button
      type="button"
      className={[
        'tag-chip',
        `tag-chip--${variant}`,
        active ? 'tag-chip--active' : '',
      ].join(' ')}
      aria-pressed={variant === 'filter' ? active : undefined}
      onClick={onClick}
    >
      <span className="tag-chip__emoji" aria-hidden="true">
        {tagEmoji(tag)}
      </span>
      <span>{tag.name}</span>
    </button>
  )
}

// Пунктирный чип «＋»: круглый 32×32 или с подписью «＋ Добавить теги».
export function TagAddChip({
  label,
  ariaLabel,
  onClick,
}: {
  label?: string
  ariaLabel?: string
  onClick: () => void
}) {
  return (
    <button
      type="button"
      className={`tag-add ${label ? 'tag-add--label' : ''}`}
      aria-label={label ? undefined : ariaLabel}
      title={label ? undefined : ariaLabel}
      onClick={onClick}
    >
      <PlusIcon size={label ? 12 : 14} />
      {label}
    </button>
  )
}
