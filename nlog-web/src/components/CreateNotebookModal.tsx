import { useEffect } from 'react'
import { Form, Input, Modal } from 'antd'

interface Props {
  open: boolean
  title: string
  initialValue?: string
  confirmLoading?: boolean
  onOk: (name: string) => void
  onCancel: () => void
}

/** 新建/重命名目录弹窗 */
export default function CreateNotebookModal({ open, title, initialValue, confirmLoading, onOk, onCancel }: Props) {
  const [form] = Form.useForm<{ name: string }>()

  useEffect(() => {
    if (open) {
      form.setFieldsValue({ name: initialValue || '' })
    }
  }, [open, initialValue, form])

  const handleOk = async () => {
    const { name } = await form.validateFields()
    onOk(name.trim())
  }

  return (
    <Modal title={title} open={open} onOk={handleOk} onCancel={onCancel} confirmLoading={confirmLoading} destroyOnHidden>
      <Form form={form} layout="vertical">
        <Form.Item
          name="name"
          label="目录名称"
          rules={[
            { required: true, message: '请输入目录名称' },
            { max: 50, message: '目录名称不能超过 50 个字符' },
          ]}
        >
          <Input placeholder="请输入目录名称" maxLength={50} autoFocus />
        </Form.Item>
      </Form>
    </Modal>
  )
}
