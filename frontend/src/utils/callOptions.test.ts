import { describe, expect, it } from 'vitest'
import { callError, callOptions, callPlatforms, selectCallPlatform } from './callOptions'

describe('Call accounts and directions', () => {
  it('limits creator platforms and checks mode against both direction and provider', () => {
    expect(callPlatforms('in')).not.toContain('bitrix')
    expect(callPlatforms('out')).toContain('bitrix')
    expect(callOptions('vk', 'in').modes).toEqual([])
    expect(callError({ platform: 'vk', mode: 'video' }, 'in')).toBe('modeInvalid')
    expect(callError({ platform: 'vk', mode: 'video', join_link: 'meeting' }, 'out')).toBe('')
    expect(callError({ platform: 'wbstream', mode: 'dc+kcp' }, 'in')).toBe('modeInvalid')
    expect(callError({ platform: 'bitrix' }, 'out')).toBe('joinLinkRequired')
    expect(callError({ platform: 'blink', credentials_path: '../other.json' }, 'in')).toBe('credentialsInvalid')
    expect(callError({ platform: 'dion', email: 'test@example.org' }, 'in')).toBe('loginRequired')
  })

  it('drops previous sign-in data when switching provider', () => {
    const call = {
      platform: 'blink', credentials_path: 'account.json', cookies: [{ name: 'blink_access_token', value: 'example' }],
      password: 'example', email: 'test@example.org', join_link: 'room', mode: 'dc+kcp', max_buffered_amount: 1024,
    }
    selectCallPlatform(call, 'telemost')
    expect(call).toEqual({ platform: 'telemost' })
  })
})
