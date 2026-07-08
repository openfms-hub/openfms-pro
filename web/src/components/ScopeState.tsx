import { useTranslation } from 'react-i18next'

export function NoScopeState() {
  const { t } = useTranslation()
  return <p className="empty">{t('scope.no_scope')}</p>
}

export function PermissionDeniedState() {
  const { t } = useTranslation()
  return <p className="error-banner">{t('scope.permission_denied')}</p>
}
