import test from 'node:test'
import assert from 'node:assert/strict'
import { api } from '../src/api/client.ts'
import { tagsApi } from '../src/api/tags.ts'
import type { Tag } from '../src/api/types.ts'
import {
  addTagId,
  customEmoji,
  deleteTagQuestion,
  limitTagName,
  pickEmoji,
  selectedTagIds,
  splitTags,
  tagCountLabel,
  tagEmoji,
  tagEmptyState,
  tagErrorText,
  tagNameLength,
  tagSummary,
  toggleTagId,
} from '../src/features/tags/model.ts'

const tag = (id: number, favorite = false, want = 0, watched = 0): Tag => ({
  id,
  name: `Тег ${id}`,
  emoji: '🌙',
  is_favorite: favorite,
  want_to_watch_count: want,
  watched_count: watched,
})

test('tag API methods send the contract URLs, methods and bodies', async (t) => {
  const calls: { url: string; init?: RequestInit }[] = []
  const descriptor = Object.getOwnPropertyDescriptor(globalThis, 'window')
  Object.defineProperty(globalThis, 'window', { configurable: true, value: {} })
  t.mock.method(
    globalThis,
    'fetch',
    async (input: RequestInfo | URL, init?: RequestInit) => {
      calls.push({ url: String(input), init })
      return init?.method === 'DELETE'
        ? new Response(null, { status: 204 })
        : new Response('{}', {
            status: 200,
            headers: { 'Content-Type': 'application/json' },
          })
    },
  )
  const body = (i: number) => JSON.parse(String(calls[i].init?.body))
  try {
    await api.listMovies({ tagIds: [3, 5], status: 'watched' })
    assert.equal(
      new URL(calls[0].url, 'http://localhost').searchParams.get('tag_ids'),
      '3,5',
    )
    await api.listMovies({ tagIds: [] })
    assert.equal(
      new URL(calls[1].url, 'http://localhost').searchParams.has('tag_ids'),
      false,
    )
    await tagsApi.listTags()
    assert.equal(calls[2].url, '/api/v1/tags')
    await tagsApi.createTag({ name: 'На вечер' })
    assert.equal(calls[3].url, '/api/v1/tags')
    assert.equal(calls[3].init?.method, 'POST')
    assert.deepEqual(body(3), { name: 'На вечер' })
    await tagsApi.getTag(4)
    assert.equal(calls[4].url, '/api/v1/tags/4')
    await tagsApi.updateTag(4, { name: 'X', emoji: '', is_favorite: true })
    assert.equal(calls[5].init?.method, 'PATCH')
    assert.equal(calls[5].url, '/api/v1/tags/4')
    assert.deepEqual(body(5), { name: 'X', emoji: '', is_favorite: true })
    assert.equal(await tagsApi.deleteTag(4), undefined)
    assert.equal(calls[6].init?.method, 'DELETE')
    assert.equal(calls[6].url, '/api/v1/tags/4')
    await tagsApi.setMovieTags(9, [1, 2])
    assert.equal(calls[7].url, '/api/v1/movies/9/tags')
    assert.equal(calls[7].init?.method, 'PUT')
    assert.deepEqual(body(7), { tag_ids: [1, 2] })
  } finally {
    if (descriptor) Object.defineProperty(globalThis, 'window', descriptor)
    else Reflect.deleteProperty(globalThis, 'window')
  }
})

test('favourites are split out without reordering the server order', () => {
  const none = [tag(3), tag(1), tag(2)]
  assert.deepEqual(splitTags(none).favorites, [])
  assert.deepEqual(
    splitTags(none).others.map((x) => x.id),
    [3, 1, 2],
  )
  const all = [tag(5, true), tag(4, true)]
  assert.deepEqual(
    splitTags(all).favorites.map((x) => x.id),
    [5, 4],
  )
  assert.deepEqual(splitTags(all).others, [])
  const mixed = [tag(9, true), tag(2), tag(7, true), tag(1)]
  assert.deepEqual(
    splitTags(mixed).favorites.map((x) => x.id),
    [9, 7],
  )
  assert.deepEqual(
    splitTags(mixed).others.map((x) => x.id),
    [2, 1],
  )
})

test('tag counters use Russian plurals', () => {
  assert.deepEqual(
    [
      tag(1, false, 1),
      tag(1, false, 2),
      tag(1, false, 3, 2),
      tag(1, false, 11),
      tag(1, false, 20, 4),
    ].map(tagCountLabel),
    ['1 фильм', '2 фильма', '5 фильмов', '11 фильмов', '24 фильма'],
  )
  assert.equal(
    tagSummary(tag(1, false, 4, 3)),
    '7 фильмов · 4 на потом, 3 просмотрено',
  )
  assert.equal(
    tagSummary(tag(1, false, 1, 0)),
    '1 фильм · 1 на потом, 0 просмотрено',
  )
})

