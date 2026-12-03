import { useSyncExternalStore } from 'react'
import { insideTelegram, paintTelegram, webApp } from './telegram'
import {
  parseThemePref,
  resolveTheme,
  systemTheme,
  themeStorageKey,
  type Theme,
  type ThemePref,
} from './theme'

// В приватном режиме и при запрете хранилища доступ бросает исключение —
// тогда выбор просто не запоминается.
function readStoredPref(): ThemePref {
  try {
    return parseThemePref(window.localStorage.getItem(themeStorageKey))
  } catch {
    return 'system'
  }
}

function storePref(pref: ThemePref) {
  try {
    window.localStorage.setItem(themeStorageKey, pref)
  } catch {
    // Не запомнили — тема всё равно применится до перезапуска.
  }
}

function prefersScheme(): Theme | null {
  try {
    if (window.matchMedia('(prefers-color-scheme: dark)').matches) return 'dark'
    if (window.matchMedia('(prefers-color-scheme: light)').matches)
      return 'light'
  } catch {
    // Нет matchMedia — о системной теме ничего не известно.
  }
  return null
}

// Тема окружения: в Telegram — тема клиента, вне его — системная.
function currentSystemTheme(): Theme | null {
  return insideTelegram()
    ? systemTheme({ telegram: webApp()?.colorScheme })
    : systemTheme({ prefers: prefersScheme() })
}

let pref: ThemePref = 'system'
const listeners = new Set<() => void>()

function apply() {
  const theme = resolveTheme(pref, currentSystemTheme())
  document.documentElement.dataset.theme = theme
  paintTelegram(theme)
}

// Окружение сменило тему: перекрашиваемся, только если пользователь
// оставил «Как в Telegram».
function followSystem() {
  if (pref === 'system') apply()
}

// Вызывается один раз до первого рендера, чтобы тема не мигала при запуске
// (ещё раньше её выставляет inline-скрипт в index.html).
export function initTheme() {
  pref = readStoredPref()
  apply()
  try {
    webApp()?.onEvent('themeChanged', followSystem)
  } catch {
    // Старый клиент без событий — тема обновится при следующем запуске.
  }
  try {
    window
      .matchMedia('(prefers-color-scheme: dark)')
      .addEventListener?.('change', followSystem)
  } catch {
    // Нет matchMedia — следить не за чем.
  }
}

export function setThemePref(next: ThemePref) {
  pref = next
  storePref(next)
  apply()
  listeners.forEach((listener) => listener())
}

function subscribe(listener: () => void) {
  listeners.add(listener)
  return () => {
    listeners.delete(listener)
  }
}

// Текущий выбор пользователя; компонент перерисовывается при его смене.
export function useThemePref(): ThemePref {
  return useSyncExternalStore(subscribe, () => pref)
}
