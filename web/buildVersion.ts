import fs from 'node:fs'
import path from 'node:path'

export function readProductRuntimeVersion() {
  const versionPath = [
    path.resolve(__dirname, '..', 'VERSION'),
    path.resolve(process.cwd(), 'VERSION'),
  ].find(candidate => fs.existsSync(candidate))
  if (!versionPath) return 'dev'
  const version = fs.readFileSync(versionPath, 'utf8').trim()
  return version || 'dev'
}

export function productRuntimeVersionDefine() {
  return {
    __OPENFMS_PRODUCT_RUNTIME_VERSION__: JSON.stringify(readProductRuntimeVersion()),
    __OPENFMS_BUILD_COMMIT__: JSON.stringify(process.env.OPENFMS_BUILD_COMMIT || 'unknown'),
  }
}
