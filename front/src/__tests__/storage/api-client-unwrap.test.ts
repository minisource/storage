import { describe, it, expect } from 'vitest'
import { unwrapEnvelope } from '@/lib/api-client'

describe('unwrapEnvelope', () => {
  it('unwraps go-common result field', () => {
    expect(unwrapEnvelope({ success: true, result: { id: '1' } })).toEqual({
      id: '1',
    })
  })

  it('unwraps data envelope', () => {
    expect(unwrapEnvelope({ success: true, data: { id: '2' } })).toEqual({
      id: '2',
    })
  })

  it('returns body as-is when no envelope', () => {
    expect(unwrapEnvelope({ id: '3' })).toEqual({ id: '3' })
  })
})
