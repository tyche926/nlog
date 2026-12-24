import React from 'react'
import ReactDOM from 'react-dom/client'
import { RouterProvider } from 'react-router-dom'
import { ConfigProvider, App as AntdApp, type ThemeConfig } from 'antd'
import zhCN from 'antd/locale/zh_CN'
import dayjs from 'dayjs'
import 'dayjs/locale/zh-cn'
import { router } from './router'
import AntdGlobal from './components/AntdGlobal'
import ErrorBoundary from './components/ErrorBoundary'
import './styles/tokens.css'
import './styles/global.css'
import 'highlight.js/styles/github.css'

dayjs.locale('zh-cn')

/**
 * antd 主题：与 src/styles/tokens.css 保持同一套蓝白令牌。
 * 只声明 antd 自身可消费的 token，组件级视觉细节在 global.css 中校准。
 */
const theme: ThemeConfig = {
  token: {
    colorPrimary: '#2563eb',
    colorInfo: '#2563eb',
    colorSuccess: '#12a150',
    colorWarning: '#d97706',
    colorError: '#e5484d',
    colorLink: '#2563eb',
    colorLinkHover: '#1d4ed8',
    colorTextBase: '#0f172a',
    colorBgBase: '#ffffff',
    colorBgLayout: '#f4f7fc',
    colorBorder: '#e4eaf4',
    colorBorderSecondary: '#eef3fa',
    borderRadius: 8,
    borderRadiusLG: 12,
    borderRadiusSM: 6,
    fontFamily:
      "'Inter', -apple-system, BlinkMacSystemFont, 'Segoe UI', 'PingFang SC', 'Hiragino Sans GB', 'Microsoft YaHei', sans-serif",
    fontSize: 14,
    lineHeight: 1.6,
    controlHeight: 36,
    wireframe: false,
    boxShadowSecondary: '0 2px 4px rgba(15,23,42,0.04), 0 24px 48px -20px rgba(37,99,235,0.28)',
  },
  components: {
    Button: {
      fontWeight: 500,
      primaryShadow: 'none',
      defaultShadow: 'none',
      dangerShadow: 'none',
    },
    Input: {
      hoverBorderColor: '#9dc1ff',
      activeBorderColor: '#2563eb',
      activeShadow: '0 0 0 3px rgba(37,99,235,0.16)',
      paddingBlock: 6,
      paddingInline: 12,
    },
    Select: {
      optionSelectedBg: '#f2f7ff',
    },
    Table: {
      headerBg: '#f8fbff',
      headerColor: '#64748b',
      headerSplitColor: 'transparent',
      rowHoverBg: '#f8fbff',
      borderColor: '#eef3fa',
      cellPaddingBlock: 12,
    },
    Modal: {
      borderRadiusLG: 18,
      titleFontSize: 16,
      contentBg: '#ffffff',
    },
    Tag: {
      defaultBg: '#f1f5f9',
      defaultColor: '#475569',
    },
    Segmented: {
      trackBg: '#eef3fa',
      itemSelectedBg: '#ffffff',
      itemColor: '#64748b',
      itemSelectedColor: '#0f172a',
    },
    Tree: {
      titleHeight: 34,
      nodeHoverBg: '#f2f7ff',
      nodeSelectedBg: '#f2f7ff',
    },
    Pagination: {
      itemActiveBg: '#f2f7ff',
    },
    Checkbox: {
      borderRadiusSM: 5,
    },
    Form: {
      labelColor: '#334155',
    },
  },
}

ReactDOM.createRoot(document.getElementById('root')!).render(
  <React.StrictMode>
    <ConfigProvider locale={zhCN} theme={theme}>
      <AntdApp>
        <AntdGlobal />
        <ErrorBoundary>
          <RouterProvider router={router} />
        </ErrorBoundary>
      </AntdApp>
    </ConfigProvider>
  </React.StrictMode>,
)
