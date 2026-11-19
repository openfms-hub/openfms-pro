declare const __OPENFMS_PRODUCT_RUNTIME_VERSION__: string | undefined
declare const __OPENFMS_BUILD_COMMIT__: string | undefined

export function productRuntimeVersion() {
  if (typeof __OPENFMS_PRODUCT_RUNTIME_VERSION__ !== 'undefined' && __OPENFMS_PRODUCT_RUNTIME_VERSION__) {
    return __OPENFMS_PRODUCT_RUNTIME_VERSION__
  }
  return 'dev'
}

export const PRODUCT_RUNTIME_VERSION = productRuntimeVersion()

export function productBuildCommit() {
  if (typeof __OPENFMS_BUILD_COMMIT__ !== 'undefined' && __OPENFMS_BUILD_COMMIT__) {
    return __OPENFMS_BUILD_COMMIT__
  }
  return 'unknown'
}
