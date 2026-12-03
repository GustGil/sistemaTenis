import { motion, useReducedMotion } from 'motion/react'
import { useEffect, useState } from 'react'
import { askChatRecommendations, submitChatFeedback } from '../api/client'
import { SneakerImage } from '../components/SneakerImage'
import { useI18n } from '../i18n/useI18n.js'
import { formatPrice, getRatingMetrics, hasComparableMetrics } from '../utils/format'

const SCENARIOS_BY_LANG = {
  pt: [
    {
      tag: 'LONGÃO',
      prompt:
        'Quero um tênis com ótimo amortecimento para treinos longos no asfalto até R$ 1.200.',
    },
    {
      tag: 'PROVA 10K',
      prompt: 'Preciso de um modelo leve e responsivo para tiros de velocidade e provas de 10km.',
    },
    {
      tag: 'USO DIÁRIO',
      prompt: 'Busco tênis com alta aderência e durabilidade para rotina diária intensa.',
    },
  ],
  en: [
    {
      tag: 'LONG RUN',
      prompt: 'I want a well-cushioned shoe for long road runs under R$ 1,200.',
    },
    {
      tag: '10K RACE',
      prompt: 'I need a lightweight, responsive model for speed workouts and 10K races.',
    },
    {
      tag: 'DAILY',
      prompt: 'Looking for high grip and durability for heavy daily mileage.',
    },
  ],
}

const STEPS_BY_LANG = {
  pt: [
    '01 // Interpretando perfil biomecânico e piso...',
    '02 // Consultando índice vetorial 0–100...',
    '03 // Cruzando compostos no glossário oficial...',
  ],
  en: [
    '01 // Interpreting biomechanical profile and surface...',
    '02 // Querying 0–100 vector index...',
    '03 // Cross-referencing compounds in official glossary...',
  ],
}

const STAGGER_DELAYS = [0, 0.05, 0.09, 0.12]

