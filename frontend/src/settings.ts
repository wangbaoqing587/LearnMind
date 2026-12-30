import { UserIcon, ControlPlatformIcon, ChartLineIcon, SecuredIcon } from './icons'

export const settingsSections = [
  { key: 'preferences', label: '个人信息', icon: UserIcon },
  { key: 'models', label: '模型配置', icon: ControlPlatformIcon },
  { key: 'usage', label: '用量记录', icon: ChartLineIcon },
  { key: 'account', label: '账号与安全', icon: SecuredIcon },
] as const
export type SettingsSection = (typeof settingsSections)[number]['key']
