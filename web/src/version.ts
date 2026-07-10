declare const __OPENFMS_PRODUCT_RUNTIME_VERSION__: string | undefined

export function productRuntimeVersion() {
  return __OPENFMS_PRODUCT_RUNTIME_VERSION__ || 'dev'
}

export const PRODUCT_RUNTIME_VERSION = productRuntimeVersion()
