import { useMemo } from 'react'
import type { ReactNode } from 'react'
import { api } from '../../api/client'
import { useResource } from '../../shared/hooks/useResource'
import { contentCount, mediaFilterLabel } from '../../entities/movie/metadata'
import type { DirectorStats, Genre, Tag } from '../../api/types'
import { plural } from '../../shared/lib/format'
import { tagEmoji, tagEmptyState, tagSummary } from '../../features/tags/model'
import type { Navigate } from '../../shared/lib/navigation'
import { Shell } from '../../widgets/app-shell/Shell'
import { Button } from '../../shared/ui/Button'
import { Chip } from '../../shared/ui/Chip'
import { Field } from '../../shared/ui/Field'
import { EmptyState, ErrorState, SkeletonList } from '../../shared/ui/Feedback'
import { useDebounced } from '../../shared/hooks/useDebounced'
import { useCollection } from '../../features/collection/useCollection'
import { CollectionStats } from '../../features/collection/CollectionStats'
import { groupMovies } from '../../features/collection/model'
import type {
  CollectionFilters,
  CollectionStatus,
} from '../../features/collection/model'
import { MovieCard } from '../../entities/movie/MovieCard'
export interface CollectionPreferences {
  filters: CollectionFilters
  search: string
}
export function CollectionPage({
  status,
  genre,
  director,
  tag,
  actions,
  genres,
  preferences,
  onPreferences,
  revision,
  navigate,
  back,
}: {
  status: CollectionStatus
  genre?: Genre
  director?: DirectorStats
  // Страница тега: список ограничен тегом, сверху строка действий.
  tag?: Tag
  actions?: ReactNode
  genres: Genre[]
  preferences: CollectionPreferences
  onPreferences: (value: CollectionPreferences) => void
  revision: number
  navigate: Navigate
  back: () => void
}) {
  const { filters, search } = preferences
  const directorIds = director
    ? [director.id]
    : filters.directors?.map((d) => d.id)
  const scoped = Boolean(genre || director || tag)
  const genreResource = useResource(
    (signal) => api.collectionGenres(signal, filters.mediaType, directorIds),
    JSON.stringify([revision, filters.mediaType, directorIds]),
  )
  const genreStats = genreResource.data?.items ?? []
  const query = useDebounced(search)
  const collection = useCollection(status, filters, query, revision, {
    genreId: genre?.id,
    directorId: director?.id,
    tagId: tag?.id,
  })
  const { page, summary, loading, error } = collection
  const groups = useMemo(
    () => groupMovies(page?.items ?? [], filters.groupBy, status, filters.sort),
    [page, filters.groupBy, status, filters.sort],
  )
  const watched = status === 'watched'
  const scopePath = director
    ? `/directors/${director.id}`
    : tag
      ? `/tags/${tag.id}`
      : `/genres/${genre?.id}`
  const scope = director
    ? `/directors/${director.id}?status=${status}`
    : tag
      ? `/tags/${tag.id}?status=${status}`
      : genre
        ? `/genres/${genre.id}?status=${status}`
        : `/collection/${status}`
  const openFilters = () =>
    navigate(`/filters?return=${encodeURIComponent(scope)}`)
  const chooseGenre = (id: number | null) =>
    onPreferences({
      ...preferences,
      filters: { ...filters, genreIds: id == null ? [] : [id] },
    })
  const usedGenres = genreStats.filter((g) =>
    status === 'all'
      ? g.watched_count + g.want_to_watch_count > 0
      : watched
        ? g.watched_count > 0
        : g.want_to_watch_count > 0,
  )
  const genreLabel =
    genre?.name_ru ??
    (filters.genreIds.length
      ? genres
          .filter((g) => filters.genreIds.includes(g.id))
          .map((g) => g.name_ru)
          .join(', ')
      : 'все жанры')
  const filterLabel = [
    genreLabel,
    !director && filters.directors?.length
      ? filters.directors.map((d) => d.name).join(', ')
      : '',
    !tag && filters.tagIds.length
      ? `${filters.tagIds.length} ${plural(filters.tagIds.length, ['тег', 'тега', 'тегов'])}`
      : '',
  ]
    .filter(Boolean)
    .join(' · ')
  const statusPath = (value: CollectionStatus) => `${scopePath}?status=${value}`
  const hasFilters = Boolean(
    filters.genreIds.length ||
    filters.mediaType ||
    (!director && filters.directors?.length) ||
    (!tag && filters.tagIds.length),
  )
  const tagEmpty = tag && !query && !hasFilters
  const searchField = (
    <Field
      type="search"
      aria-label={
        director ? 'Поиск среди работ режиссёра' : 'Поиск в коллекции'
      }
      placeholder={
        director
          ? 'Поиск среди работ режиссёра'
          : watched && !tag
            ? 'Поиск среди просмотренных'
            : 'Поиск в коллекции'
      }
      value={search}
      onChange={(e) =>
        onPreferences({ ...preferences, search: e.target.value })
      }
    />
  )
  return (
    <Shell
      title={
        tag
          ? `${tagEmoji(tag)} ${tag.name}`
          : (director?.name ??
            genre?.name_ru ??
            (watched ? 'Просмотрено' : 'На потом'))
      }
      subtitle={
        tag
          ? tagSummary(tag)
          : director
            ? 'Фильмы и сериалы из твоей коллекции.'
            : genre
              ? `Коллекция жанра «${genre.name_ru}»`
              : watched
                ? 'Истории, которые остались с тобой.'
                : 'Твоя следующая хорошая история.'
      }
      navigate={navigate}
      onBack={back}
      tab={
        tag
          ? 'none'
          : director
            ? undefined
            : genre
              ? 'genres'
              : status === 'all'
                ? 'want_to_watch'
                : status
      }
    >
      {actions}
      {tag && searchField}
      <Button variant="secondary" onClick={openFilters}>
        Фильтры и сортировка
      </Button>
      {scoped ? (
        <div className="chips">
          <Chip
            active={status === 'want_to_watch'}
            onClick={() => navigate(statusPath('want_to_watch'), true)}
          >
            На потом
          </Chip>
          <Chip
            active={watched}
            onClick={() => navigate(statusPath('watched'), true)}
          >
            Просмотрено
          </Chip>
          <Chip
            active={status === 'all'}
            onClick={() => navigate(statusPath('all'), true)}
          >
            Все
          </Chip>
        </div>
      ) : watched ? (
        <div className="chips">
          <Chip
            active={filters.sort === 'watched_at'}
            onClick={() =>
              onPreferences({
                ...preferences,
                filters: { ...filters, sort: 'watched_at', order: 'desc' },
              })
            }
          >
            По дате
          </Chip>
          <Chip
            active={filters.sort === 'user_rating'}
            onClick={() =>
              onPreferences({
                ...preferences,
                filters: { ...filters, sort: 'user_rating', order: 'desc' },
              })
            }
          >
            По оценке
          </Chip>
          <Chip active={filters.genreIds.length > 0} onClick={openFilters}>
            Жанр{filters.genreIds.length ? ` · ${filters.genreIds.length}` : ''}
          </Chip>
        </div>
      ) : (
        <div className="chips">
          <Chip
            active={!filters.genreIds.length}
            onClick={() => chooseGenre(null)}
          >
            Все
            {summary && !filters.genreIds.length
              ? ` ${summary.movie_count}`
              : ''}
          </Chip>
          {usedGenres.slice(0, 5).map((g) => (
            <Chip
              key={g.id}
              active={filters.genreIds.includes(g.id)}
              onClick={() =>
                chooseGenre(filters.genreIds.includes(g.id) ? null : g.id)
              }
            >
              {g.name_ru}
            </Chip>
          ))}
        </div>
      )}
      {(watched || director) && !tag && summary && (
        <CollectionStats
          summary={summary}
          filterLabel={filterLabel}
          mediaType={filters.mediaType}
          showRatedCount={Boolean(director)}
        />
      )}
      {!watched && !director && !tag && (
        <p className="muted small collection-caption" aria-live="polite">
          По фильтрам · {mediaFilterLabel(filters.mediaType)} · {filterLabel}
          {summary
            ? ` · ${contentCount(summary.movie_count, filters.mediaType)}`
            : ''}
        </p>
      )}
      {!tag && searchField}
      {loading ? (
        <SkeletonList />
      ) : error && !page ? (
        <ErrorState message={error} onRetry={collection.retry} />
      ) : page?.items.length === 0 && tag && tagEmpty ? (
        <EmptyState {...tagEmptyState(status, tag.name)} />
      ) : page?.items.length === 0 ? (
        <EmptyState
          title={
            query
              ? 'Ничего не найдено'
              : watched
                ? 'Истории ещё впереди'
                : 'Хорошее кино начинается здесь'
          }
          description={
            query
              ? 'Попробуй другое название или измени фильтры.'
              : hasFilters || scoped
                ? 'По выбранным фильтрам пока ничего нет.'
                : watched
                  ? 'Отметь фильм или сериал просмотренным — он появится здесь.'
                  : 'Добавь фильм или сериал по названию или ссылке на рилс.'
          }
          action={
            query || hasFilters
              ? 'Сбросить поиск и фильтры'
              : 'Добавить в коллекцию'
          }
          onAction={() =>
            query || hasFilters
              ? onPreferences({
                  filters: {
                    ...filters,
                    genreIds: [],
                    directors: [],
                    tagIds: [],
                    mediaType: undefined,
                  },
                  search: '',
                })
              : navigate('/add')
          }
        />
      ) : (
        <div className="movie-groups">
          {groups.map((group) => (
            <section key={group.title || 'all'} className="movie-group">
              {group.title && <h2 className="section-label">{group.title}</h2>}
              {group.items.map((item) => (
                <MovieCard
                  key={item.id}
                  item={item}
                  onOpen={(id) => navigate(`/movie/${id}`)}
                />
              ))}
            </section>
          ))}
        </div>
      )}
      {error && page && (
        <ErrorState message={error} onRetry={collection.loadMore} />
      )}
      {collection.hasMore && (
        <Button
          variant="secondary"
          busy={collection.loadingMore}
          onClick={collection.loadMore}
        >
          Показать ещё
        </Button>
      )}
    </Shell>
  )
}
