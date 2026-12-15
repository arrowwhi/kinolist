import type { ListParams } from '../../api/client'
import type {
  DirectorSelection,
  MediaType,
  Status,
  UserMovie,
} from '../../api/types'
export type CollectionStatus = Status | 'all'
export type GroupBy = 'date' | 'genre' | 'none'
export interface CollectionFilters {
  directors?: DirectorSelection[]
  mediaType?: MediaType
  genreIds: number[]
  // Теги из фильтров; на странице тега не используются.
  tagIds: number[]
  sort: NonNullable<ListParams['sort']>
  order: 'asc' | 'desc'
  groupBy: GroupBy
}
export function defaultFilters(status: CollectionStatus): CollectionFilters {
  return {
    mediaType: undefined,
    genreIds: [],
    tagIds: [],
    sort: status === 'watched' ? 'watched_at' : 'added_at',
    order: 'desc',
    groupBy: 'date',
  }
}
// Работы режиссёра немногочисленны, поэтому по умолчанию идут одним списком.
export function directorFilters(status: CollectionStatus): CollectionFilters {
  return { ...defaultFilters(status), groupBy: 'none' }
}
// Раздел, внутри которого открыт список: жанр, режиссёр или тег страницы
// заменяют одноимённый фильтр.
export interface CollectionScope {
  genreId?: number
  directorId?: number
  tagId?: number
}
// Параметры запроса списка без пагинации.
export function collectionParams(
  status: CollectionStatus,
  filters: CollectionFilters,
  query: string,
  scope: CollectionScope = {},
): ListParams {
  return {
    status: status === 'all' ? undefined : status,
    mediaType: filters.mediaType,
    genreIds: scope.genreId ? [scope.genreId] : filters.genreIds,
    query,
    directorIds: scope.directorId
      ? [scope.directorId]
      : filters.directors?.map((d) => d.id),
    tagIds: scope.tagId ? [scope.tagId] : filters.tagIds,
    sort: filters.sort,
    order: filters.order,
    limit: 30,
  }
}
export function groupMovies(
  items: UserMovie[],
  groupBy: GroupBy,
  status: CollectionStatus,
  sort?: CollectionFilters['sort'],
) {
  // Разбивка по месяцам осмысленна, только когда список отсортирован по той
  // же дате: иначе она рвёт порядок, например рейтинг по оценке.
  const dateField = status === 'watched' ? 'watched_at' : 'added_at'
  if (groupBy === 'date' && sort && sort !== dateField) groupBy = 'none'
  if (groupBy === 'none') return [{ title: '', items }]
  const groups = new Map<string, UserMovie[]>()
  for (const item of items) {
    const value = status === 'watched' ? item.watched_at : item.added_at
    const date = value ? new Date(value) : null
    const labels =
      groupBy === 'genre'
        ? item.movie.genres.length
          ? item.movie.genres.map((g) => g.name_ru)
          : ['Без жанра']
        : [
            date && !Number.isNaN(date.getTime())
              ? new Intl.DateTimeFormat('ru-RU', {
                  month: 'long',
                  year: 'numeric',
                }).format(date)
              : 'Без даты просмотра',
          ]
    for (const label of labels)
      groups.set(label, [...(groups.get(label) ?? []), item])
  }
  const result = Array.from(groups, ([title, movies]) => ({
    title,
    items: movies,
  }))
  return groupBy === 'genre'
    ? result.sort((a, b) => a.title.localeCompare(b.title, 'ru'))
    : result
}
