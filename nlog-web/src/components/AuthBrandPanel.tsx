import { CheckOutlined, CloudServerOutlined } from '@ant-design/icons'

const FEATURES = [
  'Markdown 编辑与分屏实时预览',
  '多级目录归档与标题搜索',
  '导入导出 Markdown / HTML / PDF / JSON',
  '回收站保留 30 天，误删可恢复',
]

/** 登录 / 注册页左侧品牌面板（窄屏自动隐藏） */
export default function AuthBrandPanel() {
  return (
    <aside className="nl-auth-brand">
      <div className="nl-auth-logo">
        <span className="nl-auth-logo-mark">
          <CloudServerOutlined />
        </span>
        NLog 笔记
      </div>

      <div>
        <h1 className="nl-auth-headline">
          把想法记下来，
          <br />
          让知识可检索。
        </h1>
        <p className="nl-auth-sub">
          一份轻量的云端 Markdown 笔记：多级目录归档、分屏实时预览、批量导入导出，并可通过 API 令牌让 AI agent 检索你的笔记。
        </p>
        <ul className="nl-auth-features">
          {FEATURES.map((f) => (
            <li key={f}>
              <CheckOutlined />
              {f}
            </li>
          ))}
        </ul>
      </div>

      {/* 占位：保持「标识 / 卖点 / 底部」三段式节奏，版本号只在右侧表单下方展示一次 */}
      <div className="nl-auth-foot" aria-hidden="true" />
    </aside>
  )
}
