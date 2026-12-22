import { DirectorsPage } from '../pages/directors/DirectorsPage'
import type { DirectorPreferences } from '../pages/directors/DirectorsPage'
import { DirectorWorksPage } from '../pages/directors/DirectorWorksPage'
import { useCallback, useEffect, useRef, useState } from 'react'
import { api } from '../api/client'
import type { CollectionStatus } from '../features/collection/model'
import { HomePage } from '../pages/home/HomePage'
import { HomePageV2 } from '../pages/home/HomePageV2'
import { MyPeoplePage, defaultMyPeople } from '../pages/people/MyPeoplePage'
import type { MyPeoplePreferences } from '../pages/people/MyPeoplePage'
import { PersonProfilePage } from '../pages/people/PersonProfilePage'
import { AddPersonPage } from '../pages/people/AddPersonPage'
import { defaultFilmography } from '../features/people/filmography'
import type { FilmographyPreferences } from '../features/people/filmography'
import { peopleSections } from '../features/people/sections'
import { home } from './route'
import {
  parseCatalogRoute,
  parsePeopleRoute,
  parseTagRoute,
} from '../shared/lib/navigation'
import type { PersonKind } from '../shared/lib/navigation'
import { useNavigation } from './navigation'
import { Shell } from '../widgets/app-shell/Shell'
import { useTelegramSetup } from '../shared/lib/telegram'
import { useResource } from '../shared/hooks/useResource'
import { ErrorState, SkeletonList } from '../shared/ui/Feedback'
import { CollectionPage } from '../pages/collection/CollectionPage'
import type { CollectionPreferences } from '../pages/collection/CollectionPage'
import { GenresPage } from '../pages/genres/GenresPage'
import { FiltersPage } from '../pages/filters/FiltersPage'
import { MoviePage } from '../pages/movie/MoviePage'
import { NotePage } from '../pages/movie/NotePage'
import { RatePage, type RateDraft } from '../pages/movie/RatePage'
import { AddMoviePage } from '../pages/add-movie/AddMoviePage'
import { CatalogMoviePage } from '../pages/catalog/CatalogMoviePage'
import { useRecentCandidates } from '../features/add-movie/useRecentCandidates'
import { defaultFilters, directorFilters } from '../features/collection/model'
import { addTagId } from '../features/tags/model'
import { TagsPage } from '../pages/tags/TagsPage'
import { TagFormPage } from '../pages/tags/TagFormPage'
import { TagMoviesPage } from '../pages/tags/TagMoviesPage'
import { MovieTagsPage } from '../pages/movie/MovieTagsPage'
export function App() {
  const { location, navigate, back } = useNavigation()
  const history = useRecentCandidates()
  const [directorPreferences, setDirectorPreferences] =
    useState<DirectorPreferences>({ search: '', sort: 'name' })
  // Настройки списков и фильмографий — отдельно для режиссёров и актёров.
  const [myPeople, setMyPeople] = useState<
    Record<PersonKind, MyPeoplePreferences>
  >({ director: defaultMyPeople, actor: defaultMyPeople })
  const [filmography, setFilmography] = useState<
    Record<string, FilmographyPreferences>
  >({})
  const [revision, setRevision] = useState(0)
  const [toast, setToast] = useState('')
  const timer = useRef<number | undefined>(undefined)
  const [preferences, setPreferences] = useState<
    Record<string, CollectionPreferences>
  >({})
  // Черновики выбора тегов фильма по id фильма: переживают переход
  // к созданию нового тега.
  const [tagDrafts, setTagDrafts] = useState<Record<number, number[]>>({})
  // Оценка и отзыв с экрана оценки — на время создания тега оттуда же.
  const [rateDrafts, setRateDrafts] = useState<Record<number, RateDraft>>({})
  const path = location.split('?')[0]
  const params = new URLSearchParams(location.split('?')[1])
  const goHome = useCallback(() => navigate(home, true), [navigate])
  useTelegramSetup()
  const catalog = useResource((signal) => api.genres(signal), 'genres')
  const changed = useCallback((message: string) => {
    setRevision((value) => value + 1)
    setToast(message)
    window.clearTimeout(timer.current)
    timer.current = window.setTimeout(() => setToast(''), 3000)
  }, [])
  useEffect(() => () => window.clearTimeout(timer.current), [])
  const routeMatch = path.match(/^\/movie\/(\d+)(?:\/(note|rate|tags))?$/)
  const directorMatch = path.match(/^\/directors\/(\d+)$/)
  const genreMatch = path.match(/^\/genres\/(\d+)$/)
  const peopleRoute = parsePeopleRoute(path)
  const catalogRoute = parseCatalogRoute(location)
  const tagRoute = parseTagRoute(path)
  // Удалённый тег пропадает из фильтров всех списков и из черновиков.
  const forgetTag = (id: number) => {
    setPreferences((previous) =>
      Object.fromEntries(
        Object.entries(previous).map(([key, value]) => [
          key,
          {
            ...value,
            filters: {
              ...value.filters,
              tagIds: value.filters.tagIds.filter((x) => x !== id),
            },
          },
        ]),
      ),
    )
    setTagDrafts((previous) =>
      Object.fromEntries(
        Object.entries(previous).map(([key, ids]) => [
          key,
          ids.filter((x) => x !== id),
        ]),
      ),
    )
  }
  const setTagDraft = (movieId: number, ids: number[] | undefined) =>
    setTagDrafts((previous) => {
      const next = { ...previous }
      if (ids) next[movieId] = ids
      else delete next[movieId]
      return next
    })
  let content
  if (path === home)
    content = <HomePage navigate={navigate} revision={revision} />
  else if (path === '/v2')
    content = <HomePageV2 navigate={navigate} revision={revision} />
  else if (peopleRoute) {
    const { kind } = peopleRoute
    const section = peopleSections[kind]
    if (peopleRoute.page === 'list')
      content = (
        <MyPeoplePage
          key={kind}
          section={section}
          value={myPeople[kind]}
          onChange={(value) =>
            setMyPeople((previous) => ({ ...previous, [kind]: value }))
          }
          revision={revision}
          navigate={navigate}
          back={goHome}
        />
      )
    else if (peopleRoute.page === 'add')
      content = (
        <AddPersonPage
          key={kind}
          section={section}
          initialQuery={params.get('q') ?? ''}
          navigate={navigate}
          back={back}
          changed={changed}
        />
      )
    else {
      const key = `${kind}:${peopleRoute.id}`
      content = (
        <PersonProfilePage
          key={key}
          section={section}
          id={peopleRoute.id}
          preferences={filmography[key] ?? defaultFilmography}
          onPreferences={(value) =>
            setFilmography((previous) => ({ ...previous, [key]: value }))
          }
          navigate={navigate}
          back={back}
          changed={changed}
        />
      )
    }
  } else if (catalogRoute)
    content = (
      <CatalogMoviePage
        key={location}
        route={catalogRoute}
        navigate={navigate}
        back={back}
        changed={changed}
      />
    )
  else if (routeMatch && Number(routeMatch[1]) > 0) {
    const props = { id: Number(routeMatch[1]), navigate, back, changed }
    content =
      routeMatch[2] === 'tags' ? (
        <MovieTagsPage
          {...props}
          draft={tagDrafts[props.id]}
          onDraft={(ids) => setTagDraft(props.id, ids)}
        />
      ) : routeMatch[2] === 'note' ? (
        <NotePage {...props} />
      ) : routeMatch[2] === 'rate' ? (
        <RatePage
          {...props}
          draft={rateDrafts[props.id]}
          tagDraft={tagDrafts[props.id]}
          onDraft={(draft) =>
            setRateDrafts((previous) => {
              const next = { ...previous }
              if (draft) next[props.id] = draft
              else delete next[props.id]
              return next
            })
          }
          onTagDraft={(ids) => setTagDraft(props.id, ids)}
        />
      ) : (
        <MoviePage {...props} revision={revision} />
      )
  } else if (tagRoute?.page === 'list')
    content = <TagsPage revision={revision} navigate={navigate} back={goHome} />
  else if (tagRoute?.page === 'new' || tagRoute?.page === 'edit') {
    // ?movie= — тег создают с экрана выбора тегов фильма: новый тег
    // сразу добавляется к черновику этого фильма.
    const movieId = Number(params.get('movie'))
    content = (
      <TagFormPage
        key={location}
        id={tagRoute.page === 'edit' ? tagRoute.id : undefined}
        navigate={navigate}
        back={back}
        changed={changed}
        onCreated={(tag) => {
          if (Number.isInteger(movieId) && movieId > 0)
            setTagDrafts((previous) => ({
              ...previous,
              [movieId]: addTagId(previous[movieId], tag.id),
            }))
        }}
        onDeleted={forgetTag}
      />
    )
  } else if (tagRoute?.page === 'movies') {
    const status: CollectionStatus =
      params.get('status') === 'watched'
        ? 'watched'
        : params.get('status') === 'all'
          ? 'all'
          : 'want_to_watch'
    const key = `/tags/${tagRoute.id}?status=${status}`
    content = (
      <TagMoviesPage
        key={key}
        id={tagRoute.id}
        status={status}
        genres={catalog.data?.items ?? []}
        preferences={
          preferences[key] ?? { filters: defaultFilters(status), search: '' }
        }
        onPreferences={(value) =>
          setPreferences((previous) => ({ ...previous, [key]: value }))
        }
        revision={revision}
        navigate={navigate}
        back={back}
      />
    )
  } else if (path === '/add')
    content = (
      <AddMoviePage
        navigate={navigate}
        back={back}
        changed={changed}
        recent={history.recent}
        remember={history.remember}
      />
    )
  else if (path === '/genres')
    content = (
      <GenresPage navigate={navigate} revision={revision} back={goHome} />
    )
  else if (path === '/directors')
    content = (
      <DirectorsPage
        value={directorPreferences}
        onChange={setDirectorPreferences}
        revision={revision}
        navigate={navigate}
        back={goHome}
      />
    )
  else if (directorMatch && Number(directorMatch[1]) > 0) {
    const status: CollectionStatus =
      params.get('status') === 'watched'
        ? 'watched'
        : params.get('status') === 'want_to_watch'
          ? 'want_to_watch'
          : 'all'
    const key = `/directors/${directorMatch[1]}?status=${status}`
    content = (
      <DirectorWorksPage
        key={key}
        id={Number(directorMatch[1])}
        status={status}
        genres={catalog.data?.items ?? []}
        preferences={
          preferences[key] ?? {
            filters: directorFilters(status),
            search: '',
          }
        }
        onPreferences={(value) =>
          setPreferences((previous) => ({ ...previous, [key]: value }))
        }
        revision={revision}
        navigate={navigate}
        back={back}
      />
    )
  } else if (path === '/filters') {
    const returnTo = params.get('return') || '/collection/want_to_watch'
    const returnPath = returnTo.split('?')[0]
    const returnParams = new URLSearchParams(returnTo.split('?')[1])
    const status: CollectionStatus =
      returnPath.endsWith('/watched') ||
      returnParams.get('status') === 'watched'
        ? 'watched'
        : returnParams.get('status') === 'all'
          ? 'all'
          : 'want_to_watch'
    const defaults = returnPath.startsWith('/directors/')
      ? directorFilters(status)
      : defaultFilters(status)
    const current = preferences[returnTo] ?? { filters: defaults, search: '' }
    const returnTag = parseTagRoute(returnPath)
    const fixedGenre = catalog.data?.items.find(
      (g) => returnPath === `/genres/${g.id}`,
    )
    content = catalog.loading ? (
      <Shell title="Фильтры" navigate={navigate} onBack={back}>
        <SkeletonList />
      </Shell>
    ) : catalog.error ? (
      <Shell title="Фильтры" navigate={navigate} onBack={back}>
        <ErrorState message={catalog.error} onRetry={catalog.retry} />
      </Shell>
    ) : (
      <FiltersPage
        key={returnTo}
        genres={catalog.data?.items ?? []}
        value={current.filters}
        defaults={defaults}
        status={status}
        fixedGenre={fixedGenre}
        fixedDirectorId={
          returnPath.match(/^\/directors\/(\d+)$/)
            ? Number(returnPath.split('/')[2])
            : undefined
        }
        fixedTagId={returnTag?.page === 'movies' ? returnTag.id : undefined}
        navigate={navigate}
        back={back}
        onApply={(filters) => {
          setPreferences((previous) => ({
            ...previous,
            [returnTo]: { ...current, filters },
          }))
          back()
        }}
      />
    )
  } else if (path.startsWith('/collection/') || genreMatch) {
    const status: CollectionStatus =
      path === '/collection/watched' || params.get('status') === 'watched'
        ? 'watched'
        : params.get('status') === 'all' && genreMatch
          ? 'all'
          : 'want_to_watch'
    const genre = catalog.data?.items.find(
      (g) => g.id === Number(genreMatch?.[1]),
    )
    const key = genre
      ? `/genres/${genre.id}?status=${status}`
      : `/collection/${status}`
    if (genreMatch && !genre)
      content = (
        <Shell title="Жанр" navigate={navigate} onBack={back}>
          {catalog.loading ? (
            <SkeletonList />
          ) : (
            <ErrorState
              message={catalog.error || 'Такой жанр не найден'}
              onRetry={catalog.error ? catalog.retry : back}
            />
          )}
        </Shell>
      )
    else
      content = (
        <CollectionPage
          key={key}
          status={status}
          genre={genre}
          genres={catalog.data?.items ?? []}
          preferences={
            preferences[key] ?? { filters: defaultFilters(status), search: '' }
          }
          onPreferences={(value) =>
            setPreferences((previous) => ({ ...previous, [key]: value }))
          }
          revision={revision}
          navigate={navigate}
          back={genre ? back : goHome}
        />
      )
  } else
    content = (
      <Shell title="Страница не найдена" navigate={navigate} onBack={back}>
        <ErrorState message="Вернись к своей коллекции." onRetry={goHome} />
      </Shell>
    )
  return (
    <>
      {content}
      {toast && (
        <div role="status" className="toast" key={toast}>
          {toast}
        </div>
      )}
    </>
  )
}
