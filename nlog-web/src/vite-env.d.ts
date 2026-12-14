/// <reference types="vite/client" />

interface ImportMetaEnv {
  readonly VITE_API_BASE_URL?: string
}

interface ImportMeta {
  readonly env: ImportMetaEnv
}

/** 构建期由 vite.config.ts define 注入的应用版本号 */
declare const __APP_VERSION__: string
