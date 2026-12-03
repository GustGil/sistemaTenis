import { useEffect, useState } from 'react'
import { getSneakerById } from '../api/client'
import { RadarChart } from '../components/RadarChart'
import { RatingMeter } from '../components/RatingMeter'
import { SneakerImage } from '../components/SneakerImage'
import { useI18n } from '../i18n/useI18n.js'
import {
  computeAverageRating,
  formatMillimeters,
  formatPrice,
  getRatingMetrics,
  hasComparableMetrics,
} from '../utils/format'

const MODALITY_LABELS = {
  road_running: 'Corrida de Rua',
  trail_running: 'Trail Running',
  basketball: 'Basquete',
  training_gym: 'Treino / Academia',
  tennis_court: 'Tênis / Quadra',
  volleyball: 'Vôlei',
  casual_daily: 'Casual / Uso Diário',
}

export function SneakerDetailPage({
  sneakerId,
  compareIds,
  onToggleCompare,
  onNavigate,
}) {
  const { lang, t } = useI18n()
  const ratingMetrics = getRatingMetrics(lang)
  const [sneaker, setSneaker] = useState(null)
  const [loading, setLoading] = useState(true)
  const [error, setError] = useState('')
  const [activeMetricKey, setActiveMetricKey] = useState(null)

  useEffect(() => {
    let active = true
    setLoading(true)
    setError('')
    getSneakerById(sneakerId)
      .then((data) => {
        if (active) setSneaker(data)
      })
      .catch((err) => {
        if (active) setError(err.message || 'Não foi possível carregar este tênis')
      })
      .finally(() => {
        if (active) setLoading(false)
      })
    return () => {
      active = false
    }
  }, [sneakerId])

  if (loading) {
    return (
      <div className="min-h-screen bg-[#F4F4F0]">
        <div className="h-64 animate-pulse bg-[#0C0C0D]" />
        <div className="h-96 animate-pulse bg-[#FFFFFF]" />
      </div>
    )
  }

  if (error || !sneaker) {
    return (
      <div className="mx-auto max-w-4xl px-6 py-16">
        <div role="alert" className="border border-red-300 bg-red-50 p-8 text-red-950">
          <p className="font-mono-tech text-xs font-bold uppercase text-red-700">
            {lang === 'en' ? 'ERROR' : 'ERRO'}
          </p>
          <h1 className="font-editorial mt-2 text-3xl text-[#0C0C0D]">
            {error || t('detail.notFoundTitle')}
          </h1>
          <button
            type="button"
            onClick={() => onNavigate('/sneakers')}
            className="pressable mt-6 bg-[#0C0C0D] px-5 py-3 font-mono-tech text-xs font-bold uppercase text-[#C8FF00]"
          >
            ← {t('detail.backToCatalog')}
          </button>
        </div>
      </div>
    )
  }

  const avg = computeAverageRating(sneaker.ratings)
  const comparable = hasComparableMetrics(sneaker)
  const isSelected = compareIds.includes(sneaker.id)
  const dims = sneaker.dimensions || {}
  const specs = sneaker.technical_specs || {}
  const mats = specs.materials_by_part || {}

  return (
    <div className="min-h-screen bg-[#F4F4F0] pb-28">
      {/* Masthead Carbon Full-Bleed */}
      <section className="dark-surface bg-[#0C0C0D] px-4 py-10 text-[#FFFFFF] sm:px-8 lg:px-12 lg:py-14">
        <div className="flex flex-wrap items-center justify-between gap-3 border-b border-[#FFFFFF]/12 pb-6">
          <button
            type="button"
            onClick={() => onNavigate('/sneakers')}
            className="pressable font-mono-tech text-xs font-bold uppercase tracking-widest text-[#FFFFFF]/70 hover:text-[#C8FF00]"
          >
            ← {t('detail.backToCatalog')}
          </button>

          <div className="flex flex-wrap items-center gap-2.5">
            {comparable && (
              <button
                type="button"
                aria-pressed={isSelected}
                onClick={() => onToggleCompare(sneaker)}
                className={`pressable px-5 py-2.5 font-mono-tech text-xs font-extrabold uppercase tracking-wider ${
                  isSelected
                    ? 'bg-[#C8FF00] text-[#0C0C0D]'
                    : 'bg-[#FFFFFF] text-[#0C0C0D] hover:bg-[#C8FF00]'
                }`}
              >
                {isSelected ? `✓ ${t('detail.inArena')}` : `+ ${t('detail.sendToArena')}`}
              </button>
            )}
            {sneaker.url && (
              <a
                href={sneaker.url}
                target="_blank"
                rel="noreferrer"
                className="pressable border border-[#FFFFFF]/25 px-4 py-2.5 font-mono-tech text-xs font-bold uppercase tracking-wider text-[#FFFFFF] hover:border-[#C8FF00] hover:text-[#C8FF00]"
              >
                {t('detail.originalSource')} ↗
              </a>
            )}
          </div>
        </div>

        <div className="mt-8 grid items-end gap-8 lg:grid-cols-12">
          <div className="lg:col-span-8">
            <div className="flex items-center gap-2 font-mono-tech text-xs font-bold uppercase tracking-[0.18em] text-[#C8FF00]">
              <span>{sneaker.brand || 'LAB SPEC'}</span>
              <span className="text-[#FFFFFF]/30">/</span>
              <span className="text-[#FFFFFF]/70">{sneaker.category || 'SPORT'}</span>
            </div>

            <h1 className="font-display mt-3 text-5xl font-black uppercase leading-[0.88] text-[#FFFFFF] sm:text-7xl">
              {sneaker.name}
            </h1>

            {Array.isArray(sneaker.modalities) && sneaker.modalities.length > 0 && (
              <div className="mt-4 flex flex-wrap gap-2">
                {sneaker.modalities.map((mod) => (
                  <button
                    key={mod}
                    type="button"
                    onClick={() => onNavigate(`/sneakers?modality=${encodeURIComponent(mod)}`)}
                    className="pressable border border-[#C8FF00]/40 bg-[#C8FF00]/10 px-3 py-1 font-mono-tech text-[11px] font-bold uppercase tracking-wider text-[#C8FF00] hover:bg-[#C8FF00] hover:text-[#0C0C0D]"
                  >
                    {MODALITY_LABELS[mod] || mod}
                  </button>
                ))}
              </div>
            )}
          </div>

          <div className="flex flex-wrap items-end justify-between gap-6 lg:col-span-4 lg:flex-col lg:items-end">
            <div className="aspect-[16/10] w-full max-w-[280px] overflow-hidden border border-[#FFFFFF]/15 bg-[#141417]">
              <SneakerImage
                sneaker={sneaker}
                alt={sneaker.name}
                loading="eager"
                className="h-full w-full object-cover"
              />
            </div>

            <div className="flex flex-wrap items-end gap-8">
              <div>
                <div className="font-mono-tech text-[10px] uppercase tracking-widest text-[#FFFFFF]/50">
                  {t('drawer.referencePrice')}
                </div>
                <div className="mt-1 font-mono-tech text-2xl font-bold text-[#FFFFFF]">
                  {formatPrice(sneaker, lang)}
                </div>
              </div>

              {avg !== null && comparable && (
                <div>
                  <div className="font-mono-tech text-[10px] uppercase tracking-widest text-[#FFFFFF]/50">
                    {t('drawer.overallIndex')}
                  </div>
                  <div className="font-display text-6xl font-black leading-none text-[#C8FF00]">
                    {avg}
                  </div>
                </div>
              )}
            </div>
          </div>
        </div>
      </section>

      {/* Ficha Editorial & Tênis ideal para... */}
      {(sneaker.editorial_description || sneaker.ideal_for) && (
        <section className="grid gap-px border-b border-[#0C0C0D]/12 bg-[#0C0C0D]/12 lg:grid-cols-12">
          <div className="bg-[#FFFFFF] p-6 sm:p-10 lg:col-span-7">
            <h2 className="font-mono-tech text-xs font-bold uppercase tracking-[0.18em] text-[#0C0C0D]">
              {lang === 'en' ? 'EDITORIAL OVERVIEW' : 'ANÁLISE EDITORIAL'}
            </h2>
            <p className="mt-4 text-sm leading-relaxed text-[#1E1E22] sm:text-base">
              {sneaker.editorial_description || '—'}
            </p>
          </div>
          <div className="bg-[#F4F4F0] p-6 sm:p-10 lg:col-span-5">
            <h2 className="font-mono-tech text-xs font-bold uppercase tracking-[0.18em] text-[#3A5200]">
              {lang === 'en' ? 'IDEAL FOR...' : 'TÊNIS IDEAL PARA...'}
            </h2>
            <p className="mt-4 text-sm font-medium leading-relaxed text-[#0C0C0D] sm:text-base">
              {sneaker.ideal_for || '—'}
            </p>
          </div>
        </section>
      )}

      {/* Grade Arquitetônica de Especificações */}
      <section className="grid gap-px border-b border-[#0C0C0D]/12 bg-[#0C0C0D]/12 lg:grid-cols-12">
        {/* Coluna Esquerda: Barras Interativas */}
        <div className="bg-[#FFFFFF] p-6 sm:p-10 lg:col-span-6">
          <div className="flex items-center justify-between border-b border-[#0C0C0D]/10 pb-3">
            <h2 className="font-mono-tech text-xs font-bold uppercase tracking-[0.18em] text-[#0C0C0D]">
              {lang === 'en' ? 'TELEMETRY 0–100' : 'TELEMETRIA 0–100'}
            </h2>
            <span className="font-mono-tech text-[10px] text-[#636369]">
              {lang === 'en' ? 'Synced with radar' : 'Sincronizado com o radar'}
            </span>
          </div>

          <div className="mt-6 space-y-4">
            {ratingMetrics.map((m) => (
              <RatingMeter
                key={m.key}
                label={m.label}
                value={sneaker.ratings?.[m.key]}
                isHighlighted={activeMetricKey === m.key}
                onPointerEnter={() => setActiveMetricKey(m.key)}
                onPointerLeave={() => setActiveMetricKey(null)}
              />
            ))}
          </div>

          <div className="mt-10 border-t border-[#0C0C0D]/10 pt-6">
            <h3 className="font-mono-tech text-xs font-bold uppercase tracking-[0.18em] text-[#0C0C0D]">
              {lang === 'en' ? 'APPLIED ENGINEERING' : 'ENGENHARIA APLICADA'}
            </h3>
            <div className="mt-4 grid gap-px bg-[#0C0C0D]/10 sm:grid-cols-2">
              <div className="bg-[#F4F4F0] p-4">
                <div className="font-mono-tech text-[10px] uppercase text-[#636369]">
                  {lang === 'en' ? 'Cushioning / Compound' : 'Amortecimento / Composto'}
                </div>
                <div className="mt-1 text-sm font-bold text-[#0C0C0D]">
                  {specs.cushioning_technology || '—'}
                </div>
              </div>
              <div className="bg-[#F4F4F0] p-4">
                <div className="font-mono-tech text-[10px] uppercase text-[#636369]">
                  {lang === 'en' ? 'Outsole Geometry' : 'Geometria do Solado'}
                </div>
                <div className="mt-1 text-sm font-bold text-[#0C0C0D]">
                  {specs.outsole_pattern || '—'}
                </div>
              </div>
            </div>
          </div>
        </div>

        {/* Coluna Direita: Radar Interativo Carbon */}
        <div className="flex flex-col justify-between bg-[#141417] p-6 text-[#FFFFFF] sm:p-10 lg:col-span-6">
          <div className="flex items-center justify-between border-b border-[#FFFFFF]/10 pb-3">
            <h2 className="font-mono-tech text-xs font-bold uppercase tracking-[0.18em] text-[#C8FF00]">
              {lang === 'en' ? 'BIOMECHANICAL BALANCE RADAR' : 'RADAR DE EQUILÍBRIO BIOMECÂNICO'}
            </h2>
            <span className="font-mono-tech text-[10px] text-[#FFFFFF]/50">REF. 70 PTS</span>
          </div>

          <div className="my-auto py-8">
            <RadarChart
              ratings={sneaker.ratings}
              theme="dark"
              size={350}
              activeMetricKey={activeMetricKey}
              onHoverMetric={setActiveMetricKey}
            />
          </div>

          <div className="border-t border-[#FFFFFF]/10 pt-3 font-mono-tech text-[11px] text-[#FFFFFF]/65">
            {activeMetricKey
              ? `${lang === 'en' ? 'ACTIVE AXIS' : 'EIXO ATIVO'}: ${ratingMetrics.find((m) => m.key === activeMetricKey)?.label?.toUpperCase()}`
              : lang === 'en'
                ? 'HOVER VERTICES TO INSPECT'
                : 'PASSE O CURSOR NOS VÉRTICES PARA INSPECIONAR'}
          </div>
        </div>
      </section>

      {/* Dimensões & Materiais */}
      <section className="grid gap-px border-b border-[#0C0C0D]/12 bg-[#0C0C0D]/12 md:grid-cols-2">
        <div className="bg-[#FFFFFF] p-6 sm:p-10">
          <h2 className="font-mono-tech text-xs font-bold uppercase tracking-[0.18em] text-[#0C0C0D]">
            {lang === 'en' ? 'DIMENSIONS IN MILLIMETERS' : 'DIMENSÕES EM MILÍMETROS'}
          </h2>
          <dl className="mt-5 grid grid-cols-2 gap-px bg-[#0C0C0D]/10">
            <div className="bg-[#F4F4F0] p-4">
              <dt className="font-mono-tech text-[10px] uppercase text-[#636369]">
                {lang === 'en' ? 'Length' : 'Comprimento'}
              </dt>
              <dd className="mt-1 font-mono-tech text-base font-bold text-[#0C0C0D]">
                {formatMillimeters(dims.length_mm)}
              </dd>
            </div>
            <div className="bg-[#F4F4F0] p-4">
              <dt className="font-mono-tech text-[10px] uppercase text-[#636369]">
                {lang === 'en' ? 'Width' : 'Largura'}
              </dt>
              <dd className="mt-1 font-mono-tech text-base font-bold text-[#0C0C0D]">
                {formatMillimeters(dims.width_mm)}
              </dd>
            </div>
            <div className="bg-[#F4F4F0] p-4">
              <dt className="font-mono-tech text-[10px] uppercase text-[#636369]">
                {lang === 'en' ? 'Total Height' : 'Altura Total'}
              </dt>
              <dd className="mt-1 font-mono-tech text-base font-bold text-[#0C0C0D]">
                {formatMillimeters(dims.height_mm)}
              </dd>
            </div>
            <div className="bg-[#F4F4F0] p-4">
              <dt className="font-mono-tech text-[10px] uppercase text-[#636369]">
                {lang === 'en' ? 'Foam Stack' : 'Altura da Espuma'}
              </dt>
              <dd className="mt-1 font-mono-tech text-base font-bold text-[#0C0C0D]">
                {formatMillimeters(dims.foam_height_mm)}
              </dd>
            </div>
          </dl>
        </div>

        <div className="bg-[#FFFFFF] p-6 sm:p-10">
          <h2 className="font-mono-tech text-xs font-bold uppercase tracking-[0.18em] text-[#0C0C0D]">
            {lang === 'en' ? 'MATERIAL BREAKDOWN' : 'COMPOSIÇÃO POR PARTE'}
          </h2>
          <dl className="mt-5 divide-y divide-[#0C0C0D]/10 text-sm">
            <div className="flex justify-between gap-4 py-3">
              <dt className="font-mono-tech text-xs uppercase text-[#636369]">
                {lang === 'en' ? 'Upper' : 'Cabedal'}
              </dt>
              <dd className="text-right font-semibold text-[#0C0C0D]">{mats.upper || '—'}</dd>
            </div>
            <div className="flex justify-between gap-4 py-3">
              <dt className="font-mono-tech text-xs uppercase text-[#636369]">
                {lang === 'en' ? 'Midsole' : 'Entressola'}
              </dt>
              <dd className="text-right font-semibold text-[#0C0C0D]">{mats.midsole || '—'}</dd>
            </div>
            <div className="flex justify-between gap-4 py-3">
              <dt className="font-mono-tech text-xs uppercase text-[#636369]">
                {lang === 'en' ? 'Outsole' : 'Solado'}
              </dt>
              <dd className="text-right font-semibold text-[#0C0C0D]">{mats.outsole || '—'}</dd>
            </div>
            <div className="flex justify-between gap-4 py-3">
              <dt className="font-mono-tech text-xs uppercase text-[#636369]">
                {lang === 'en' ? 'Lining' : 'Forro'}
              </dt>
              <dd className="text-right font-semibold text-[#0C0C0D]">{mats.lining || '—'}</dd>
            </div>
          </dl>
        </div>
      </section>

      {/* Atletas que usam este modelo */}
      <section className="border-b border-[#0C0C0D]/12 bg-[#FFFFFF] px-6 py-10 sm:px-10">
        <div className="flex flex-wrap items-center justify-between gap-2 border-b border-[#0C0C0D]/10 pb-3">
          <h2 className="font-mono-tech text-xs font-bold uppercase tracking-[0.18em] text-[#0C0C0D]">
            {lang === 'en' ? 'ATHLETES WHO WEAR THIS MODEL' : 'ATLETAS QUE USAM ESTE MODELO'}
          </h2>
          <span className="font-mono-tech text-[10px] text-[#636369]">
            {Array.isArray(sneaker.athletes) ? sneaker.athletes.length : 0}{' '}
            {lang === 'en' ? 'PROFILES' : 'PERFIS'}
          </span>
        </div>

        {Array.isArray(sneaker.athletes) && sneaker.athletes.length > 0 ? (
          <div className="mt-6 grid gap-4 sm:grid-cols-2 lg:grid-cols-3">
            {sneaker.athletes.map((athlete, idx) => {
              const initials = String(athlete.name || '?')
                .split(' ')
                .slice(0, 2)
                .map((p) => p[0])
                .join('')
                .toUpperCase()
              return (
                <article
                  key={`${athlete.name}-${idx}`}
                  className="flex items-start gap-4 border border-[#0C0C0D]/12 bg-[#F4F4F0] p-4"
                >
                  {athlete.image_url ? (
                    <img
                      src={athlete.image_url}
                      alt={athlete.name}
                      onError={(e) => {
                        e.currentTarget.style.display = 'none'
                      }}
                      className="h-14 w-14 shrink-0 border border-[#0C0C0D]/15 object-cover"
                    />
                  ) : (
                    <div className="flex h-14 w-14 shrink-0 items-center justify-center bg-[#0C0C0D] font-mono-tech text-sm font-bold text-[#C8FF00]">
                      {initials}
                    </div>
                  )}
                  <div className="min-w-0">
                    <h3 className="text-sm font-bold text-[#0C0C0D]">{athlete.name}</h3>
                    {athlete.sport && (
                      <p className="font-mono-tech text-[11px] uppercase tracking-wider text-[#3A5200]">
                        {athlete.sport}
                      </p>
                    )}
                    {athlete.note && (
                      <p className="mt-1.5 text-xs leading-relaxed text-[#636369]">
                        {athlete.note}
                      </p>
                    )}
                  </div>
                </article>
              )
            })}
          </div>
        ) : (
          <p className="mt-4 text-sm text-[#636369]">
            {lang === 'en'
              ? 'No verified athlete profiles linked to this model yet.'
              : 'Nenhum perfil de atleta verificado vinculado a este modelo até o momento.'}
          </p>
        )}
      </section>
    </div>
  )
}
