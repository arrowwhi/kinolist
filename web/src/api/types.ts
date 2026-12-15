export type MediaType = 'movie' | 'tv'
export type Status = 'want_to_watch' | 'watched'

export interface Genre {
  id: number
  name_ru: string
  name_en: string
}

export interface Director {
  id?: number
  tmdb_id?: number
  kinopoisk_id?: number
  name: string
  original_name: string
}
export interface DirectorStats extends Director {
  id: number
  total_count: number
  want_to_watch_count: number
  watched_count: number
  rated_count: number
  average_user_rating: number | null
}
export interface DirectorList {
  items: DirectorStats[]
  total: number
  limit: number
  offset: number
}
// Участник блока «В ролях» карточки. В предпросмотре и карточке каталога
// внутреннего id может не быть — тогда профиль открывается через import.
export interface CastMember {
  id?: number
  tmdb_id?: number
  kinopoisk_id?: number
  name: string
  original_name: string
  // Пустая строка, если персонаж неизвестен.
  character: string
  photo_url?: string
}
export type DirectorSelection = Pick<DirectorStats, 'id' | 'name'>

export interface Movie {
  directors?: Director[]
  // Первые 10 актёров в порядке титров; в старых ответах поля нет.
  cast?: CastMember[]
  media_type?: MediaType
  season_count?: number | null
  id: number
  tmdb_id?: number
  kinopoisk_id?: number
  title: string
  original_title?: string
  year?: number
  overview: string
  poster_url?: string
  runtime_min?: number
  rating_provider?: 'tmdb' | 'kinopoisk'
  rating_vote_count: number | null
  rating?: number
  genres: Genre[]
}

// Карточка тайтла из каталога (GET /catalog/{provider}/{media_type}/{id}).
// user_movie_id, status и user_rating есть, только если тайтл уже в коллекции.
export interface CatalogMovie extends Movie {
  release_date?: string
  upcoming: boolean
  user_movie_id?: number
  status?: Status
  user_rating?: number
}

export interface UserMovie {
  id: number
  movie: Movie
  status: Status
  user_rating?: number
  review: string
  note?: string
  source: string
  source_url?: string
  added_at: string
  watched_at?: string
  // Личные теги фильма в порядке сервера; без тегов — пустой массив.
  tags: MovieTag[]
}

// Личный тег пользователя. Сервер отдаёт теги уже отсортированными:
// избранные, затем по числу фильмов, затем по названию.
export interface Tag {
  id: number
  name: string
  // Без своего эмодзи сервер подставляет 🏷️.
  emoji: string
  is_favorite: boolean
  want_to_watch_count: number
  watched_count: number
}
export type MovieTag = Pick<Tag, 'id' | 'name' | 'emoji' | 'is_favorite'>

export interface MovieList {
  items: UserMovie[]
  total: number
  limit: number
  offset: number
  summary: {
    movie_count: number
    rated_count: number
    average_user_rating: number | null
  }
}

export interface Candidate {
  directors?: Director[]
  cast?: CastMember[]
  media_type?: MediaType
  season_count?: number | null
  original_title?: string
  runtime_min?: number
  genres: Genre[]
  provider: string
  external_id: number
  title: string
  year?: number
  overview: string
  poster_url?: string
  rating_provider?: 'tmdb' | 'kinopoisk'
  rating_vote_count: number | null
  rating?: number
}

export type JobStatus =
  'pending' | 'processing' | 'confirming' | 'done' | 'failed' | 'cancelled'

export interface Job {
  id: number
  kind: 'reel' | 'title'
  status: JobStatus
  query_title?: string
  query_year?: number
  source_url?: string
  candidates: Candidate[]
  error?: string
  /** Причина неудачи при status=failed: title_not_recognized, no_candidates, reel_unavailable… */
  error_code?: string
}

export interface GenreStats extends Genre {
  want_to_watch_count: number
  watched_count: number
}
export interface ConfirmOptions {
  media_type?: MediaType
  status?: Status
  user_rating?: number
  note?: string
  review?: string
}

export interface Me {
  id: number
  username?: string
  first_name?: string
}
export interface Statistics {
  total_count: number
  want_to_watch_count: number
  watched_count: number
  tag_count: number
}
