import { tagsApi } from '../../api/tags'
import type { Tag } from '../../api/types'
import { NewTagTile, TagTile } from '../../entities/tag/TagTile'
import { splitTags } from '../../features/tags/model'
import { useResource } from '../../shared/hooks/useResource'
import type { Navigate } from '../../shared/lib/navigation'
import { EmptyState, ErrorState } from '../../shared/ui/Feedback'
import { Shell } from '../../widgets/app-shell/Shell'

function TagGrid({
  tags,
  navigate,
  withNew,
}: {
  tags: Tag[]
  navigate: Navigate
  withNew: boolean
}) {
  return (
    <div className="tag-grid">
      {tags.map((tag) => (
        <TagTile
          key={tag.id}
          tag={tag}
          onOpen={() => navigate(`/tags/${tag.id}`)}
        />
      ))}
      {withNew && <NewTagTile onOpen={() => navigate('/tags/new')} />}
    </div>
  )
}

// «Мои теги»: избранные отдельным разделом сверху, затем остальные
// и плитка «Новый тег». Без избранных — одна сетка без подписей.
export function TagsPage({
  revision,
  navigate,
  back,
}: {
  revision: number
  navigate: Navigate
  back: () => void
}) {
  const { data, error, loading, retry } = useResource(
    (signal) => tagsApi.listTags(signal),
    revision,
  )
  const tags = data?.items ?? []
  const { favorites, others } = splitTags(tags)
  return (
    <Shell
      title="Теги"
      subtitle="Свои метки: настроение, компания, повод."
      navigate={navigate}
      onBack={back}
      tab="none"
    >
      {loading ? (
        <div className="tag-grid" role="status" aria-label="Загружаем теги">
          {[1, 2, 3, 4].map((i) => (
            <div key={i} className="skeleton tag-tile-skeleton" />
          ))}
        </div>
      ) : error ? (
        <ErrorState message={error} onRetry={retry} />
      ) : !tags.length ? (
        <EmptyState
          symbol="🏷️"
          title="Тегов пока нет"
          description="Теги — твои собственные подборки: «На вечер», «С друзьями», «Пересмотреть». Отмечай ими фильмы в карточке и находи нужное за секунду."
          action="＋ Создать первый тег"
          primary
          onAction={() => navigate('/tags/new')}
        />
      ) : favorites.length ? (
        <>
          <section className="tag-section" aria-label="Избранные теги">
            <h2 className="section-label">Избранные</h2>
            <TagGrid tags={favorites} navigate={navigate} withNew={false} />
          </section>
          <section className="tag-section" aria-label="Все теги">
            <h2 className="section-label">Все теги</h2>
            <TagGrid tags={others} navigate={navigate} withNew />
          </section>
        </>
      ) : (
        <TagGrid tags={tags} navigate={navigate} withNew />
      )}
    </Shell>
  )
}
