// A numeric fallback_delay in an older route rule is a time.Duration
// encoded in nanoseconds. Text durations may combine units, as in 1s250ms.
const milliseconds: Record<string, number> = {
  ns: 1e-6, us: 0.001, 'µs': 0.001, 'μs': 0.001, ms: 1,
  s: 1000, m: 60000, h: 3600000, d: 86400000,
}

export function durationMs(value: string | number | null | undefined): number | undefined {
  if (typeof value === 'number') return Number.isFinite(value) ? value / 1e6 : undefined
  if (!value) return undefined
  if (value === '0') return 0
  const token = /(\d+(?:\.\d*)?|\.\d+)(ns|us|µs|μs|ms|s|m|h|d)/gy
  let index = 0
  let total = 0
  while (index < value.length) {
    const part = token.exec(value)
    if (!part) return undefined
    index = token.lastIndex
    total += Number(part[1]) * milliseconds[part[2]]
  }
  return Number.isFinite(total) ? total : undefined
}

export function durationText(value: string | number | null | undefined, unit: 's' | 'ms' = 'ms'): string | undefined {
  if (value == null || String(value).trim() === '') return undefined
  const n = Number(value)
  if (!Number.isFinite(n) || n < 0) return undefined
  if (n > 0 && n < 0.000001) return Math.round(n * milliseconds[unit] * 1e6) + 'ns'
  return n + unit
}