export function ChatPage({
  user,
  compareIds,
  onToggleCompare,
  onInspectSneaker,
  onSessionExpired,
  onNavigate,
}) {
  const { lang, t } = useI18n()
  const ratingMetrics = getRatingMetrics(lang)
  const SCENARIOS = SCENARIOS_BY_LANG[lang] || SCENARIOS_BY_LANG.pt
  const STEPS = STEPS_BY_LANG[lang] || STEPS_BY_LANG.pt
  const shouldReduceMotion = useReducedMotion()
  const [message, setMessage] = useState('')
  const [category, setCategory] = useState('')
  const [brand, setBrand] = useState('')
  const [maxPriceBrl, setMaxPriceBrl] = useState('')
  const [loading, setLoading] = useState(false)
  const [stepIdx, setStepIdx] = useState(0)
  const [error, setError] = useState('')
  const [result, setResult] = useState(null)
  const [sessionId, setSessionId] = useState('')
  const [lastPrompt, setLastPrompt] = useState('')
  const [feedbackByTurn, setFeedbackByTurn] = useState({})
  const [submittingFeedback, setSubmittingFeedback] = useState(false)

  useEffect(() => {
    if (!loading) return undefined
    const timer = setInterval(() => {
      setStepIdx((prev) => (prev < STEPS.length - 1 ? prev + 1 : prev))
    }, 850)
    return () => clearInterval(timer)
  }, [loading, STEPS.length])

  const executeRecommendation = async (msgText, { skipQualification = false } = {}) => {
    const trimmed = String(msgText || '').trim()
    if (loading || !trimmed) return

    setStepIdx(0)
    setLoading(true)
    setError('')
    setLastPrompt(trimmed)
    try {
      const payload = {
        session_id: sessionId || undefined,
        message: trimmed,
        skip_qualification: skipQualification || undefined,
        category: category.trim() || undefined,
        brand: brand.trim() || undefined,
        max_price_cents:
          maxPriceBrl !== ''
            ? Math.max(0, Math.round(Number(maxPriceBrl) * 100))
            : undefined,
        top_k: 4,
      }
      const idempotencyKey =
        typeof crypto !== 'undefined' && typeof crypto.randomUUID === 'function'
          ? crypto.randomUUID()
          : `rag-${Date.now()}-${Math.random().toString(36).slice(2, 10)}`
      const res = await askChatRecommendations(payload, { idempotencyKey })
      setResult(res)
      if (res?.session_id) {
        setSessionId(res.session_id)
      }
    } catch (err) {
      if (err?.status === 401) {
        onSessionExpired?.()
        setError(
          lang === 'en'
            ? 'Session expired. Sign in again to consult the advisor.'
            : 'Sessão expirada. Entre novamente para consultar o especialista.',
        )
        return
      }
      setError(err.message || t('chat.errorMsg'))
    } finally {
      setLoading(false)
    }
  }

  const handleSubmit = async (e) => {
    e.preventDefault()
    await executeRecommendation(message)
  }

  const handleFeedback = async (feedback) => {
    const turnId = result?.turn_id
    if (!turnId || submittingFeedback) return
    setSubmittingFeedback(true)
    try {
      await submitChatFeedback(turnId, feedback)
      setFeedbackByTurn((prev) => ({ ...prev, [turnId]: feedback }))
    } catch (err) {
      setError(err.message || t('chat.errorMsg'))
    } finally {
      setSubmittingFeedback(false)
    }
  }

  return (
    <div className="min-h-screen bg-[#F4F4F0] pb-28">
      {/* Cabeçalho Full-Bleed */}
      <section className="dark-surface bg-[#0C0C0D] px-4 py-10 text-[#FFFFFF] sm:px-8 lg:px-12">
        <span className="font-mono-tech text-[11px] font-bold uppercase tracking-[0.2em] text-[#C8FF00]">
          AI BIOMECHANICS CONCIERGE
        </span>
        <h1 className="font-display mt-1 text-5xl font-black uppercase leading-[0.88] text-[#FFFFFF] sm:text-7xl">
          {lang === 'en' ? (
            <>
              TAILORED{' '}
              <span className="font-editorial font-normal italic lowercase tracking-normal text-[#C8FF00]">
                dossier
              </span>
            </>
          ) : (
            <>
              DOSSIÊ{' '}
              <span className="font-editorial font-normal italic lowercase tracking-normal text-[#C8FF00]">
                personalizado
              </span>
            </>
          )}
        </h1>
      </section>

      {!user ? (
        <div className="border-b border-[#0C0C0D]/12 bg-[#FFFFFF] px-4 py-20 sm:px-8 lg:px-12">
          <div className="max-w-2xl">
            <span className="font-mono-tech text-xs font-bold uppercase tracking-widest text-[#3A5200]">
              {lang === 'en' ? 'SIGN-IN REQUIRED' : 'IDENTIFICAÇÃO NECESSÁRIA'}
            </span>
            <h2 className="font-editorial mt-3 text-4xl leading-tight text-[#0C0C0D] sm:text-5xl">
              {lang === 'en'
                ? 'Activate your free account to generate tailored dossiers.'
                : 'Ative sua credencial gratuita para gerar dossiês sob medida.'}
            </h2>
            <p className="mt-3 text-sm leading-relaxed text-[#636369]">
              {lang === 'en'
                ? 'The Catalog, X-Ray, and Comparison Arena are open to everyone. To run natural-language queries through the AI engine, sign in below.'
                : 'O Mural, o Raio-X e a Arena Comparadora são abertos. Para processar consultas em linguagem natural no motor de IA, identifique-se abaixo.'}
            </p>
            <div className="mt-8 flex flex-wrap gap-3">
              <button
                type="button"
                onClick={() => onNavigate('/login?next=/chat')}
                className="pressable bg-[#C8FF00] px-6 py-3.5 font-mono-tech text-xs font-extrabold uppercase tracking-wider text-[#0C0C0D] hover:bg-[#B8EC00]"
              >
                {lang === 'en' ? 'Sign in or Create Account →' : 'Entrar ou Criar Conta →'}
              </button>
              <button
                type="button"
                onClick={() => onNavigate('/sneakers')}
                className="pressable border border-[#0C0C0D] px-6 py-3.5 font-mono-tech text-xs font-bold uppercase tracking-wider text-[#0C0C0D] hover:bg-[#0C0C0D] hover:text-[#FFFFFF]"
              >
                {t('detail.backToCatalog')}
              </button>
            </div>
          </div>
        </div>
      ) : (
        <div className="grid border-b border-[#0C0C0D]/12 lg:grid-cols-12">
          {/* Painel Esquerdo: Briefing */}
          <form
            onSubmit={handleSubmit}
            className={`border-b border-[#0C0C0D]/12 bg-[#FFFFFF] p-6 sm:p-10 lg:border-r lg:border-b-0 ${
              user?.role === 'admin' ? 'lg:col-span-4' : 'lg:col-span-5'
            }`}
          >
            <div className="flex items-center justify-between">
              <label
                htmlFor="rag-msg"
                className="font-mono-tech text-xs font-bold uppercase tracking-widest text-[#0C0C0D]"
              >
                {lang === 'en' ? 'Describe your profile and goal' : 'Descreva seu perfil e objetivo'}
              </label>
              <span className="font-mono-tech text-[11px] text-[#636369]">
                {message.length}/500
              </span>
            </div>

            <textarea
              id="rag-msg"
              rows={4}
              required
              minLength={3}
              maxLength={500}
              value={message}
              onChange={(e) => setMessage(e.target.value)}
              placeholder={t('chat.placeholder')}
              className="mt-3 w-full border border-[#0C0C0D]/15 bg-[#F4F4F0] p-4 text-sm text-[#0C0C0D] focus:border-[#0C0C0D] focus:bg-[#FFFFFF] focus:outline-none"
            />

            <div className="mt-4 grid grid-cols-1 gap-3 sm:grid-cols-3">
              <div>
                <label
                  htmlFor="rag-cat"
                  className="block font-mono-tech text-[10px] font-bold uppercase text-[#636369]"
                >
                  {lang === 'en' ? 'Category' : 'Categoria'}
                </label>
                <input
                  id="rag-cat"
                  type="text"
                  value={category}
                  onChange={(e) => setCategory(e.target.value)}
                  placeholder="Running"
                  className="mt-1 w-full border border-[#0C0C0D]/15 bg-[#F4F4F0] px-3 py-2 text-xs text-[#0C0C0D] focus:border-[#0C0C0D] focus:bg-[#FFFFFF] focus:outline-none"
                />
              </div>
              <div>
                <label
                  htmlFor="rag-brand"
                  className="block font-mono-tech text-[10px] font-bold uppercase text-[#636369]"
                >
                  {t('compare.rowBrand')}
                </label>
                <input
                  id="rag-brand"
                  type="text"
                  value={brand}
                  onChange={(e) => setBrand(e.target.value)}
                  placeholder={lang === 'en' ? 'Any' : 'Qualquer'}
                  className="mt-1 w-full border border-[#0C0C0D]/15 bg-[#F4F4F0] px-3 py-2 text-xs text-[#0C0C0D] focus:border-[#0C0C0D] focus:bg-[#FFFFFF] focus:outline-none"
                />
              </div>
              <div>
                <label
                  htmlFor="rag-max"
                  className="block font-mono-tech text-[10px] font-bold uppercase text-[#636369]"
                >
                  {lang === 'en' ? 'Max (R$)' : 'Teto (R$)'}
                </label>
                <input
                  id="rag-max"
                  type="number"
                  min="0"
                  value={maxPriceBrl}
                  onChange={(e) => setMaxPriceBrl(e.target.value)}
                  placeholder="1200"
                  className="mt-1 w-full border border-[#0C0C0D]/15 bg-[#F4F4F0] px-3 py-2 font-mono-tech text-xs text-[#0C0C0D] focus:border-[#0C0C0D] focus:bg-[#FFFFFF] focus:outline-none"
                />
              </div>
            </div>

            {error && (
              <div
                role="alert"
                className="mt-4 border border-red-300 bg-red-50 px-4 py-3 text-xs font-medium text-red-900"
              >
                {error}
              </div>
            )}

            <button
              type="submit"
              disabled={loading || message.trim().length < 3}
              className="pressable mt-6 flex w-full items-center justify-between bg-[#0C0C0D] px-5 py-4 font-mono-tech text-xs font-extrabold uppercase tracking-wider text-[#C8FF00] hover:bg-[#1E1E22] disabled:opacity-45"
            >
              <span>
                {loading
                  ? t('chat.sending')
                  : lang === 'en'
                    ? 'Generate Recommendations'
                    : 'Gerar Recomendações'}
              </span>
              <span aria-hidden="true">→</span>
            </button>

            <div className="mt-8 border-t border-[#0C0C0D]/10 pt-5">
              <div className="font-mono-tech text-[10px] font-bold uppercase tracking-widest text-[#636369]">
                {t('chat.scenariosTitle')}
              </div>
              <div className="mt-3 space-y-2">
                {SCENARIOS.map((sc) => (
                  <button
                    key={sc.tag}
                    type="button"
                    onClick={() => setMessage(sc.prompt)}
                    className="pressable block w-full border border-[#0C0C0D]/10 bg-[#F4F4F0] p-3 text-left text-xs text-[#0C0C0D] hover:border-[#0C0C0D]"
                  >
                    <span className="mr-2 bg-[#0C0C0D] px-1.5 py-0.5 font-mono-tech text-[9px] font-bold text-[#C8FF00]">
                      {sc.tag}
                    </span>
                    <span>{sc.prompt}</span>
                  </button>
                ))}
              </div>
            </div>
          </form>

          {/* Painel Central/Direito: Dossiê */}
          <div
            className={`bg-[#F4F4F0] p-6 sm:p-10 ${
              user?.role === 'admin' ? 'lg:col-span-5' : 'lg:col-span-7'
            }`}
          >
            {loading ? (
              <div className="bg-[#0C0C0D] p-8 text-[#FFFFFF]">
                <div className="flex items-center gap-3">
                  <span className="inline-block h-4 w-4 animate-spin rounded-full border-2 border-[#C8FF00] border-t-transparent" />
                  <span className="font-mono-tech text-xs font-bold uppercase tracking-widest text-[#C8FF00]">
                    {lang === 'en' ? 'RAG ENGINE RUNNING' : 'MOTOR RAG EM EXECUÇÃO'}
                  </span>
                </div>
                <div className="mt-6 space-y-2.5">
                  {STEPS.map((label, idx) => (
                    <div
                      key={label}
                      className={`border px-4 py-3 font-mono-tech text-xs ${
                        idx <= stepIdx
                          ? 'border-[#C8FF00]/40 bg-[#FFFFFF]/10 text-[#FFFFFF]'
                          : 'border-[#FFFFFF]/10 text-[#FFFFFF]/35'
                      }`}
                    >
                      {label}
                    </div>
                  ))}
                </div>
              </div>
            ) : !result ? (
              <div className="flex h-full min-h-[320px] flex-col justify-center border border-dashed border-[#0C0C0D]/20 bg-[#FFFFFF] p-10">
                <span className="font-mono-tech text-[10px] font-bold uppercase tracking-widest text-[#3A5200]">
                  {lang === 'en' ? 'AWAITING BRIEFING' : 'AGUARDANDO BRIEFING'}
                </span>
                <h2 className="font-editorial mt-2 text-3xl text-[#0C0C0D]">
                  {lang === 'en'
                    ? 'Describe your needs beside to receive your dossier.'
                    : 'Descreva sua necessidade ao lado para receber o dossiê.'}
                </h2>
                <p className="mt-2 max-w-md text-xs leading-relaxed text-[#636369]">
                  {lang === 'en'
                    ? 'The synthesis will present ideal pairs from the real catalog, their 0–100 lab scores, and glossary technologies.'
                    : 'A síntese apresentará os pares ideais do catálogo real, suas notas 0–100 e as tecnologias consultadas no glossário.'}
                </p>
              </div>
            ) : (
              <div className="space-y-8">
                {/* Síntese */}
                <section className="bg-[#0C0C0D] p-6 text-[#FFFFFF] sm:p-8">
                  <div className="font-mono-tech text-[10px] font-bold uppercase tracking-[0.2em] text-[#C8FF00]">
                    {lang === 'en' ? 'TECHNICAL ASSESSMENT' : 'PARECER TÉCNICO'}
                  </div>
                  <p className="mt-3 whitespace-pre-line text-sm leading-relaxed text-[#FFFFFF]/88">
                    {result.answer}
                  </p>
                </section>

                {/* Modelos recomendados ou Qualificação */}
                {result.is_qualification && Array.isArray(result.qualification_questions) && result.qualification_questions.length > 0 ? (
                  <section className="border border-[#0C0C0D]/15 bg-[#FFFFFF] p-6">
                    <div className="font-mono-tech text-[10px] font-bold uppercase tracking-[0.2em] text-[#3A5200]">
                      {lang === 'en' ? 'QUICK QUALIFICATION' : 'QUALIFICAÇÃO RÁPIDA'}
                    </div>
                    <ul className="mt-3 list-disc space-y-2 pl-5 text-sm text-[#0C0C0D]">
                      {result.qualification_questions.map((q) => (
                        <li key={q}>{q}</li>
                      ))}
                    </ul>
                    <div className="mt-5 flex flex-wrap items-center gap-3">
                      <span className="text-xs text-[#636369]">
                        {lang === 'en'
                          ? 'Answer in the field beside and submit, or:'
                          : 'Responda no campo ao lado e envie, ou:'}
                      </span>
                      <button
                        type="button"
                        onClick={() => executeRecommendation(lastPrompt || message, { skipQualification: true })}
                        className="pressable border border-[#0C0C0D] bg-[#C8FF00] px-4 py-2 font-mono-tech text-xs font-bold uppercase text-[#0C0C0D] hover:bg-[#B8EC00]"
                      >
                        {lang === 'en' ? 'Recommend directly →' : 'Recomendar direto →'}
                      </button>
                    </div>
                  </section>
                ) : Array.isArray(result.recommendations) && result.recommendations.length > 0 ? (
                  <section className="space-y-4">
                    <h2 className="font-mono-tech text-xs font-bold uppercase tracking-[0.18em] text-[#0C0C0D]">
                      {t('chat.recommendedModels')} ({result.recommendations.length})
                    </h2>
                    {result.recommendations.map(({ sneaker, adherence_pct: adherencePct, justification, sources }, idx) => {
                      const isSelected = compareIds.includes(sneaker.id)
                      const comparable = hasComparableMetrics(sneaker)
                      const delay = STAGGER_DELAYS[Math.min(idx, STAGGER_DELAYS.length - 1)]

                      return (
                        <motion.article
                          key={sneaker.id}
                          initial={
                            shouldReduceMotion
                              ? { opacity: 1 }
                              : { opacity: 0, transform: 'translateY(8px)' }
                          }
                          animate={{ opacity: 1, transform: 'translateY(0px)' }}
                          transition={{ duration: 0.22, delay, ease: [0.23, 1, 0.32, 1] }}
                          className="border border-[#0C0C0D]/12 bg-[#FFFFFF] p-6"
                        >
                          <div className="flex flex-col gap-4 sm:flex-row sm:items-start">
                            <div className="aspect-[16/10] w-full shrink-0 overflow-hidden border border-[#0C0C0D]/12 bg-[#141417] sm:w-44">
                              <SneakerImage sneaker={sneaker} alt={sneaker.name} />
                            </div>
                            <div className="min-w-0 flex-1">
                              <div className="flex flex-wrap items-start justify-between gap-3">
                                <div>
                                  <div className="font-mono-tech text-[10px] font-bold uppercase tracking-widest text-[#3A5200]">
                                    {sneaker.brand} · {sneaker.category}
                                  </div>
                                  <h3 className="font-display mt-1 text-3xl font-extrabold uppercase text-[#0C0C0D]">
                                    {sneaker.name}
                                  </h3>
                                </div>
                                <div className="flex flex-wrap items-center gap-2">
                                  {typeof adherencePct === 'number' && adherencePct > 0 && (
                                    <span className="bg-[#C8FF00] px-2.5 py-1 font-mono-tech text-xs font-extrabold text-[#0C0C0D]">
                                      {lang === 'en' ? `Match: ${adherencePct}%` : `Aderência: ${adherencePct}%`}
                                    </span>
                                  )}
                                  <span className="bg-[#0C0C0D] px-3 py-1 font-mono-tech text-xs font-bold text-[#C8FF00]">
                                    {formatPrice(sneaker, lang)}
                                  </span>
                                </div>
                              </div>

                              <p className="mt-3 text-xs leading-relaxed text-[#636369]">
                                {justification}
                              </p>
                            </div>
                          </div>

                          {Array.isArray(sources) && sources.length > 0 && (
                            <div className="mt-3 flex flex-wrap items-center gap-1.5">
                              <span className="font-mono-tech text-[10px] uppercase text-[#636369]">
                                {lang === 'en' ? 'Sources:' : 'Fontes:'}
                              </span>
                              {sources.map((src) => (
                                <a
                                  key={src.url}
                                  href={src.url}
                                  target="_blank"
                                  rel="noreferrer"
                                  className="border border-[#0C0C0D]/15 bg-[#F4F4F0] px-2 py-0.5 font-mono-tech text-[10px] text-[#0C0C0D] hover:border-[#0C0C0D] hover:bg-[#C8FF00]"
                                >
                                  {src.title || src.url} ↗
                                </a>
                              ))}
                            </div>
                          )}

                          {sneaker.ratings && (
                            <div className="mt-4 grid grid-cols-5 gap-px bg-[#0C0C0D]/10 ring-1 ring-[#0C0C0D]/10">
                              {ratingMetrics.map((m) => (
                                <div key={m.key} className="bg-[#F4F4F0] p-2 text-center">
                                  <div className="font-mono-tech text-[9px] text-[#636369]">
                                    {m.short}
                                  </div>
                                  <div className="font-mono-tech text-xs font-bold text-[#0C0C0D]">
                                    {sneaker.ratings[m.key] ?? '—'}
                                  </div>
                                </div>
                              ))}
                            </div>
                          )}

                          <div className="mt-4 flex flex-wrap gap-2">
                            <button
                              type="button"
                              onClick={() =>
                                onInspectSneaker
                                  ? onInspectSneaker(sneaker)
                                  : onNavigate(`/sneakers/${sneaker.id}`)
                              }
                              className="pressable bg-[#0C0C0D] px-4 py-2.5 font-mono-tech text-xs font-bold uppercase text-[#FFFFFF] hover:bg-[#222226]"
                            >
                              {t('card.inspect')} ↗
                            </button>
                            {comparable && (
                              <button
                                type="button"
                                aria-pressed={isSelected}
                                onClick={() => onToggleCompare(sneaker)}
                                className={`pressable px-4 py-2.5 font-mono-tech text-xs font-bold uppercase ${
                                  isSelected
                                    ? 'bg-[#C8FF00] text-[#0C0C0D]'
                                    : 'border border-[#0C0C0D]/20 bg-[#FFFFFF] text-[#0C0C0D]'
                                }`}
                              >
                                {isSelected ? `✓ ${t('card.compareActive')}` : `+ ${t('card.compareAdd')}`}
                              </button>
                            )}
                          </div>
                        </motion.article>
                      )
                    })}
                  </section>
                ) : (
                  <section className="border border-dashed border-[#0C0C0D]/20 bg-[#FFFFFF] p-6">
                    <div className="font-mono-tech text-[10px] font-bold uppercase tracking-widest text-[#3A5200]">
                      {lang === 'en' ? 'NO MATCHING MODELS' : 'NENHUM MODELO COMPATÍVEL'}
                    </div>
                    <p className="mt-2 text-xs leading-relaxed text-[#636369]">
                      {lang === 'en'
                        ? 'No validated sneakers matched the current filters or guardrails. Try relaxing category, brand, or price ceiling.'
                        : 'Nenhum tênis validado correspondeu aos filtros ou guardrails informados. Tente ampliar categoria, marca ou teto de preço.'}
                    </p>
                  </section>
                )}

                {/* Feedback Útil / Não útil */}
                {result.turn_id && (
                  <section className="flex flex-wrap items-center justify-between gap-3 border border-[#0C0C0D]/12 bg-[#FFFFFF] px-5 py-3.5">
                    <span className="font-mono-tech text-xs text-[#636369]">
                      {lang === 'en' ? 'Was this response helpful?' : 'Esta resposta foi útil?'}
                    </span>
                    <div className="flex items-center gap-2">
                      <button
                        type="button"
                        disabled={submittingFeedback}
                        onClick={() => handleFeedback('useful')}
                        aria-pressed={feedbackByTurn[result.turn_id] === 'useful'}
                        className={`pressable border px-3.5 py-1.5 font-mono-tech text-xs font-bold uppercase ${
                          feedbackByTurn[result.turn_id] === 'useful'
                            ? 'border-[#0C0C0D] bg-[#C8FF00] text-[#0C0C0D]'
                            : 'border-[#0C0C0D]/20 bg-[#F4F4F0] text-[#0C0C0D] hover:border-[#0C0C0D]'
                        }`}
                      >
                        {lang === 'en' ? 'Helpful' : 'Útil'}
                      </button>
                      <button
                        type="button"
                        disabled={submittingFeedback}
                        onClick={() => handleFeedback('not_useful')}
                        aria-pressed={feedbackByTurn[result.turn_id] === 'not_useful'}
                        className={`pressable border px-3.5 py-1.5 font-mono-tech text-xs font-bold uppercase ${
                          feedbackByTurn[result.turn_id] === 'not_useful'
                            ? 'border-red-700 bg-red-600 text-[#FFFFFF]'
                            : 'border-[#0C0C0D]/20 bg-[#F4F4F0] text-[#0C0C0D] hover:border-[#0C0C0D]'
                        }`}
                      >
                        {lang === 'en' ? 'Not helpful' : 'Não útil'}
                      </button>
                    </div>
                  </section>
                )}

                {/* Glossário */}
                {Array.isArray(result.glossary_technologies) &&
                  result.glossary_technologies.length > 0 && (
                    <section className="border border-[#0C0C0D]/12 bg-[#FFFFFF] p-6">
                      <h2 className="font-mono-tech text-xs font-bold uppercase tracking-[0.18em] text-[#0C0C0D]">
                        {lang === 'en'
                          ? 'REFERENCED ENGINEERING GLOSSARY'
                          : 'GLOSSÁRIO DE ENGENHARIA CITADO'}
                      </h2>
                      <div className="mt-4 grid gap-px bg-[#0C0C0D]/10 sm:grid-cols-2">
                        {result.glossary_technologies.map((tech) => (
                          <div key={tech.key || tech.name} className="bg-[#F4F4F0] p-4">
                            <div className="font-mono-tech text-[10px] font-bold uppercase text-[#3A5200]">
                              {tech.domain || 'COMPOSTO'}
                            </div>
                            <div className="mt-1 text-sm font-bold text-[#0C0C0D]">{tech.name}</div>
                            <p className="mt-1 text-xs leading-relaxed text-[#636369]">
                              {tech.description}
                            </p>
                          </div>
                        ))}
                      </div>
                    </section>
                  )}
              </div>
            )}
          </div>

          {/* Painel Direito Exclusivo Admin: Raio-X RAG em Tempo Real */}
          {user?.role === 'admin' && (
            <aside
              aria-label="Raio-X RAG"
              className="dark-surface border-t border-[#0C0C0D]/12 bg-[#0C0C0D] p-5 text-[#F4F4F0] lg:col-span-3 lg:border-t-0 lg:border-l lg:border-[#FFFFFF]/12"
            >
              <div className="flex items-center justify-between border-b border-white/12 pb-3">
                <span className="font-mono-tech text-[11px] font-bold uppercase tracking-[0.18em] text-[#C8FF00]">
                  RAIO-X RAG · ADMIN
                </span>
                {result?.rag_diagnostics?.latency && (
                  <span className="bg-[#C8FF00]/15 px-2 py-0.5 font-mono-tech text-[10px] font-bold text-[#C8FF00]">
                    {result.rag_diagnostics.latency.total_ms ?? 0} ms
                  </span>
                )}
              </div>

              {!result?.rag_diagnostics ? (
                <p className="mt-4 font-mono-tech text-xs text-white/55">
                  {lang === 'en'
                    ? 'Run a query to inspect rewritten query, similarity threshold, retrieved chunks, and stage latencies.'
                    : 'Envie uma consulta para inspecionar query reescrita, threshold de similaridade, chunks recuperados e latências por etapa.'}
                </p>
              ) : (
                <div className="mt-4 space-y-4">
                  <div className="border border-white/12 bg-[#141418] p-3">
                    <div className="font-mono-tech text-[10px] uppercase text-white/50">
                      {lang === 'en' ? 'Rewritten Query' : 'Query Reescrita'}
                    </div>
                    <p className="mt-1 text-xs text-[#F4F4F0]">
                      {result.rag_diagnostics.rewritten_query || '—'}
                    </p>
                  </div>

                  <div className="grid grid-cols-2 gap-2">
                    <div className="border border-white/12 bg-[#141418] p-3">
                      <div className="font-mono-tech text-[10px] uppercase text-white/50">
                        Threshold
                      </div>
                      <div className="mt-1 font-mono-tech text-sm font-bold text-[#C8FF00]">
                        {Number(result.rag_diagnostics.similarity_threshold || 0).toFixed(2)}
                      </div>
                    </div>
                    <div className="border border-white/12 bg-[#141418] p-3">
                      <div className="font-mono-tech text-[10px] uppercase text-white/50">
                        {lang === 'en' ? 'Vector / LLM' : 'Vetor / LLM'}
                      </div>
                      <div className="mt-1 font-mono-tech text-xs font-bold text-white">
                        {result.rag_diagnostics.latency?.vector_search_ms ?? 0}ms /{' '}
                        {result.rag_diagnostics.latency?.llm_generation_ms ?? 0}ms
                      </div>
                    </div>
                  </div>

                  <div>
                    <div className="font-mono-tech text-[10px] font-bold uppercase tracking-wider text-white/60">
                      {lang === 'en' ? 'Retrieved Chunks' : 'Chunks Recuperados'} (
                      {Array.isArray(result.rag_diagnostics.chunks)
                        ? result.rag_diagnostics.chunks.length
                        : 0}
                      )
                    </div>
                    <div className="mt-2 max-h-96 space-y-2 overflow-y-auto pr-1">
                      {(result.rag_diagnostics.chunks || []).map((chunk, idx) => (
                        <div
                          key={`${chunk.sneaker_id || idx}-${idx}`}
                          className="border border-white/10 bg-[#141418] p-3"
                        >
                          <div className="flex items-center justify-between gap-2">
                            <span className="truncate text-xs font-bold text-white">
                              {chunk.sneaker_name || chunk.sneaker_id}
                            </span>
                            <span className="shrink-0 bg-[#C8FF00] px-1.5 py-0.5 font-mono-tech text-[10px] font-extrabold text-[#0C0C0D]">
                              {Math.round((chunk.similarity_score || 0) * 100)}%
                            </span>
                          </div>
                          {chunk.excerpt && (
                            <p className="mt-1.5 text-[11px] leading-relaxed text-white/65">
                              {chunk.excerpt}
                            </p>
                          )}
                        </div>
                      ))}
                    </div>
                  </div>
                </div>
              )}
            </aside>
          )}
        </div>
      )}
    </div>
  )
}
