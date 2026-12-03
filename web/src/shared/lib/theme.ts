// Чистая модель темы — без DOM и Telegram, чтобы проверяться тестами.
// Применение к странице и подписки — в themeController.ts.

// Фактическая тема интерфейса: значение data-theme на <html>.
export type Theme = 'dark' | 'light'

// Выбор пользователя: «Как в Telegram» либо явно светлая или тёмная.
// Хранится в localStorage этого устройства: на сервере его нет, а Telegram
// сохраняет localStorage Mini App между запусками.
export type ThemePref = 'system' | 'light' | 'dark'

// Тот же ключ читает inline-скрипт в index.html — до первой отрисовки.
export const themeStorageKey = 'kinolist.theme'

// Порядок значков в раскрытом переключателе.
export const themePrefs: readonly ThemePref[] = ['system', 'light', 'dark']

// Цвет фона каждой темы — для шапки и фона клиента Telegram, которые
// не видят CSS-переменных. Совпадает с --color-bg в tokens.css.
export const themeBackground: Record<Theme, string> = {
  dark: '#111311',
  light: '#f4f5ef',
}

// Тёмная — утверждённый дизайн, поэтому всё, кроме явного «light»,
// включая пустое и испорченное значение, читается как тёмная.
export function parseTheme(value: string | null | undefined): Theme {
  return value === 'light' ? 'light' : 'dark'
}

// «light» и «dark», сохранённые прежним двухрежимным переключателем,
// остаются явным выбором. Пустое и испорченное значение — «Как в Telegram».
export function parseThemePref(value: string | null | undefined): ThemePref {
  return value === 'light' || value === 'dark' ? value : 'system'
}

// Что известно о теме окружения. telegram — colorScheme клиента, только
// внутри Telegram; prefers — prefers-color-scheme, только вне Telegram.
export interface SystemSignals {
  telegram?: string | null
  prefers?: string | null
}

// null — окружение о теме ничего не сообщило.
export function systemTheme(signals: SystemSignals): Theme | null {
  const { telegram, prefers } = signals
  if (telegram === 'light' || telegram === 'dark') return telegram
  if (prefers === 'light' || prefers === 'dark') return prefers
  return null
}

// Явный выбор главнее окружения; «Как в Telegram» без сведений об
// окружении — тёмная, как утверждённый дизайн.
export function resolveTheme(pref: ThemePref, system: Theme | null): Theme {
  if (pref === 'system') return system ?? 'dark'
  return pref
}
