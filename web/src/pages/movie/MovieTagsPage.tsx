import { useEffect, useState } from 'react'
import { api } from '../../api/client'
import { tagsApi } from '../../api/tags'
import type { Tag, UserMovie } from '../../api/types'
import { NewTagPickTile, TagPickTile } from '../../entities/tag/TagPickTile'
import { selectedTagIds, toggleTagId } from '../../features/tags/model'
import { useMutation } from '../../shared/hooks/useMutation'
import { useResource } from '../../shared/hooks/useResource'
import { haptic } from '../../shared/lib/telegram'
import type { Navigate } from '../../shared/lib/navigation'
import { Button } from '../../shared/ui/Button'
import {
  EmptyState,
  ErrorState,
  InlineError,
  SkeletonList,
} from '../../shared/ui/Feedback'
import { Shell } from '../../widgets/app-shell/Shell'

interface DraftProps {
  // Черновик выбора кладётся в App только при переходе к созданию тега:
  // страница забирает его при открытии и сразу удаляет из App.
  draft?: number[]
  onDraft: (ids: number[] | undefined) => void
}

function TagPicker({
  item,
  tags,
  choice,
  onChoice,
  onDraft,
  navigate,
  close,
  changed,
}: {
  item: UserMovie
  tags: Tag[]
  // Выбор на экране; null — ещё не меняли, показан сохранённый набор.
  choice: number[] | null
  onChoice: (ids: number[]) => void
  onDraft: (ids: number[]) => void
  navigate: Navigate
  close: () => void
  changed: (message: string) => void
}) {
  const mutation = useMutation()
  const chosen = choice ?? item.tags.map((tag) => tag.id)
  const selected = selectedTagIds(tags, chosen)
  const createTag = () => {
    // Черновик уходит в App перед переходом: новый тег добавится к
    // отмеченным, а вернувшись, страница заберёт его обратно.
    onDraft(chosen)
    navigate(`/tags/new?movie=${item.id}`)
  }
  if (!tags.length)
    return (
      <EmptyState
        symbol="🏷️"
        title="У тебя пока нет тегов"
        description="Создай первый тег — он сразу отметит этот фильм. Например, «На вечер» или «Пересмотреть»."
        action="＋ Создать тег"
        primary
        onAction={createTag}
      />
    )
  return (
    <form
      className="stack tag-picker"
      onSubmit={(e) => {
        e.preventDefault()
        void mutation.execute(
          () => tagsApi.setMovieTags(item.id, selected),
          () => {
            changed('Теги сохранены')
            close()
          },
        )
      }}
    >
      <div className="tag-pick-grid">
        {tags.map((tag) => (
          <TagPickTile
            key={tag.id}
            tag={tag}
            selected={selected.includes(tag.id)}
            onToggle={() => {
              if (mutation.busy) return
              haptic('select')
              onChoice(toggleTagId(selected, tag.id))
            }}
          />
        ))}
        <NewTagPickTile onOpen={createTag} />
      </div>
      <p className="muted tag-picker__caption">
        Отмечено {selected.length} из {tags.length}. Теги видишь только ты.
      </p>
      <InlineError message={mutation.error} />
      <div className="form-actions tag-picker__actions">
        <Button type="submit" busy={mutation.busy}>
          Сохранить теги
        </Button>
        <Button variant="secondary" disabled={mutation.busy} onClick={close}>
          Отмена
        </Button>
      </div>
    </form>
  )
}

// «Теги фильма» (Т09/Т10): мультивыбор плитками, создание тега по пути.
export function MovieTagsPage({
  id,
  draft,
  onDraft,
  navigate,
  back,
  changed,
}: DraftProps & {
  id: number
  navigate: Navigate
  back: () => void
  changed: (message: string) => void
}) {
  const movie = useResource((signal) => api.getMovie(id, signal), id)
  const tags = useResource((signal) => tagsApi.listTags(signal), id)
  // Черновик из App — только начальное значение; в App он больше не нужен.
  const [choice, setChoice] = useState<number[] | null>(draft ?? null)
  useEffect(() => {
    onDraft(undefined)
    // Только при открытии страницы.
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [])
  const close = back
  const failed = movie.error || tags.error
  return (
    <Shell
      title={movie.data?.movie.title ?? 'Теги фильма'}
      subtitle={<span className="tag-picker__subtitle">Теги</span>}
      navigate={navigate}
      onBack={close}
    >
      {movie.loading || tags.loading ? (
        <SkeletonList />
      ) : failed ? (
        <ErrorState
          message={failed}
          onRetry={() => {
            if (movie.error) movie.retry()
            if (tags.error) tags.retry()
          }}
        />
      ) : (
        movie.data &&
        tags.data && (
          <TagPicker
            item={movie.data}
            tags={tags.data.items}
            choice={choice}
            onChoice={setChoice}
            onDraft={onDraft}
            navigate={navigate}
            close={close}
            changed={changed}
          />
        )
      )}
    </Shell>
  )
}
