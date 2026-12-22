import { useState } from 'react'
import { Button } from '../../shared/ui/Button'
import { TextArea } from '../../shared/ui/Field'
import { InlineError } from '../../shared/ui/Feedback'
import { haptic } from '../../shared/lib/telegram'
import type { Tag } from '../../api/types'
import { TagAddChip, TagChip } from '../../entities/tag/TagChip'
import { selectedTagIds, toggleTagId } from '../tags/model'
export function RatingForm({
  title,
  initialRating = 0,
  initialReview = '',
  tags,
  initialTagIds = [],
  onNewTag,
  busy,
  error,
  onSave,
}: {
  title: string
  initialRating?: number
  initialReview?: string
  // Теги пользователя: без них блок «Теги» не показывается.
  tags?: Tag[]
  initialTagIds?: number[]
  // Переход к созданию тега: форма отдаёт введённое, чтобы его не потерять.
  onNewTag?: (rating: number, review: string, tagIds: number[]) => void
  busy: boolean
  error: string | null
  onSave: (rating: number, review: string, tagIds: number[]) => void
}) {
  const [rating, setRating] = useState(initialRating)
  const [review, setReview] = useState(initialReview)
  const [chosen, setChosen] = useState(initialTagIds)
  const tagIds = selectedTagIds(tags ?? [], chosen)
  const newTag = () => {
    if (!busy) onNewTag?.(rating, review, tagIds)
  }
  const labels = [
    'Без оценки',
    'Совсем не понравился',
    'Не понравился',
    'Скорее не понравился',
    'Могло быть лучше',
    'На один раз',
    'Неплохо',
    'Понравилось',
    'Очень хороший',
    'Очень понравился',
    'Один из любимых',
  ]
  return (
    <form
      className="stack rating-form"
      onSubmit={(e) => {
        e.preventDefault()
        onSave(rating, review, tagIds)
      }}
    >
      <p className="muted">{title}</p>
      <h2>Твоя оценка</h2>
      <div className="rating-summary">
        <strong>{rating || '—'}</strong>
        <span className="muted">
          / 10
          <br />
          {labels[rating]}
        </span>
      </div>
      <div
        className="rating-scale"
        role="radiogroup"
        aria-label="Оценка от 1 до 10"
        onKeyDown={(e) => {
          if (
            busy ||
            ![
              'ArrowLeft',
              'ArrowRight',
              'ArrowUp',
              'ArrowDown',
              'Home',
              'End',
            ].includes(e.key)
          )
            return
          e.preventDefault()
          const value =
            e.key === 'Home'
              ? 1
              : e.key === 'End'
                ? 10
                : (((rating || 1) -
                    1 +
                    (e.key === 'ArrowLeft' || e.key === 'ArrowUp' ? 9 : 1)) %
                    10) +
                  1
          setRating(value)
          e.currentTarget
            .querySelectorAll<HTMLButtonElement>('button')
            [value - 1]?.focus()
        }}
      >
        {Array.from({ length: 10 }, (_, i) => i + 1).map((value) => (
          <button
            key={value}
            type="button"
            role="radio"
            aria-checked={rating === value}
            tabIndex={rating === value || (!rating && value === 1) ? 0 : -1}
            aria-label={`${value} из 10`}
            className={rating === value ? 'is-active' : ''}
            disabled={busy}
            onClick={() => {
              setRating(value)
              haptic('select')
            }}
          >
            {value}
          </button>
        ))}
      </div>
      <TextArea
        label="Твой отзыв"
        placeholder="Что запомнилось? Какие впечатления остались?"
        rows={5}
        maxLength={5000}
        value={review}
        onChange={(e) => setReview(e.target.value)}
        hint={`${review.length}/5000 · Необязательно`}
        disabled={busy}
      />
      {tags &&
        (tags.length ? (
          <section className="stack stack--tight">
            <h2>Теги</h2>
            <div className="tag-chips">
              {tags.map((tag) => (
                <TagChip
                  key={tag.id}
                  tag={tag}
                  variant="filter"
                  active={tagIds.includes(tag.id)}
                  onClick={() => {
                    if (busy) return
                    haptic('select')
                    setChosen(toggleTagId(tagIds, tag.id))
                  }}
                />
              ))}
              {onNewTag && (
                <TagAddChip ariaLabel="Новый тег" onClick={newTag} />
              )}
            </div>
          </section>
        ) : (
          onNewTag && (
            <section className="movie-tags--empty">
              <h2>Теги</h2>
              <TagAddChip label="Новый тег" onClick={newTag} />
            </section>
          )
        ))}
      <p className="muted small">Оценку, отзыв и теги можно изменить позже.</p>
      <InlineError message={error} />
      <div className="form-actions">
        <Button type="submit" busy={busy}>
          Сохранить просмотр
        </Button>
        <Button
          variant="secondary"
          disabled={busy}
          onClick={() => onSave(0, review, tagIds)}
        >
          Отметить без оценки
        </Button>
      </div>
    </form>
  )
}