test('tag emoji falls back to the label and the form ignores the fallback', () => {
  assert.equal(tagEmoji({ emoji: '' }), '🏷️')
  assert.equal(tagEmoji({ emoji: '🌙' }), '🌙')
  assert.equal(customEmoji({ emoji: '🏷️' }), '')
  assert.equal(customEmoji({ emoji: '🏷' }), '')
  assert.equal(customEmoji({ emoji: '' }), '')
  assert.equal(customEmoji({ emoji: '🎄' }), '🎄')
})

test('emoji field keeps the last emoji and drops letters, digits and spaces', () => {
  assert.equal(pickEmoji('🌙', ''), '🌙')
  assert.equal(pickEmoji('🌙🎄', '🌙'), '🎄')
  assert.equal(pickEmoji('👨‍👩‍👧', ''), '👨‍👩‍👧')
  assert.equal(pickEmoji('🌙a', '🌙'), '🌙')
  assert.equal(pickEmoji('🌙7', '🌙'), '🌙')
  assert.equal(pickEmoji('🌙 ', '🌙'), '🌙')
  assert.equal(pickEmoji('1️⃣', ''), '')
  assert.equal(pickEmoji('', '🌙'), '')
})

test('tag error codes become readable texts', () => {
  assert.equal(
    tagErrorText('tag_already_exists'),
    'Тег с таким названием уже есть.',
  )
  assert.equal(
    tagErrorText('tag_limit_reached'),
    'Можно создать не больше 100 тегов. Удали ненужный, чтобы добавить новый.',
  )
  assert.equal(tagErrorText('invalid_tag_name'), null)
  assert.equal(tagErrorText(undefined), null)
})

test('delete confirmation names the tag and how many films lose it', () => {
  const named = (want: number, watched = 0) => ({
    ...tag(1, false, want, watched),
    name: 'На вечер',
  })
  assert.equal(
    deleteTagQuestion(named(1)),
    'Удалить тег „На вечер“? Он пропадёт у 1 фильма. Сами фильмы останутся в коллекции.',
  )
  assert.equal(
    deleteTagQuestion(named(1, 1)),
    'Удалить тег „На вечер“? Он пропадёт у 2 фильмов. Сами фильмы останутся в коллекции.',
  )
  assert.equal(
    deleteTagQuestion(named(4, 3)),
    'Удалить тег „На вечер“? Он пропадёт у 7 фильмов. Сами фильмы останутся в коллекции.',
  )
  assert.equal(
    deleteTagQuestion(named(0)),
    'Удалить тег „На вечер“? Сами фильмы останутся в коллекции.',
  )
})

test('empty tag page explains each status', () => {
  assert.deepEqual(tagEmptyState('watched', 'Советовал Саша'), {
    title: 'В «Просмотрено» пока пусто',
    description:
      'Среди просмотренного нет фильмов с тегом «Советовал Саша». Тег ставится в карточке фильма — в блоке «Теги».',
  })
  assert.equal(
    tagEmptyState('want_to_watch', 'X').title,
    'В «На потом» пока пусто',
  )
  assert.deepEqual(tagEmptyState('all', 'X'), {
    title: 'С этим тегом пока нет фильмов',
    description: 'Тег ставится в карточке фильма — в блоке «Теги».',
  })
})

test('tag selection draft toggles, keeps earlier picks and adds a new tag', () => {
  assert.deepEqual(toggleTagId([1, 2], 2), [1])
  assert.deepEqual(toggleTagId([1], 3), [1, 3])
  assert.deepEqual(addTagId([1, 3], 8), [1, 3, 8])
  assert.deepEqual(addTagId([1, 8], 8), [1, 8])
  assert.deepEqual(addTagId(undefined, 8), [8])
  // Удалённые теги выпадают, порядок — как в списке тегов.
  assert.deepEqual(selectedTagIds([tag(5), tag(2), tag(8)], [8, 99, 5]), [5, 8])
})

test('tag name limit counts characters, not UTF-16 units', () => {
  const emoji = '🎄'.repeat(30)
  assert.equal(emoji.length, 60)
  assert.equal(tagNameLength(emoji), 30)
  assert.equal(limitTagName(emoji), emoji)
  assert.equal(limitTagName(`${emoji}🎄`), emoji)
  assert.equal(limitTagName('а'.repeat(31)), 'а'.repeat(30))
  assert.equal(limitTagName('Новогоднее'), 'Новогоднее')
  assert.equal(tagNameLength('Новогоднее 🎄'), 12)
})
