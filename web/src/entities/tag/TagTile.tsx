import type { Tag } from '../../api/types'
import { tagCountLabel, tagEmoji } from '../../features/tags/model'
import { PlusIcon } from './PlusIcon'
import { StarIcon } from './StarIcon'

// Плитка тега в сетке «Мои теги»: эмодзи, звезда избранного и стрелка,
// название до двух строк и число фильмов.
export function TagTile({ tag, onOpen }: { tag: Tag; onOpen: () => void }) {
  return (
    <button type="button" className="tag-tile" onClick={onOpen}>
      <span className="tag-tile__top">
        <span className="tag-tile__emoji" aria-hidden="true">
          {tagEmoji(tag)}
        </span>
        <span className="tag-tile__marks" aria-hidden="true">
          {tag.is_favorite && <StarIcon filled />}
          <span>→</span>
        </span>
      </span>
      <strong className="tag-tile__name">{tag.name}</strong>
      <span className="tag-tile__caption">
        {tag.is_favorite && (
          <span className="visually-hidden">Избранный, </span>
        )}
        {tagCountLabel(tag)}
      </span>
    </button>
  )
}

export function NewTagTile({ onOpen }: { onOpen: () => void }) {
  return (
    <button type="button" className="tag-tile tag-tile--new" onClick={onOpen}>
      <span className="tag-tile__top">
        <PlusIcon size={24} />
      </span>
      <strong className="tag-tile__name">Новый тег</strong>
      <span className="tag-tile__caption">Эмодзи и название</span>
    </button>
  )
}
