import { useState } from 'react'
import { useNavigate } from 'react-router-dom'
import { useTranslation } from 'react-i18next'
import { useAuth } from '../hooks/useAuth'
import { productBuildCommit, productRuntimeVersion } from '../version'

export default function Login() {
  const { t } = useTranslation()
  const { login } = useAuth()
  const navigate = useNavigate()
  const [username, setUsername] = useState('')
  const [password, setPassword] = useState('')
  const [error, setError] = useState('')
  const [loading, setLoading] = useState(false)

  const handleSubmit = async (e: React.FormEvent) => {
    e.preventDefault()
    setError('')
    setLoading(true)
    try {
      await login(username, password)
      navigate('/', { replace: true })
    } catch {
      setError(t('auth.error'))
    } finally {
      setLoading(false)
    }
  }

  return (
    <div className="login-page">
      <form className="login-form" onSubmit={handleSubmit}>
        <h1>{t('app.title')}</h1>
        <p className="login-subtitle">{t('app.subtitle', { version: productRuntimeVersion() })} · build {productBuildCommit()}</p>
        {error && <div className="error-banner">{error}</div>}
        <input type="text" placeholder={t('auth.username')} value={username}
          onChange={e => setUsername(e.target.value)} required autoFocus />
        <input type="password" placeholder={t('auth.password')} value={password}
          onChange={e => setPassword(e.target.value)} required />
        <button type="submit" disabled={loading}>{loading ? t('common.loading') : t('auth.submit')}</button>
      </form>
    </div>
  )
}
