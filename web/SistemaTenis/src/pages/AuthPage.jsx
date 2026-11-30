import { motion } from 'motion/react'
import { useState } from 'react'
import { login, register } from '../api/client'
import { useI18n } from '../i18n/useI18n.js'

export function AuthPage({ onAuthSuccess, nextPath = '/chat', onNavigate }) {
  const { lang, t } = useI18n()
  const [mode, setMode] = useState('login')
  const [name, setName] = useState('')
  const [email, setEmail] = useState('')
  const [password, setPassword] = useState('')
  const [submitting, setSubmitting] = useState(false)
  const [error, setError] = useState('')

  const handleSubmit = async (e) => {
    e.preventDefault()
    setSubmitting(true)
    setError('')
    try {
      if (mode === 'register') {
        await register(name, email, password)
      }
      const user = await login(email, password)
      onAuthSuccess?.(user)
      onNavigate?.(nextPath || '/chat')
    } catch (err) {
      setError(err.message || t('auth.errorFallback'))
    } finally {
      setSubmitting(false)
    }
  }

  return (
    <div className="dark-surface flex min-h-[calc(100svh-57px)] items-center justify-center bg-[#0C0C0D] px-4 py-12 text-[#FFFFFF]">
      <div className="w-full max-w-md border border-[#FFFFFF]/14 bg-[#141417] p-6 sm:p-8">
        <div
          role="tablist"
          aria-label={t('auth.eyebrow')}
          className="grid grid-cols-2 gap-1 bg-[#FFFFFF]/[0.06] p-1"
        >
          {[
            { id: 'login', label: t('auth.loginTab') },
            { id: 'register', label: t('auth.registerTab') },
          ].map((tab) => {
            const active = mode === tab.id
            return (
              <button
                key={tab.id}
                type="button"
                role="tab"
                aria-selected={active}
                onClick={() => {
                  setMode(tab.id)
                  setError('')
                }}
                className={`pressable relative py-2.5 font-mono-tech text-xs font-bold uppercase tracking-wider ${
                  active ? 'text-[#0C0C0D]' : 'text-[#FFFFFF]/65 hover:text-[#FFFFFF]'
                }`}
              >
                {active && (
                  <motion.span
                    layoutId="auth-switch"
                    transition={{ type: 'spring', bounce: 0, duration: 0.32 }}
                    className="absolute inset-0 bg-[#C8FF00]"
                  />
                )}
                <span className="relative z-10">{tab.label}</span>
              </button>
            )
          })}
        </div>

        <h1 className="font-display mt-6 text-4xl font-black uppercase text-[#FFFFFF]">
          {mode === 'login' ? t('auth.loginTitle') : t('auth.registerTitle')}
        </h1>
        <p className="mt-1 text-xs text-[#FFFFFF]/60">
          {mode === 'login'
            ? lang === 'en'
              ? 'Sign in to unlock the AI Advisor and save your session.'
              : 'Entre para destravar o Consultor IA e salvar sua sessão.'
            : lang === 'en'
              ? 'Create your free account to generate personalized dossiers.'
              : 'Crie sua credencial gratuita para gerar dossiês personalizados.'}
        </p>

        <form onSubmit={handleSubmit} className="mt-6 space-y-4">
          {mode === 'register' && (
            <div>
              <label
                htmlFor="auth-name"
                className="block font-mono-tech text-[10px] font-bold uppercase tracking-widest text-[#FFFFFF]/65"
              >
                {t('auth.nameLabel')}
              </label>
              <input
                id="auth-name"
                type="text"
                required
                minLength={2}
                value={name}
                onChange={(e) => setName(e.target.value)}
                placeholder={t('auth.namePlaceholder')}
                className="mt-1.5 w-full border border-[#FFFFFF]/15 bg-[#0C0C0D] px-3.5 py-2.5 text-sm text-[#FFFFFF] placeholder:text-[#FFFFFF]/35 focus:border-[#C8FF00] focus:outline-none"
              />
            </div>
          )}

          <div>
            <label
              htmlFor="auth-email"
              className="block font-mono-tech text-[10px] font-bold uppercase tracking-widest text-[#FFFFFF]/65"
            >
              {t('auth.emailLabel')}
            </label>
            <input
              id="auth-email"
              type="email"
              required
              autoComplete="email"
              value={email}
              onChange={(e) => setEmail(e.target.value)}
              placeholder={t('auth.emailPlaceholder')}
              className="mt-1.5 w-full border border-[#FFFFFF]/15 bg-[#0C0C0D] px-3.5 py-2.5 text-sm text-[#FFFFFF] placeholder:text-[#FFFFFF]/35 focus:border-[#C8FF00] focus:outline-none"
            />
          </div>

          <div>
            <label
              htmlFor="auth-password"
              className="block font-mono-tech text-[10px] font-bold uppercase tracking-widest text-[#FFFFFF]/65"
            >
              {t('auth.passwordLabel')}
            </label>
            <input
              id="auth-password"
              type="password"
              required
              autoComplete={mode === 'login' ? 'current-password' : 'new-password'}
              minLength={mode === 'register' ? 8 : 1}
              value={password}
              onChange={(e) => setPassword(e.target.value)}
              placeholder={mode === 'register' ? t('auth.passwordPlaceholder') : '••••••••'}
              className="mt-1.5 w-full border border-[#FFFFFF]/15 bg-[#0C0C0D] px-3.5 py-2.5 text-sm text-[#FFFFFF] placeholder:text-[#FFFFFF]/35 focus:border-[#C8FF00] focus:outline-none"
            />
          </div>

          {error && (
            <div
              role="alert"
              className="border border-red-400/50 bg-red-950/70 px-3.5 py-2.5 text-xs font-medium text-red-200"
            >
              {error}
            </div>
          )}

          <button
            type="submit"
            disabled={submitting}
            className="pressable mt-2 flex w-full items-center justify-center bg-[#C8FF00] py-3.5 font-mono-tech text-xs font-extrabold uppercase tracking-wider text-[#0C0C0D] hover:bg-[#B8EC00] disabled:opacity-50"
          >
            {submitting
              ? t('auth.submitting')
              : mode === 'login'
                ? `${t('auth.submitLogin')} →`
                : `${t('auth.submitRegister')} →`}
          </button>
        </form>
      </div>
    </div>
  )
}
