import { useRef } from 'react'
import { useI18n } from '../i18n/useI18n.js'
import {
  computeAverageRating,
  formatPrice,
  getRatingMetrics,
  hasComparableMetrics,
} from '../utils/format'

function StudioTelemetryCrest({ ratings, metrics }) {
  // Gera uma curva de perfil biomecânico única para cada modelo (5 colunas + polígono)
  const w = 220
  const h = 92
  const padX = 24
  const usableW = w - padX * 2
  const step = usableW / (metrics.length - 1)

  const points = metrics.map((m, i) => {
    const raw = typeof ratings?.[m.key] === 'number' ? ratings[m.key] : 0
    const clamped = Math.max(8, Math.min(100, raw))
    const x = padX + i * step
    const y = h - 14 - (clamped / 100) * (h - 28)
    return { x, y, val: raw, short: m.short, key: m.key }
  })

  const areaPath = [
    `M ${points[0].x} ${h - 14}`,
    ...points.map((p) => `L ${p.x.toFixed(1)} ${p.y.toFixed(1)}`),
    `L ${points[points.length - 1].x} ${h - 14}`,
    'Z',
  ].join(' ')

  const linePts = points.map((p) => `${p.x.toFixed(1)},${p.y.toFixed(1)}`).join(' ')

  return (
    <svg
      viewBox={`0 0 ${w} ${h}`}
      className="h-full w-full max-w-[250px]"
      aria-hidden="true"
    >
      <line x1={padX} y1={h - 14} x2={w - padX} y2={h - 14} stroke="rgba(12,12,13,0.16)" strokeWidth="1" />
      <line x1={padX} y1={24} x2={w - padX} y2={24} stroke="rgba(12,12,13,0.08)" strokeDasharray="3 3" strokeWidth="1" />
      <path d={areaPath} fill="#C8FF00" fillOpacity="0.48" />
      <polyline
        points={linePts}
        fill="none"
        stroke="#0C0C0D"
        strokeWidth="2"
        strokeLinejoin="round"
        strokeLinecap="round"
      />
      {points.map((p) => (
        <g key={p.key}>
          <circle cx={p.x} cy={p.y} r="3.2" fill="#0C0C0D" />
          <text
            x={p.x}
            y={h - 2}
            textAnchor="middle"
            className="font-mono-tech fill-[#636369] text-[8px] uppercase"
          >
            {p.short}
          </text>
        </g>
      ))}
    </svg>
  )
}

