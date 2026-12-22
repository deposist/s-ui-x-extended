import hints from './help.json'
import type { Schema } from './schema'

const catalog: Record<string, string[]> = hints
export function fieldText(name: string, path: string, locale: string) {
  const keys = path.replace(/\[\d+\]/g, '').split('.')
  const context = keys.at(-2)
  const exact = [keys.join('.'), context + '.' + name, name].find(key => Object.hasOwn(catalog, key))
  const text = exact ? catalog[exact] : undefined
  const offset = locale === 'ru' ? 0 : 2
  return { label: text?.[offset] ?? name, hint: text?.[offset + 1] ?? '' }
}

export function shapeLabel(shape: Schema) {
  if (shape.pattern?.includes('ns|us')) return 'duration'
  if (shape.oneOf || shape.allOf || shape.properties || shape.additionalProperties) return 'object'
  return shape.type ?? 'string'
}
