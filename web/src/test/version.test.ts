import { describe, expect, it } from 'vitest'
import { productRuntimeVersion } from '../version'

describe('product runtime version', () => {
  it('uses the build-injected version value', () => {
    expect(productRuntimeVersion()).toBe('v9.9-test')
  })
})
