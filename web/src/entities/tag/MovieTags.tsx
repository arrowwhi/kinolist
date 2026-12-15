import type { MovieTag } from '../../api/types'
import { TagAddChip, TagChip } from './TagChip'

// Блок «Теги» карточки фильма (Т07/Т08): чипы тегов и «＋» в конце ряда;
// без тегов — «＋ Добавить теги» справа от заголовка.
export function MovieTags({
  tags,
  onOpen,
  onEdit,
}: {
  tags: MovieTag[]
  onOpen: (id: number) => void
  onEdit: () => void
}) {
  if (!tags.length)
    return (
      <section className="movie-tags movie-tags--empty">
        <h2>Теги</h2>
        <TagAddChip label="Добавить теги" onClick={onEdit} />
      </section>
    )
  return (
    <section className="movie-tags stack stack--tight">
      <h2>Теги</h2>
      <div className="tag-chips">
        {tags.map((tag) => (
          <TagChip
            key={tag.id}
            tag={tag}
            variant="card"
            onClick={() => onOpen(tag.id)}
          />
        ))}
        <TagAddChip ariaLabel="Изменить теги" onClick={onEdit} />
      </div>
    </section>
  )
}
