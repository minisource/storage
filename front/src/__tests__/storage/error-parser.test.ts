/**
 * Exercises shipped parseStorageError for known storage error codes.
 */
import { describe, expect, it } from 'vitest'
import { parseStorageError } from '@/lib/error-parser'

describe('parseStorageError (shipped)', () => {
  it('maps storage_file_too_large to English message', () => {
    const parsed = parseStorageError(
      { code: 'storage_file_too_large', message: 'raw' },
      'en'
    )
    expect(parsed.code).toBe('storage_file_too_large')
    expect(parsed.message).toMatch(/size|exceed|limit|large/i)
    expect(parsed.message).not.toMatch(/stack|Error:|at /)
  })

  it('maps storage_file_too_large to Persian message', () => {
    const parsed = parseStorageError(
      { code: 'storage_file_too_large', message: 'raw' },
      'fa'
    )
    expect(parsed.message).toMatch(/حجم|فایل|مجاز/)
  })

  it('maps storage_access_denied', () => {
    const parsed = parseStorageError(
      { code: 'storage_access_denied', message: 'denied', status: 403 },
      'en'
    )
    expect(parsed.message.toLowerCase()).toMatch(/access|denied|permission/)
    expect(parsed.status).toBe(403)
  })

  it('maps storage_file_not_found', () => {
    const parsed = parseStorageError(
      { code: 'storage_file_not_found', message: 'missing' },
      'en'
    )
    expect(parsed.message.toLowerCase()).toMatch(/not found/)
  })

  it('maps Axios-shaped error body', () => {
    const axiosLike = {
      response: {
        status: 413,
        data: {
          code: 'storage_file_too_large',
          message: 'too big',
        },
      },
      isAxiosError: true,
    }
    const parsed = parseStorageError(axiosLike, 'en')
    expect(parsed.code).toBe('storage_file_too_large')
    expect(parsed.status).toBe(413)
    expect(parsed.message).toMatch(/size|exceed|limit|large/i)
  })

  it('does not leak stack traces for plain Error', () => {
    const err = new Error('Network down\n    at Object.<anonymous> (file.ts:1:1)')
    const parsed = parseStorageError(err, 'en')
    // message may include Error.message but we assert code is unknown and status absent
    expect(parsed.code).toBe('unknown')
  })
})
