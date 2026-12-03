// Вкладки нижней панели (Figma, «Navigation / Bottom bar»): пять разделов
// в порядке макета. Подписей на панели нет — label уходит в aria-label и
// title вкладки.
export type ShellTab =
  'want_to_watch' | 'watched' | 'genres' | 'directors' | 'actors'

export const shellTabs: readonly {
  key: ShellTab
  label: string
  path: string
}[] = [
  {
    key: 'want_to_watch',
    label: 'На потом',
    path: '/collection/want_to_watch',
  },
  { key: 'watched', label: 'Просмотрено', path: '/collection/watched' },
  { key: 'genres', label: 'Жанры', path: '/genres' },
  { key: 'directors', label: 'Режиссёры', path: '/v2/directors' },
  { key: 'actors', label: 'Актёры', path: '/actors' },
]
