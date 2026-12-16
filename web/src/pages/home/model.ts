import { plural } from '../../shared/lib/format.ts'
export function greeting(firstName?: string) {
  const name = firstName?.trim()
  return name ? `Привет, ${name}!` : 'Привет!'
}

// Описание пункта «Теги» на главной: число своих меток, если оно известно.
export function tagsDescription(count?: number) {
  const tail = 'настроение, компания, повод.'
  if (!count) return `Свои метки: ${tail}`
  return `${count} ${plural(count, ['своя метка', 'свои метки', 'своих меток'])}: ${tail}`
}
