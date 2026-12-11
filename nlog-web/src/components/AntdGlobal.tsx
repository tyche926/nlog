import { App } from 'antd'

type AppStatics = ReturnType<typeof App.useApp>

let message: AppStatics['message']
let modal: AppStatics['modal']
let notification: AppStatics['notification']

/** 挂载在 AntdApp 内部，把 useApp 的静态方法提升为模块级单例，
 *  供 axios 拦截器等非组件环境使用（避免 antd v5 静态方法告警） */
export default function AntdGlobal() {
  const app = App.useApp()
  message = app.message
  modal = app.modal
  notification = app.notification
  return null
}

export { message, modal, notification }
