import { RequestError } from '../../api/client'
import { tagErrorText } from './model'

// Ошибки тегов с понятным текстом вместо серверного: дубль названия и лимит.
// Остальные пробрасываются как есть — их покажет общий errorMessage.
export async function withTagErrors<T>(task: Promise<T>): Promise<T> {
  try {
    return await task
  } catch (error) {
    const text = error instanceof RequestError ? tagErrorText(error.code) : null
    if (error instanceof RequestError && text)
      throw new RequestError(error.code, text, undefined, error.status)
    throw error
  }
}

// Тег не найден (удалён или чужой) — понятный текст вместо серверного.
export async function withTagNotFound<T>(task: Promise<T>): Promise<T> {
  try {
    return await task
  } catch (error) {
    if (error instanceof RequestError && error.status === 404)
      throw new RequestError(error.code, 'Такой тег не найден', undefined, 404)
    throw error
  }
}
