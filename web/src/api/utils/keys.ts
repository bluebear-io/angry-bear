// Recursive snake_case <-> camelCase for the console API. `rawKeys` lists snake
// keys whose VALUE is copied verbatim (its inner keys are not converted): for
// dictionaries keyed by ids or names rather than field names.

const snakeToCamel = (key: string): string =>
  key.replace(/_([a-z0-9])/g, (_match, char: string) => char.toUpperCase())

const camelToSnake = (key: string): string => key.replace(/[A-Z]/g, (c) => `_${c.toLowerCase()}`)

const mapKeys = (
  value: unknown,
  convert: (key: string) => string,
  rawKeys: readonly string[]
): unknown => {
  if (Array.isArray(value)) {
    return value.map((item) => mapKeys(item, convert, rawKeys))
  }
  if (value !== null && typeof value === 'object') {
    return Object.fromEntries(
      Object.entries(value).map(([key, val]) => [
        convert(key),
        rawKeys.includes(key) ? val : mapKeys(val, convert, rawKeys),
      ])
    )
  }
  return value
}

export const camelizeKeys = (value: unknown, rawKeys: readonly string[] = []): unknown =>
  mapKeys(value, snakeToCamel, rawKeys)

export const snakeizeKeys = (value: unknown): unknown => mapKeys(value, camelToSnake, [])

export type SnakeToCamelCase<S extends string> = S extends `${infer Head}_${infer Tail}`
  ? `${Head}${Capitalize<SnakeToCamelCase<Tail>>}`
  : S

export type DeepCamelCase<T> =
  T extends Array<infer U>
    ? Array<DeepCamelCase<U>>
    : T extends object
      ? { [K in keyof T as K extends string ? SnakeToCamelCase<K> : K]: DeepCamelCase<T[K]> }
      : T
