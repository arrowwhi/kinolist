import { useState } from 'react'
import { tagsApi } from '../../api/tags'
import type { Genre, Tag } from '../../api/types'
import { withTagNotFound } from '../../features/tags/errors'
import { StarIcon } from '../../entities/tag/StarIcon'
import type { CollectionStatus } from '../../features/collection/model'
import { useMutation } from '../../shared/hooks/useMutation'
import { useResource } from '../../shared/hooks/useResource'
import type { Navigate } from '../../shared/lib/navigation'
import { ErrorState, InlineError, SkeletonList } from '../../shared/ui/Feedback'
import { Shell } from '../../widgets/app-shell/Shell'
import { CollectionPage } from '../collection/CollectionPage'
import type { CollectionPreferences } from '../collection/CollectionPage'

// Фильмы тега (Т05/Т06): список коллекции, ограниченный тегом, и строка
// действий — избранное и правка тега.
export function TagMoviesPage({
  id,
  ...props
}: {
  id: number
  status: CollectionStatus
  genres: Genre[]
  preferences: CollectionPreferences
  onPreferences: (value: CollectionPreferences) => void
  revision: number
  navigate: Navigate
  back: () => void
}) {
  const key = `${id}:${props.revision}`
  const resource = useResource(
    (signal) => withTagNotFound(tagsApi.getTag(id, signal)),
    key,
  )
  // Ответ PATCH избранного заменяет загруженный тег до следующей загрузки.
  const [updated, setUpdated] = useState<{ key: string; tag: Tag } | null>(null)
  const favorite = useMutation()
  const tag = updated?.key === key ? updated.tag : resource.data
  if (resource.loading || resource.error || !tag)
    return (
      <Shell title="Тег" navigate={props.navigate} onBack={props.back}>
        {resource.loading ? (
          <SkeletonList />
        ) : (
          <ErrorState
            message={resource.error || 'Такой тег не найден'}
            onRetry={resource.retry}
          />
        )}
      </Shell>
    )
  const actions = (
    <div className="stack stack--tight">
      <div className="tag-actions">
        <button
          type="button"
          className="tag-action"
          aria-pressed={tag.is_favorite}
          disabled={favorite.busy}
          onClick={() =>
            void favorite.execute(
              () =>
                tagsApi.updateTag(tag.id, { is_favorite: !tag.is_favorite }),
              (value) => setUpdated({ key, tag: value }),
            )
          }
        >
          <StarIcon filled={tag.is_favorite} />
          {tag.is_favorite ? 'В избранном' : 'В избранное'}
        </button>
        <button
          type="button"
          className="tag-action tag-action--muted"
          onClick={() => props.navigate(`/tags/${tag.id}/edit`)}
        >
          Изменить
        </button>
      </div>
      <InlineError message={favorite.error} />
    </div>
  )
  return <CollectionPage {...props} tag={tag} actions={actions} />
}
