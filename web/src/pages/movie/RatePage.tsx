import { useEffect, useState } from 'react'
import type { Tag, UserMovie } from '../../api/types'
import { tagsApi } from '../../api/tags'
import { api } from '../../api/client'
import type { Navigate } from '../../shared/lib/navigation'
import { Shell } from '../../widgets/app-shell/Shell'
import { useResource } from '../../shared/hooks/useResource'
import { useMutation } from '../../shared/hooks/useMutation'
import { ErrorState, SkeletonList } from '../../shared/ui/Feedback'
import { RatingForm } from '../../features/rating/RatingForm'
import { movieMetadata } from '../../entities/movie/metadata'
// Введённое на экране оценки: переживает переход к созданию тега.
export interface RateDraft {
  rating: number
  review: string
}

function RateEditor({
  item,
  tags,
  draft,
  tagDraft,
  onNewTag,
  back,
  changed,
}: {
  item: UserMovie
  // undefined — теги не загрузились: оценка сохраняется без них.
  tags?: Tag[]
  draft?: RateDraft
  tagDraft?: number[]
  onNewTag: (draft: RateDraft, tagIds: number[]) => void
  back: () => void
  changed: (message: string) => void
}) {
  const mutation = useMutation()
  const saved = (item.tags ?? []).map((tag) => tag.id)
  return (
    <RatingForm
      title={`${item.movie.title} · ${movieMetadata(item.movie)}`}
      initialRating={draft?.rating ?? item.user_rating}
      initialReview={draft?.review ?? item.review}
      tags={tags}
      initialTagIds={tagDraft ?? saved}
      onNewTag={(rating, review, tagIds) =>
        onNewTag({ rating, review }, tagIds)
      }
      busy={mutation.busy}
      error={mutation.error}
      onSave={(rating, review, tagIds) =>
        void mutation.execute(
          async () => {
            await api.updateMovie(item.id, {
              status: 'watched',
              user_rating: rating,
              review,
            })
            // Теги — отдельным запросом и только если набор изменился.
            if (
              tags &&
              (tagIds.length !== saved.length ||
                tagIds.some((tagId) => !saved.includes(tagId)))
            )
              await tagsApi.setMovieTags(item.id, tagIds)
          },
          () => {
            changed('Просмотр сохранён')
            back()
          },
        )
      }
    />
  )
}
export function RatePage({
  id,
  draft,
  tagDraft,
  onDraft,
  onTagDraft,
  navigate,
  back,
  changed,
}: {
  id: number
  // Черновики из App — только начальные значения: страница забирает их
  // при открытии и сразу удаляет из App.
  draft?: RateDraft
  tagDraft?: number[]
  onDraft: (draft: RateDraft | undefined) => void
  onTagDraft: (ids: number[] | undefined) => void
  navigate: Navigate
  back: () => void
  changed: (message: string) => void
}) {
  const resource = useResource((signal) => api.getMovie(id, signal), id)
  const tags = useResource((signal) => tagsApi.listTags(signal), id)
  const [initial] = useState({ draft, tagDraft })
  useEffect(() => {
    onDraft(undefined)
    onTagDraft(undefined)
    // Только при открытии страницы.
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [])
  return (
    <Shell
      title={
        resource.data?.movie.media_type === 'tv'
          ? 'Как тебе сериал?'
          : resource.data
            ? 'Как тебе фильм?'
            : 'Оценка и отзыв'
      }
      navigate={navigate}
      onBack={back}
    >
      {resource.loading || tags.loading ? (
        <SkeletonList />
      ) : resource.error ? (
        <ErrorState message={resource.error} onRetry={resource.retry} />
      ) : (
        resource.data && (
          <RateEditor
            item={resource.data}
            tags={tags.data?.items}
            draft={initial.draft}
            tagDraft={initial.tagDraft}
            onNewTag={(value, tagIds) => {
              onDraft(value)
              onTagDraft(tagIds)
              navigate(`/tags/new?movie=${id}`)
            }}
            back={back}
            changed={changed}
          />
        )
      )}
    </Shell>
  )
}
