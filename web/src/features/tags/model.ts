// Правила раздела тегов без React: тексты, разбиение на разделы, черновик
// выбора. Порядок тегов задаёт сервер — здесь он нигде не меняется.
import type { MovieTag, Tag } from '../../api/types'
import type { CollectionStatus } from '../collection/model'
import { plural } from '../../shared/lib/format.ts'

export const defaultTagEmoji = '🏷️'
export const tagNameLimit = 30
export const quickEmojis = [
  '🍿',
  '🌙',
  '🎄',
  '💛',
  '😂',
  '😱',
  '🤯',
  '😭',
  '🔁',
  '🧸',
  '🚀',
  '🔍',
  '👻',
  '☕',
] as const

// Длина названия в символах (code points), как её считает сервер.
export function tagNameLength(name: string) {
  return Array.from(name).length
}

// Ввод названия обрезается до лимита по символам: maxLength у input считает
// UTF-16, и эмодзи в названии съели бы лимит вдвое быстрее.
export function limitTagName(value: string) {
  return tagNameLength(value) > tagNameLimit
    ? Array.from(value).slice(0, tagNameLimit).join('')
    : value
}

export function tagEmoji(tag: Pick<MovieTag, 'emoji'>) {
  return tag.emoji || defaultTagEmoji
}

// Свой эмодзи тега для поля формы: запасной 🏷️ полем не считается.
export function customEmoji(tag: Pick<MovieTag, 'emoji'>) {
  const plain = (value: string) => value.replace(/\uFE0F/g, '')
  return tag.emoji && plain(tag.emoji) !== plain(defaultTagEmoji)
    ? tag.emoji
    : ''
}

export function tagMovieCount(tag: Tag) {
  return tag.want_to_watch_count + tag.watched_count
}

const movieForms = ['фильм', 'фильма', 'фильмов'] as const

// «24 фильма» — счётчик на плитке.
export function tagCountLabel(tag: Tag) {
  const count = tagMovieCount(tag)
  return `${count} ${plural(count, movieForms)}`
}

// «7 фильмов · 4 на потом, 3 просмотрено» — подзаголовок страницы тега.
export function tagSummary(tag: Tag) {
  return `${tagCountLabel(tag)} · ${tag.want_to_watch_count} на потом, ${tag.watched_count} просмотрено`
}

// Избранные и остальные — каждый раздел в порядке сервера.
export function splitTags<T extends Pick<Tag, 'is_favorite'>>(tags: T[]) {
  return {
    favorites: tags.filter((tag) => tag.is_favorite),
    others: tags.filter((tag) => !tag.is_favorite),
  }
}

// Понятные тексты для кодов ошибок тегов; остальное — текст сервера.
export function tagErrorText(code: string | undefined): string | null {
  if (code === 'tag_already_exists') return 'Тег с таким названием уже есть.'
  if (code === 'tag_limit_reached')
    return 'Можно создать не больше 100 тегов. Удали ненужный, чтобы добавить новый.'
  return null
}

export function deleteTagQuestion(tag: Tag) {
  const count = tagMovieCount(tag)
  const affected = count
    ? ` Он пропадёт у ${count} ${plural(count, ['фильма', 'фильмов', 'фильмов'])}.`
    : ''
  return `Удалить тег „${tag.name}“?${affected} Сами фильмы останутся в коллекции.`
}

// Пустая страница тега без поиска и фильтров — свой текст для статуса.
export function tagEmptyState(status: CollectionStatus, name: string) {
  const hint = 'Тег ставится в карточке фильма — в блоке «Теги».'
  if (status === 'watched')
    return {
      title: 'В «Просмотрено» пока пусто',
      description: `Среди просмотренного нет фильмов с тегом «${name}». ${hint}`,
    }
  if (status === 'want_to_watch')
    return {
      title: 'В «На потом» пока пусто',
      description: `Среди отложенного нет фильмов с тегом «${name}». ${hint}`,
    }
  return { title: 'С этим тегом пока нет фильмов', description: hint }
}

// Черновик выбора тегов фильма: переключить тег и добавить только что
// созданный, не теряя отмеченного раньше.
export function toggleTagId(ids: readonly number[], id: number) {
  return ids.includes(id) ? ids.filter((x) => x !== id) : [...ids, id]
}

export function addTagId(ids: readonly number[] | undefined, id: number) {
  const current = ids ?? []
  return current.includes(id) ? [...current] : [...current, id]
}

// Отмеченные теги, которые ещё существуют, в порядке списка тегов.
export function selectedTagIds(
  tags: Pick<Tag, 'id'>[],
  ids: readonly number[],
) {
  return tags.filter((tag) => ids.includes(tag.id)).map((tag) => tag.id)
}

function graphemes(value: string) {
  if (typeof Intl !== 'undefined' && 'Segmenter' in Intl)
    return Array.from(
      new Intl.Segmenter(undefined, { granularity: 'grapheme' }).segment(value),
      (part) => part.segment,
    )
  return Array.from(value)
}

// Сервер принимает эмодзи без букв, цифр и пробелов и не длиннее 16 символов.
export function isTagEmoji(value: string) {
  return (
    Array.from(value).length <= 16 &&
    !/[\p{L}\p{N}\s]/u.test(value) &&
    /\p{Extended_Pictographic}|\p{Regional_Indicator}/u.test(value)
  )
}

// Значение поля-эмодзи после ввода: последний введённый графем. Буквы,
// цифры и пробелы отбрасываются — остаётся прежний эмодзи.
export function pickEmoji(input: string, previous: string) {
  if (!input) return ''
  const last = graphemes(input).at(-1) ?? ''
  return isTagEmoji(last) ? last : previous
}
