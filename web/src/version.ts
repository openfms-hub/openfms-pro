declare const __OPENFMS_PRODUCT_RUNTIME_VERSION__: string | undefined

export function productRuntimeVersion() {
  if (typeof __OPENFMS_PRODUCT_RUNTIME_VERSION__ !== 'undefined' && __OPENFMS_PRODUCT_RUNTIME_VERSION__) {
    return __OPENFMS_PRODUCT_RUNTIME_VERSION__
  }
  return 'dev'
}

export const PRODUCT_RUNTIME_VERSION = productRuntimeVersion()
