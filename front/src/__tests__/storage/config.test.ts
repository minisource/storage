import { describe, it, expect } from 'vitest'

// Note: config is evaluated at module load from env. We only assert the public
// helpers and defaults available after import in the test environment.

describe('storage config defaults', () => {
  it('exposes gateway-first path helpers', async () => {
    const { config, storagePath, authPath, getAxiosBaseUrl } = await import(
      '@/config'
    )

    expect(config.api.baseUrl).toBeTruthy()
    expect(config.api.storagePath).toMatch(/storage|api/i)
    expect(config.app.code).toBeTruthy()
    expect(getAxiosBaseUrl()).toBeTruthy()
    expect(storagePath('/files')).toContain('files')
    expect(authPath('/login')).toContain('login')
    // No hardcoded storage backend port in effective storage base when direct override is off
    if (!config.api.directStorageUrl) {
      expect(config.api.storageBaseUrl).not.toMatch(/:5004\b/)
    }
  })
})
