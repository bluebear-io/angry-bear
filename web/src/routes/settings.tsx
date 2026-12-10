import { createFileRoute } from '@tanstack/react-router'
import { SettingsController } from '@features/settings/SettingsController'

export const Route = createFileRoute('/settings')({ component: SettingsController })
