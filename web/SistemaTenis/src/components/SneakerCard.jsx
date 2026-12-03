import { useRef } from 'react'
import { useI18n } from '../i18n/useI18n.js'
import {
  computeAverageRating,
  formatPrice,
  hasComparableMetrics,
} from '../utils/format'
import { SneakerImage } from './SneakerImage'

export function SneakerCard({
  sneaker,
  isSelected,
  onToggleCompare,
  onInspect,
  onOpenDetail,
  matchScore,
}) {
  const { lang, t } = useI18n()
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
        {/* Topo de Estúdio com Foto do Tênis */}
        <div className="relative aspect-[16/10] w-full overflow-hidden bg-[#141417]">
          <SneakerImage
            sneaker={sneaker}
            alt={sneaker.name}
            className="h-full w-full object-cover transition-transform duration-300 group-hover:scale-[1.03]"
          />
          <div
            aria-hidden="true"
            className="pointer-events-none absolute inset-0 bg-gradient-to-t from-[#0C0C0D]/55 via-transparent to-[#0C0C0D]/40"
          />

          <div className="absolute inset-x-3 top-3 flex items-center justify-between gap-2">
            <span className="bg-[#0C0C0D]/80 px-2 py-0.5 font-mono-tech text-[10px] font-bold uppercase tracking-[0.16em] text-[#FFFFFF] backdrop-blur-xs">
              {sneaker.brand || 'LAB SPEC'}
            </span>
            {typeof matchScore === 'number' ? (
              <span className="bg-[#C8FF00] px-2 py-0.5 font-mono-tech text-[10px] font-bold text-[#0C0C0D]">
                {matchScore}% MATCH
              </span>
            ) : (
              <span className="bg-[#0C0C0D]/80 px-2 py-0.5 font-mono-tech text-[10px] uppercase tracking-wider text-[#FFFFFF]/85 backdrop-blur-xs">
                {sneaker.category || 'SPORT'}
              </span>
            )}
          </div>

          {!comparable && (
            <span className="absolute bottom-2.5 left-3 bg-[#0C0C0D]/80 px-2 py-0.5 font-mono-tech text-[10px] uppercase tracking-widest text-[#FFFFFF]/80">
              {lang === 'en' ? 'Telemetry Pending' : 'Telemetria Pendente'}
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
