import { useEffect, useId, useRef, useState } from 'react'
import type { KeyboardEvent } from 'react'
import { haptic } from '../../shared/lib/telegram'
import { themePrefs, type ThemePref } from '../../shared/lib/theme'
import { setThemePref, useThemePref } from '../../shared/lib/themeController'

// label — имя для скринридера, caption — подпись под значками (как в макете).
const options: Record<ThemePref, { label: string; caption: string }> = {
  system: { label: 'Как в Telegram', caption: 'Как в Telegram' },
  light: { label: 'Светлая тема', caption: 'Светлая' },
  dark: { label: 'Тёмная тема', caption: 'Тёмная' },
}

// Сколько раскрытая карточка остаётся на экране после выбора.
const collapseMs = 1600

// Figma, «Иконки темы · 18, линия 1,6».
function ThemeIcon({ pref }: { pref: ThemePref }) {
  return (
    <svg viewBox="0 0 18 18" width="18" height="18" aria-hidden="true">
      <g
        fill="none"
        stroke="currentColor"
        strokeWidth="1.6"
        strokeLinecap="round"
        strokeLinejoin="round"
      >
        {pref === 'system' && (
          <>
            <circle cx="9" cy="9" r="6.6" />
            <path
              d="M9 2.4a6.6 6.6 0 0 1 0 13.2Z"
              fill="currentColor"
              stroke="none"
            />
          </>
        )}
        {pref === 'light' && (
          <>
            <circle cx="9" cy="9" r="3.4" />
            <path d="M9 1.5v1.6M9 14.9v1.6M1.5 9h1.6M14.9 9h1.6M3.7 3.7l1.1 1.1M13.2 13.2l1.1 1.1M3.7 14.3l1.1-1.1M13.2 4.8l1.1-1.1" />
          </>
        )}
        {pref === 'dark' && (
          <path d="M15.2 10.9A6.6 6.6 0 0 1 7.1 2.8a6.6 6.6 0 1 0 8.1 8.1Z" />
        )}
      </g>
    </svg>
  )
}

// Figma, «Button / Theme toggle». В покое — круглая кнопка со значком
// текущего режима; по нажатию поверх неё раскрывается карточка с тремя
// значками и подписью выбранного. Карточка сворачивается сама после
// выбора, по повторному нажатию на выбранный значок, касанию мимо и Escape.
export function ThemeToggle() {
  const pref = useThemePref()
  const [open, setOpen] = useState(false)
  const cardId = useId()
  const root = useRef<HTMLDivElement>(null)
  const trigger = useRef<HTMLButtonElement>(null)
  const card = useRef<HTMLDivElement>(null)
  const timer = useRef<number | undefined>(undefined)
  // Вернуть фокус на свёрнутую кнопку, когда карточка исчезнет.
  const restoreFocus = useRef(false)

  const close = (restore: boolean) => {
    window.clearTimeout(timer.current)
    restoreFocus.current =
      restore && Boolean(card.current?.contains(document.activeElement))
    setOpen(false)
  }

  useEffect(() => {
    if (!open) {
      if (restoreFocus.current) trigger.current?.focus()
      restoreFocus.current = false
      return
    }
    // Свёрнутая кнопка скрыта под карточкой — фокус переходит на выбранный
    // значок, иначе клавиатура осталась бы на невидимом элементе.
    card.current
      ?.querySelector<HTMLButtonElement>('[aria-checked="true"]')
      ?.focus()
    const outside = (event: PointerEvent) => {
      if (!root.current?.contains(event.target as Node)) close(false)
    }
    const escape = (event: globalThis.KeyboardEvent) => {
      if (event.key === 'Escape') close(true)
    }
    document.addEventListener('pointerdown', outside)
    document.addEventListener('keydown', escape)
    return () => {
      document.removeEventListener('pointerdown', outside)
      document.removeEventListener('keydown', escape)
    }
  }, [open])
  useEffect(() => () => window.clearTimeout(timer.current), [])

  const choose = (value: ThemePref) => {
    window.clearTimeout(timer.current)
    haptic('select')
    setThemePref(value)
    timer.current = window.setTimeout(() => close(true), collapseMs)
  }

  // Стрелки в группе переключателей двигают и фокус, и выбор.
  const onKeyDown = (event: KeyboardEvent<HTMLDivElement>) => {
    const index = themePrefs.indexOf(pref)
    let next: number
    if (event.key === 'ArrowRight' || event.key === 'ArrowDown')
      next = (index + 1) % themePrefs.length
    else if (event.key === 'ArrowLeft' || event.key === 'ArrowUp')
      next = (index + themePrefs.length - 1) % themePrefs.length
    else if (event.key === 'Home') next = 0
    else if (event.key === 'End') next = themePrefs.length - 1
    else return
    event.preventDefault()
    choose(themePrefs[next])
    event.currentTarget
      .querySelectorAll<HTMLButtonElement>('[role="radio"]')
      [next]?.focus()
  }

  return (
    <div ref={root} className="theme-toggle" data-open={open || undefined}>
      <button
        ref={trigger}
        type="button"
        className="theme-toggle__button"
        aria-label={`Тема оформления: ${options[pref].label}`}
        title="Тема оформления"
        aria-expanded={open}
        aria-controls={cardId}
        onClick={() => {
          haptic('light')
          setOpen(true)
        }}
      >
        <ThemeIcon pref={pref} />
      </button>
      {open && (
        <div
          ref={card}
          id={cardId}
          className="theme-toggle__card"
          onBlur={(event) => {
            // Фокус ушёл с карточки клавишей Tab — она больше не нужна.
            const to = event.relatedTarget
            if (to instanceof Node && !event.currentTarget.contains(to))
              close(false)
          }}
        >
          <div
            className="theme-toggle__modes"
            role="radiogroup"
            aria-label="Тема оформления"
            onKeyDown={onKeyDown}
          >
            {themePrefs.map((value) => (
              <button
                key={value}
                type="button"
                role="radio"
                aria-checked={value === pref}
                aria-label={options[value].label}
                title={options[value].label}
                tabIndex={value === pref ? 0 : -1}
                onClick={() => {
                  if (value === pref) close(true)
                  else choose(value)
                }}
              >
                <ThemeIcon pref={value} />
              </button>
            ))}
          </div>
          {/* Имя выбранного режима уже есть у значка — подпись для глаз. */}
          <span className="theme-toggle__caption" aria-hidden="true">
            {options[pref].caption}
          </span>
        </div>
      )}
    </div>
  )
}
