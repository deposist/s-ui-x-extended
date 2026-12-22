import { describe, expect, it } from 'vitest'
import { durationMs, durationText } from './coreDuration'

describe('sing-box durations', () => {
  it('reads old route nanoseconds and current strings without truncation', () => {
    expect(durationMs(300000000)).toBe(300)
    expect(durationMs('1.5s')).toBe(1500)
    expect(durationMs('2m3s50ms')).toBe(123050)
    expect(durationMs('250µs')).toBe(0.25)
    expect(durationMs('300ms junk')).toBeUndefined()
    expect(durationMs('1.5')).toBeUndefined()
  })

  it('keeps explicit defaults, zero and subsecond edits', () => {
    expect(durationText(300)).toBe('300ms')
    expect(durationText('0')).toBe('0ms')
    expect(durationText('0.25', 's')).toBe('0.25s')
    expect(durationText('')).toBeUndefined()
    expect(durationText(-5)).toBeUndefined()
  })
})
