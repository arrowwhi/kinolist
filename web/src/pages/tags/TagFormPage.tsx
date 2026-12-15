import { useState } from 'react'
import { tagsApi } from '../../api/tags'
import type { Tag } from '../../api/types'
import { withTagErrors, withTagNotFound } from '../../features/tags/errors'
import {
  customEmoji,
  defaultTagEmoji,
  deleteTagQuestion,
  limitTagName,
  pickEmoji,
  quickEmojis,
  tagNameLength,
  tagNameLimit,
} from '../../features/tags/model'
import { useMutation } from '../../shared/hooks/useMutation'
import { useResource } from '../../shared/hooks/useResource'
import type { Navigate } from '../../shared/lib/navigation'
import { confirmAction, haptic } from '../../shared/lib/telegram'
import { Button } from '../../shared/ui/Button'
import { ErrorState, InlineError, SkeletonList } from '../../shared/ui/Feedback'
import { Shell } from '../../widgets/app-shell/Shell'

interface FormProps {
  navigate: Navigate
  back: () => void
  changed: (message: string) => void
}

function TagForm({
  tag,
  onCreated,
  onDeleted,
  navigate,
  back,
  changed,
}: FormProps & {
  // Без тега — создание нового.
  tag?: Tag
  onCreated?: (tag: Tag) => void
  onDeleted?: (id: number) => void
}) {
  const [emoji, setEmoji] = useState(tag ? customEmoji(tag) : '')
  const [name, setName] = useState(tag?.name ?? '')
  const [favorite, setFavorite] = useState(tag?.is_favorite ?? false)
  const [focused, setFocused] = useState(false)
  const mutation = useMutation()
  const trimmed = name.trim()
  const submit = () => {
    if (!trimmed) return
    if (tag)
      void mutation.execute(
        // Все поля сразу: PATCH без полей сервер отклоняет, а пустой
        // emoji сбрасывает эмодзи на 🏷️.
        () =>
          withTagErrors(
            tagsApi.updateTag(tag.id, {
              name: trimmed,
              emoji,
              is_favorite: favorite,
            }),
          ),
        () => {
          changed('Тег сохранён')
          back()
        },
      )
    else
      void mutation.execute(
        () =>
          withTagErrors(
            tagsApi.createTag({
              name: trimmed,
              ...(emoji ? { emoji } : {}),
              is_favorite: favorite,
            }),
          ),
        (created) => {
          changed('Тег создан')
          onCreated?.(created)
          back()
        },
      )
  }
  const remove = async () => {
    if (!tag || mutation.busy) return
    if (!(await confirmAction(deleteTagQuestion(tag)))) return
    void mutation.execute(
      () => tagsApi.deleteTag(tag.id),
      () => {
        changed('Тег удалён')
        onDeleted?.(tag.id)
        navigate('/tags', true)
      },
    )
  }
  return (
    <form
      className="stack tag-form"
      onSubmit={(e) => {
        e.preventDefault()
        submit()
      }}
    >
      <div className="tag-form__fields">
        <input
          className="tag-emoji-field"
          aria-label="Эмодзи тега"
          placeholder={defaultTagEmoji}
          value={emoji}
          disabled={mutation.busy}
          autoComplete="off"
          onChange={(e) => setEmoji(pickEmoji(e.target.value, emoji))}
        />
        <div
          className="tag-name"
          onFocus={() => setFocused(true)}
          onBlur={() => setFocused(false)}
        >
          <input
            className="field"
            aria-label="Название тега"
            placeholder="Название тега"
            value={name}
            disabled={mutation.busy}
            autoComplete="off"
            onChange={(e) => setName(limitTagName(e.target.value))}
          />
          {focused && name && (
            <button
              type="button"
              className="tag-name__clear"
              aria-label="Очистить название"
              // Фокус остаётся в поле — можно сразу набирать заново.
              onMouseDown={(e) => e.preventDefault()}
              onClick={() => setName('')}
            >
              ×
            </button>
          )}
        </div>
      </div>
      <div className="tag-form__hint muted">
        <span>Эмодзи необязателен — без него будет {defaultTagEmoji}</span>
        <span aria-live="polite">
          {tagNameLength(name)} / {tagNameLimit}
        </span>
      </div>
      <section className="stack stack--tight" aria-label="Быстрые эмодзи">
        <h2 className="section-label">Быстрые эмодзи</h2>
        <div className="tag-quick">
          {quickEmojis.map((value) => (
            <button
              key={value}
              type="button"
              className={`tag-quick__item ${emoji === value ? 'tag-quick__item--selected' : ''}`}
              aria-pressed={emoji === value}
              disabled={mutation.busy}
              onClick={() => {
                haptic('select')
                setEmoji(value)
              }}
            >
              {value}
            </button>
          ))}
        </div>
      </section>
      <button
        type="button"
        className="tag-favorite"
        role="switch"
        aria-checked={favorite}
        disabled={mutation.busy}
        onClick={() => {
          haptic('select')
          setFavorite(!favorite)
        }}
      >
        <span className="tag-favorite__copy">
          <span>В избранном</span>
          <small className="muted">Избранные теги показываются сверху</small>
        </span>
        <span
          className={`tag-switch ${favorite ? 'tag-switch--on' : ''}`}
          aria-hidden="true"
        >
          <span />
        </span>
      </button>
      <InlineError message={mutation.error} />
      <div className="form-actions tag-form__actions">
        <Button type="submit" busy={mutation.busy} disabled={!trimmed}>
          {tag ? 'Сохранить' : 'Создать тег'}
        </Button>
        <Button variant="secondary" disabled={mutation.busy} onClick={back}>
          Отмена
        </Button>
      </div>
      {tag && (
        <div className="tag-form__delete">
          <Button
            variant="quiet"
            disabled={mutation.busy}
            onClick={() => void remove()}
          >
            Удалить тег
          </Button>
          <p className="muted">Фильмы останутся в коллекции</p>
        </div>
      )}
    </form>
  )
}

// «Новый тег» (Т03) и «Изменить тег» (Т04).
export function TagFormPage({
  id,
  onCreated,
  onDeleted,
  ...props
}: FormProps & {
  // Редактирование существующего тега; без id — создание.
  id?: number
  onCreated?: (tag: Tag) => void
  onDeleted?: (id: number) => void
}) {
  if (!id)
    return (
      <Shell title="Новый тег" navigate={props.navigate} onBack={props.back}>
        <TagForm {...props} onCreated={onCreated} />
      </Shell>
    )
  return <EditTag id={id} onDeleted={onDeleted} {...props} />
}

function EditTag({
  id,
  onDeleted,
  ...props
}: FormProps & { id: number; onDeleted?: (id: number) => void }) {
  const resource = useResource(
    (signal) => withTagNotFound(tagsApi.getTag(id, signal)),
    id,
  )
  return (
    <Shell title="Изменить тег" navigate={props.navigate} onBack={props.back}>
      {resource.loading ? (
        <SkeletonList />
      ) : resource.error || !resource.data ? (
        <ErrorState
          message={resource.error || 'Такой тег не найден'}
          onRetry={resource.retry}
        />
      ) : (
        <TagForm {...props} tag={resource.data} onDeleted={onDeleted} />
      )}
    </Shell>
  )
}
