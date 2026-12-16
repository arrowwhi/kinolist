import { useState } from 'react'
import { api } from '../../api/client'
import type { MovieList } from '../../api/types'
import { usePaginated } from '../../shared/hooks/usePaginated'
import { collectionParams } from './model'
import type {
  CollectionFilters,
  CollectionStatus,
  CollectionScope,
} from './model'
export function useCollection(
  status: CollectionStatus,
  filters: CollectionFilters,
  query: string,
  revision: number,
  scope: CollectionScope = {},
) {
  const summaryKey = JSON.stringify([
    status,
    filters.genreIds,
    filters.mediaType,
    revision,
    scope.genreId,
    scope.directorId,
    scope.tagId,
    filters.directors,
    filters.tagIds,
  ])
  const [summaryState, setSummaryState] = useState<{
    key: string
    value: MovieList['summary']
  } | null>(null)
  const summary = summaryState?.key === summaryKey ? summaryState.value : null
  const key = JSON.stringify([
    status,
    filters.genreIds,
    filters.mediaType,
    filters.sort,
    filters.order,
    query,
    revision,
    scope.genreId,
    scope.directorId,
    scope.tagId,
    filters.directors,
    filters.tagIds,
  ])
  const params = collectionParams(status, filters, query, scope)
  const list = usePaginated(
    (offset, signal) => api.listMovies({ ...params, offset }, signal),
    key,
    (data) => setSummaryState({ key: summaryKey, value: data.summary }),
  )
  return { ...list, summary }
}
