import { DirectorPicker } from '../../features/directors/DirectorPicker'
import { useState } from 'react'
import { api } from '../../api/client'
import { useResource } from '../../shared/hooks/useResource'
import { contentCount } from '../../entities/movie/metadata'
import { MediaTypeFilter } from '../../features/collection/MediaTypeFilter'
import type { Genre } from '../../api/types'
import type { Navigate } from '../../shared/lib/navigation'
import { Shell } from '../../widgets/app-shell/Shell'
import { Button } from '../../shared/ui/Button'
import { Chip } from '../../shared/ui/Chip'
import { tagsApi } from '../../api/tags'
import { TagChip } from '../../entities/tag/TagChip'
import { toggleTagId } from '../../features/tags/model'
import type {
  CollectionFilters,
  CollectionStatus,
  GroupBy,
} from '../../features/collection/model'
export function FiltersPage({
  genres,
  status,
  value,
  defaults,
  onApply,
  navigate,
  back,
  fixedGenre,
  fixedDirectorId,
  fixedTagId,
}: {
  genres: Genre[]
  status: CollectionStatus
  value: CollectionFilters
  // Значения по умолчанию своего раздела: у режиссёра, например, без групп.
  defaults: CollectionFilters
  onApply: (filters: CollectionFilters) => void
  navigate: Navigate
  back: () => void
  fixedGenre?: Genre
  fixedDirectorId?: number
  // Открыто со страницы тега: тег зафиксирован, секции «Теги» нет.
  fixedTagId?: number
}) {
  const [draft, setDraft] = useState(value)
  const tagList = useResource(
    (signal) =>
      fixedTagId ? Promise.resolve({ items: [] }) : tagsApi.listTags(signal),
    fixedTagId ?? 0,
  )
  const tags = tagList.data?.items ?? []
  const count = useResource(
    (signal) =>
      api.listMovies(
        {
          status: status === 'all' ? undefined : status,
          mediaType: draft.mediaType,
          genreIds: fixedGenre ? [fixedGenre.id] : draft.genreIds,
          directorIds: fixedDirectorId
            ? [fixedDirectorId]
            : draft.directors?.map((d) => d.id),
          tagIds: fixedTagId ? [fixedTagId] : draft.tagIds,
          limit: 1,
        },
        signal,
      ),
    JSON.stringify([
      status,
      draft.mediaType,
      fixedGenre?.id,
      draft.genreIds,
      fixedDirectorId,
      draft.directors,
      fixedTagId,
      draft.tagIds,
    ]),
  )
  const options: { value: CollectionFilters['sort']; label: string }[] = [
    {
      value: status === 'watched' ? 'watched_at' : 'added_at',
      label: status === 'watched' ? 'По дате просмотра' : 'По дате добавления',
    },
    { value: 'title', label: 'По названию' },
    { value: 'year', label: 'По году выхода' },
    { value: 'rating', label: 'По рейтингу каталога' },
    ...(status === 'watched'
      ? [{ value: 'user_rating' as const, label: 'По моей оценке' }]
      : []),
  ]
  return (
    <Shell title="Фильтры" navigate={navigate} onBack={back}>
      <form
        className="stack filters-form"
        onSubmit={(e) => {
          e.preventDefault()
          onApply(draft)
        }}
      >
        <MediaTypeFilter
          value={draft.mediaType}
          onChange={(mediaType) => setDraft({ ...draft, mediaType })}
        />
        <fieldset>
          <legend>Жанры</legend>
          {fixedGenre ? (
            <p className="muted">
              Жанр «{fixedGenre.name_ru}» выбран на странице коллекции.
            </p>
          ) : (
            <div className="chips chips--wrap">
              {genres.map((g) => (
                <Chip
                  key={g.id}
                  active={draft.genreIds.includes(g.id)}
                  onClick={() =>
                    setDraft({
                      ...draft,
                      genreIds: draft.genreIds.includes(g.id)
                        ? draft.genreIds.filter((id) => id !== g.id)
                        : [...draft.genreIds, g.id],
                    })
                  }
                >
                  {g.name_ru}
                </Chip>
              ))}
            </div>
          )}
        </fieldset>
        {tags.length > 0 && (
          <fieldset>
            <legend>Теги</legend>
            <div className="tag-chips">
              {tags.map((tag) => (
                <TagChip
                  key={tag.id}
                  tag={tag}
                  variant="filter"
                  active={draft.tagIds.includes(tag.id)}
                  onClick={() =>
                    setDraft({
                      ...draft,
                      tagIds: toggleTagId(draft.tagIds, tag.id),
                    })
                  }
                />
              ))}
            </div>
          </fieldset>
        )}
        {fixedDirectorId ? (
          <fieldset>
            <legend>Режиссёр</legend>
            <p className="muted">
              Выбран на странице работ. При сбросе фильтров режиссёр
              сохраняется.
            </p>
          </fieldset>
        ) : (
          <DirectorPicker
            value={draft.directors}
            onChange={(directors) => setDraft({ ...draft, directors })}
          />
        )}
        <fieldset>
          <legend>Сортировать</legend>
          <div className="stack stack--tight">
            {options.map((option) => (
              <label className="radio-row" key={option.value}>
                <input
                  type="radio"
                  name="sort"
                  checked={draft.sort === option.value}
                  onChange={() => setDraft({ ...draft, sort: option.value })}
                />
                <span>{option.label}</span>
              </label>
            ))}
          </div>
        </fieldset>
        <fieldset>
          <legend>Порядок</legend>
          <div className="chips">
            <Chip
              active={draft.order === 'desc'}
              onClick={() => setDraft({ ...draft, order: 'desc' })}
            >
              По убыванию
            </Chip>
            <Chip
              active={draft.order === 'asc'}
              onClick={() => setDraft({ ...draft, order: 'asc' })}
            >
              По возрастанию
            </Chip>
          </div>
        </fieldset>
        <fieldset>
          <legend>Группировать</legend>
          <div className="chips">
            {(
              [
                ['date', 'По дате'],
                ['genre', 'По жанру'],
                ['none', 'Без групп'],
              ] as [GroupBy, string][]
            ).map(([key, label]) => (
              <Chip
                key={key}
                active={draft.groupBy === key}
                onClick={() => setDraft({ ...draft, groupBy: key })}
              >
                {label}
              </Chip>
            ))}
          </div>
        </fieldset>
        <div className="form-actions">
          <Button type="submit">
            {count.loading || !count.data
              ? 'Применить фильтры'
              : `Показать ${contentCount(count.data.summary.movie_count, draft.mediaType)}`}
          </Button>
          <Button variant="secondary" onClick={() => setDraft(defaults)}>
            Сбросить фильтры
          </Button>
        </div>
      </form>
    </Shell>
  )
}
