// Личные теги: список, создание, правка, удаление и набор тегов фильма.
import { request } from './client.ts'
import type { Tag, UserMovie } from './types'

export interface NewTag {
  name: string
  // Без поля сервер подставляет 🏷️.
  emoji?: string
  is_favorite?: boolean
}
// Любое непустое подмножество полей; emoji: "" сбрасывает эмодзи на 🏷️.
export type TagPatch = Partial<Pick<Tag, 'name' | 'emoji' | 'is_favorite'>>

export const tagsApi = {
  listTags(signal?: AbortSignal) {
    return request<{ items: Tag[] }>('/tags', { signal, cache: 'no-store' })
  },
  createTag(input: NewTag) {
    return request<Tag>('/tags', {
      method: 'POST',
      body: JSON.stringify(input),
    })
  },
  getTag(id: number, signal?: AbortSignal) {
    return request<Tag>(`/tags/${id}`, { signal, cache: 'no-store' })
  },
  updateTag(id: number, patch: TagPatch) {
    return request<Tag>(`/tags/${id}`, {
      method: 'PATCH',
      body: JSON.stringify(patch),
    })
  },
  deleteTag(id: number) {
    return request<void>(`/tags/${id}`, { method: 'DELETE' })
  },
  // Заменяет весь набор тегов фильма.
  setMovieTags(movieId: number, tagIds: number[]) {
    return request<UserMovie>(`/movies/${movieId}/tags`, {
      method: 'PUT',
      body: JSON.stringify({ tag_ids: tagIds }),
    })
  },
}
