// Теги только что добавленного фильма. Фильм уже в коллекции, поэтому сбой
// не отменяет добавление: возвращает false, и теги ставятся из карточки.
import { tagsApi } from '../../api/tags.ts'

export async function attachTags(movieId: number, tagIds: number[]) {
  if (!tagIds.length) return true
  try {
    await tagsApi.setMovieTags(movieId, tagIds)
    return true
  } catch {
    return false
  }
}

export const tagsNotSaved = 'Просмотр сохранён, но теги не сохранились'