export function SneakerCard({
  sneaker,
  isSelected,
  onToggleCompare,
  onInspect,
  onOpenDetail,
  matchScore,
}) {
  const { lang, t } = useI18n()
  const metrics = getRatingMetrics(lang)
  const avg = computeAverageRating(sneaker.ratings)
  const comparable = hasComparableMetrics(sneaker)
  const glowRef = useRef(null)

  const handlePointerMove = (e) => {
    if (!glowRef.current) return
    const rect = e.currentTarget.getBoundingClientRect()
    const x = e.clientX - rect.left
    const y = e.clientY - rect.top
    glowRef.current.style.opacity = '1'
    glowRef.current.style.background = `radial-gradient(320px circle at ${x}px ${y}px, rgba(200, 255, 0, 0.22), transparent 72%)`
  }

  const handlePointerLeave = () => {
    if (!glowRef.current) return
    glowRef.current.style.opacity = '0'
  }

  const handlePrimaryOpen = () => {
    if (onInspect) {
      onInspect(sneaker)
    } else {
      onOpenDetail?.(sneaker.id)
    }
  }

  return (
    <article
      onPointerMove={handlePointerMove}
      onPointerLeave={handlePointerLeave}
      className="group relative flex flex-col justify-between bg-[#FFFFFF] p-5 transition-colors duration-200 hover:bg-[#FAFAFA]"
    >
      <div
        ref={glowRef}
        aria-hidden="true"
        className="pointer-events-none absolute inset-0 opacity-0"
        style={{ transition: 'opacity 180ms ease' }}
      />

      <div className="relative z-10">
        {/* Topo de Estúdio estilo Nike Wall */}
        <div className="relative flex aspect-[16/10] w-full flex-col justify-between overflow-hidden bg-[#F4F4F0] p-3.5">
          <div className="flex items-center justify-between gap-2">
            <span className="font-mono-tech text-[10px] font-bold uppercase tracking-[0.16em] text-[#0C0C0D]">
              {sneaker.brand || 'LAB SPEC'}
            </span>
            {typeof matchScore === 'number' ? (
              <span className="bg-[#C8FF00] px-2 py-0.5 font-mono-tech text-[10px] font-bold text-[#0C0C0D]">
                {matchScore}% MATCH
              </span>
            ) : (
              <span className="font-mono-tech text-[10px] uppercase tracking-wider text-[#636369]">
                {sneaker.category || 'SPORT'}
              </span>
            )}
          </div>

          {/* Assinatura gráfica central */}
          <div className="my-auto flex items-center justify-center py-1">
            {comparable ? (
              <StudioTelemetryCrest ratings={sneaker.ratings} metrics={metrics} />
            ) : (
              <span className="font-mono-tech text-[10px] uppercase tracking-widest text-[#636369]">
                {lang === 'en' ? 'Telemetry Extraction Pending' : 'Extração de Telemetria Pendente'}
              </span>
            )}
          </div>

          {/* Marca d'água monumental do índice */}
          {avg !== null && comparable && (
            <span
              aria-hidden="true"
              className="pointer-events-none absolute right-3 bottom-1 font-display text-6xl font-black leading-none text-[#0C0C0D]/[0.07]"
            >
              {avg}
            </span>
          )}
        </div>

        {/* Informações editoriais */}
        <div className="mt-4">
          <div className="flex items-start justify-between gap-3">
            <h3 className="font-display text-2xl font-bold uppercase leading-[0.95] tracking-tight text-[#0C0C0D]">
              {sneaker.name}
            </h3>
            {avg !== null && comparable && (
              <span className="shrink-0 bg-[#0C0C0D] px-2 py-1 font-mono-tech text-xs font-bold text-[#C8FF00]">
                {avg}
              </span>
            )}
          </div>

          <div className="mt-2 flex items-center justify-between gap-2">
            <span className="font-mono-tech text-sm font-semibold text-[#0C0C0D]">
              {formatPrice(sneaker, lang)}
            </span>
            {sneaker.technical_specs?.cushioning_technology && (
              <span className="max-w-[55%] truncate font-mono-tech text-[10px] text-[#636369]">
                {sneaker.technical_specs.cushioning_technology}
              </span>
            )}
          </div>
        </div>
      </div>

      {/* Ações diretas */}
      <div className="relative z-10 mt-5 flex items-center gap-2 border-t border-[#0C0C0D]/10 pt-3.5">
        <button
          type="button"
          onClick={handlePrimaryOpen}
          className="pressable inline-flex flex-1 items-center justify-between bg-[#F4F4F0] px-3.5 py-2.5 font-mono-tech text-[11px] font-bold uppercase tracking-wider text-[#0C0C0D] hover:bg-[#0C0C0D] hover:text-[#FFFFFF]"
        >
          <span>{t('card.inspect')}</span>
          <span aria-hidden="true">↗</span>
        </button>

        {comparable && (
          <button
            type="button"
            onClick={() => onToggleCompare(sneaker)}
            aria-pressed={isSelected}
            className={`pressable inline-flex items-center justify-center px-3.5 py-2.5 font-mono-tech text-[11px] font-bold uppercase tracking-wider ${
              isSelected
                ? 'bg-[#C8FF00] text-[#0C0C0D]'
                : 'border border-[#0C0C0D]/20 bg-[#FFFFFF] text-[#0C0C0D] hover:border-[#0C0C0D]'
            }`}
          >
            {isSelected ? `✓ ${t('card.compareActive')}` : `+ ${t('card.compareAdd')}`}
          </button>
        )}
      </div>
    </article>
  )
}
