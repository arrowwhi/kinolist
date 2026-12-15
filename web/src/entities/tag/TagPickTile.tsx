import type { Tag } from '../../api/types'
import { tagEmoji } from '../../features/tags/model'
import { PlusIcon } from './PlusIcon'

// Плитка выбора тега у фильма: обычная или отмеченная галочкой.
export function TagPickTile({
  tag,
  selected,
  onToggle,
}: {
  tag: Tag
  selected: boolean
  onToggle: () => void
}) {
  return (
    <button
      type="button"
      className={`tag-pick ${selected ? 'tag-pick--selected' : ''}`}
      aria-pressed={selected}
      onClick={onToggle}
    >
      {selected && (
        <span className="tag-pick__check" aria-hidden="true">
          ✓
        </span>
      )}
      <span className="tag-pick__emoji" aria-hidden="true">
        {tagEmoji(tag)}
      </span>
      <span className="tag-pick__name">{tag.name}</span>
    </button>
  )
}

export function NewTagPickTile({ onOpen }: { onOpen: () => void }) {
  return (
    <button type="button" className="tag-pick tag-pick--new" onClick={onOpen}>
      <PlusIcon size={24} />
      <span className="tag-pick__name">Новый тег</span>
    </button>
  )
}
