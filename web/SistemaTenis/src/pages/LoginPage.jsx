import { useState } from 'react'
import { login } from '../api/client'

export function LoginPage({ onLoginSuccess }) {
  const [email, setEmail] = useState('')
  const [password, setPassword] = useState('')
  const [submitting, setSubmitting] = useState(false)
  const [error, setError] = useState('')

  const handleSubmit = async (e) => {
    e.preventDefault()
    setSubmitting(true)
    setError('')
    try {
      const user = await login(email, password)
      onLoginSuccess?.(user)
    } catch (err) {
      setError(err.message || 'Falha ao autenticar')
    } finally {
      setSubmitting(false)
    }
  }

  return (
    <div className="flex min-h-screen items-center justify-center bg-[#0C0C0D] px-4 text-[#F4F4F0]">
      <div className="w-full max-w-md border border-white/15 bg-[#121215] p-8">
        <h1 className="font-display text-3xl font-black uppercase tracking-tight text-[#F4F4F0]">
          TRAINKI® · Controle de Coleta
        </h1>
        <p className="mt-1.5 text-xs text-[#9A9AA4]">
          Autentique-se com credenciais de administrador para operar as 5 etapas do pipeline.
        </p>

        <form onSubmit={handleSubmit} className="mt-6 space-y-4">
          <div>
            <label
              htmlFor="email"
              className="block font-mono text-xs uppercase tracking-wider text-[#C8C8D2]"
            >
              E-mail Operacional
            </label>
            <input
              id="email"
              type="email"
              required
              value={email}
              onChange={(e) => setEmail(e.target.value)}
              placeholder="admin@trainki.com"
              className="mt-1.5 w-full border border-white/15 bg-[#0C0C0D] px-3.5 py-2.5 text-sm text-[#F4F4F0] placeholder-[#666670] focus:border-[#C8FF00] focus:outline-none"
            />
          </div>

          <div>
            <label
              htmlFor="password"
              className="block font-mono text-xs uppercase tracking-wider text-[#C8C8D2]"
            >
              Chave de Acesso
            </label>
            <input
              id="password"
              type="password"
              required
              value={password}
              onChange={(e) => setPassword(e.target.value)}
              className="mt-1.5 w-full border border-white/15 bg-[#0C0C0D] px-3.5 py-2.5 text-sm text-[#F4F4F0] focus:border-[#C8FF00] focus:outline-none"
            />
          </div>

          {error && (
            <div className="border border-[#FF3B1D]/50 bg-[#FF3B1D]/15 px-3.5 py-2.5 text-xs text-[#FFA394]">
              {error}
            </div>
          )}

          <button
            type="submit"
            disabled={submitting}
            className="w-full bg-[#C8FF00] py-3 font-mono text-xs font-bold uppercase tracking-wider text-[#0C0C0D] transition-colors hover:bg-[#d8ff33] disabled:opacity-40"
          >
            {submitting ? 'Autenticando...' : 'Acessar Painel de Coleta'}
          </button>
        </form>
      </div>
    </div>
  )
}
