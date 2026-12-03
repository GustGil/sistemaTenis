import { AnimatePresence, motion, useReducedMotion } from 'motion/react'
import { useEffect, useState } from 'react'
import { getSneakerById } from '../api/client'
import { useI18n } from '../i18n/useI18n.js'
import {
  computeAverageRating,
  formatMillimeters,
  formatPrice,
  getRatingMetrics,
  hasComparableMetrics,
} from '../utils/format'
import { RadarChart } from './RadarChart'
import { RatingMeter } from './RatingMeter'
import { SneakerImage } from './SneakerImage'

export function SneakerDrawer({
  sneakerSummary,
  onClose,
  compareIds = [],
  onToggleCompare,
  onOpenFullPage,
}) {
  const { lang, t } = useI18n()
  const ratingMetrics = getRatingMetrics(lang)
  const shouldReduceMotion = useReducedMotion()
  const [fullData, setFullData] = useState(null)
  const [activeMetricKey, setActiveMetricKey] = useState(null)

  const shoe = fullData?.id === sneakerSummary?.id ? fullData : sneakerSummary

  useEffect(() => {
    if (!sneakerSummary?.id) {
      return undefined
    }

    let active = true
    getSneakerById(sneakerSummary.id)
      .then((res) => {
        if (active) setFullData(res)
      })
      .catch(() => {})

    const handleKey = (e) => {
      if (e.key === 'Escape') onClose?.()
    }
    window.addEventListener('keydown', handleKey)
    return () => {
      active = false
      window.removeEventListener('keydown', handleKey)
    }
  }, [sneakerSummary?.id, onClose])

  const avg = shoe ? computeAverageRating(shoe.ratings) : null
  const comparable = shoe ? hasComparableMetrics(shoe) : false
  const isSelected = shoe ? compareIds.includes(shoe.id) : false
  const dims = shoe?.dimensions || {}
  const specs = shoe?.technical_specs || {}
  const mats = specs.materials_by_part || {}

  return (
    <AnimatePresence>
      {shoe && (
        <div className="fixed inset-0 z-50 flex justify-end">
          {/* Scrim translúcido */}
          <motion.div
            initial={{ opacity: 0 }}
            animate={{ opacity: 1 }}
            exit={{ opacity: 0 }}
            transition={{ duration: 0.22, ease: 'easeOut' }}
            onClick={onClose}
            className="fixed inset-0 bg-[#0C0C0D]/60 backdrop-blur-xs"
          />

          {/* Painel lateral com curva Vaul (entra e sai pela direita — consistência espacial) */}
          <motion.aside
            role="dialog"
            aria-modal="true"
            aria-label={`Inspeção técnica de ${shoe.name}`}
            initial={shouldReduceMotion ? { opacity: 0 } : { transform: 'translateX(100%)' }}
            animate={shouldReduceMotion ? { opacity: 1 } : { transform: 'translateX(0%)' }}
            exit={shouldReduceMotion ? { opacity: 0 } : { transform: 'translateX(100%)' }}
            transition={{ duration: 0.34, ease: [0.32, 0.72, 0, 1] }}
            className="relative z-10 flex h-full w-full max-w-xl flex-col overflow-y-auto bg-[#F4F4F0] text-[#0C0C0D] shadow-2xl"
            style={{ overscrollBehavior: 'contain' }}
          >
            {/* Cabeçalho Carbon */}
            <div className="dark-surface bg-[#0C0C0D] p-6 text-[#FFFFFF]">
              <div className="flex items-center justify-between gap-2">
                <span className="bg-[#C8FF00] px-2.5 py-0.5 font-mono-tech text-[10px] font-bold uppercase tracking-widest text-[#0C0C0D]">
                  {shoe.brand || 'LAB SPEC'} · {shoe.category || 'SPORT'}
                </span>
                <button
                  type="button"
                  onClick={onClose}
                  aria-label={t('drawer.closeAria')}
                  className="pressable inline-flex h-8 w-8 items-center justify-center rounded-full bg-[#FFFFFF]/12 font-mono-tech text-sm text-[#FFFFFF] hover:bg-[#FFFFFF]/20"
                >
                  ×
                </button>
              </div>

              <h2 className="font-display mt-4 text-4xl font-extrabold uppercase leading-[0.92] text-[#FFFFFF]">
                {shoe.name}
              </h2>

              <div className="mt-5 flex items-end justify-between border-t border-[#FFFFFF]/12 pt-4">
                <div>
                  <div className="font-mono-tech text-[10px] uppercase tracking-widest text-[#FFFFFF]/50">
                    {t('drawer.referencePrice')}
                  </div>
                  <div className="mt-0.5 font-mono-tech text-xl font-bold text-[#FFFFFF]">
                    {formatPrice(shoe, lang)}
                  </div>
                </div>

                {avg !== null && comparable && (
                  <div className="text-right">
                    <div className="font-mono-tech text-[10px] uppercase tracking-widest text-[#FFFFFF]/50">
                      {t('drawer.overallIndex')}
                    </div>
                    <div className="font-display text-4xl font-black leading-none text-[#C8FF00]">
                      {avg}
                      <span className="font-mono-tech text-xs font-normal text-[#FFFFFF]/50">
                        /100
                      </span>
                    </div>
                  </div>
                )}
              </div>
            </div>

            {/* Foto do Tênis */}
            <div className="relative aspect-[16/9] w-full shrink-0 overflow-hidden border-b border-[#0C0C0D]/12 bg-[#141417]">
              <SneakerImage sneaker={shoe} alt={shoe.name} className="h-full w-full object-cover" />
            </div>

            {/* Corpo do Raio-X */}
            <div className="flex-1 space-y-6 p-6">
              {/* Radar Escuro Interativo */}
              <div className="bg-[#0C0C0D] p-5 text-[#FFFFFF]">
                <div className="flex items-center justify-between border-b border-[#FFFFFF]/10 pb-3">
                  <span className="font-mono-tech text-[10px] font-bold uppercase tracking-[0.18em] text-[#C8FF00]">
                    {lang === 'en' ? '5-AXIS SIGNATURE' : 'ASSINATURA 5 EIXOS'}
                  </span>
                  <span className="font-mono-tech text-[10px] text-[#FFFFFF]/55">
                    {lang === 'en' ? 'Hover axes to inspect' : 'Passe o cursor nos eixos'}
                  </span>
                </div>
                <div className="py-3">
                  <RadarChart
                    ratings={shoe.ratings}
                    theme="dark"
                    size={290}
                    activeMetricKey={activeMetricKey}
                    onHoverMetric={setActiveMetricKey}
                  />
                </div>
              </div>

              {/* Barras sincronizadas */}
              <div className="bg-[#FFFFFF] p-5">
                <h3 className="font-mono-tech text-[11px] font-bold uppercase tracking-widest text-[#0C0C0D]">
                  {lang === 'en' ? 'INDIVIDUAL TELEMETRY' : 'TELEMETRIA INDIVIDUAL'}
                </h3>
                <div className="mt-4 space-y-3">
                  {ratingMetrics.map((m) => (
                    <RatingMeter
                      key={m.key}
                      label={m.label}
                      value={shoe.ratings?.[m.key]}
                      isHighlighted={activeMetricKey === m.key}
                      onPointerEnter={() => setActiveMetricKey(m.key)}
                      onPointerLeave={() => setActiveMetricKey(null)}
                    />
                  ))}
                </div>
              </div>

              {/* Dimensões & Engenharia */}
              <div className="grid grid-cols-2 gap-px bg-[#0C0C0D]/10">
                <div className="bg-[#FFFFFF] p-4">
                  <div className="font-mono-tech text-[10px] uppercase text-[#636369]">
                    {lang === 'en' ? 'Technology' : 'Tecnologia'}
                  </div>
                  <div className="mt-1 text-xs font-bold text-[#0C0C0D]">
                    {specs.cushioning_technology || '—'}
                  </div>
                </div>
                <div className="bg-[#FFFFFF] p-4">
                  <div className="font-mono-tech text-[10px] uppercase text-[#636369]">
                    {lang === 'en' ? 'Foam Stack' : 'Altura Espuma'}
                  </div>
                  <div className="mt-1 font-mono-tech text-xs font-bold text-[#0C0C0D]">
                    {formatMillimeters(dims.foam_height_mm)}
                  </div>
                </div>
                <div className="bg-[#FFFFFF] p-4">
                  <div className="font-mono-tech text-[10px] uppercase text-[#636369]">
                    {lang === 'en' ? 'Upper' : 'Cabedal'}
                  </div>
                  <div className="mt-1 text-xs font-semibold text-[#0C0C0D]">
                    {mats.upper || '—'}
                  </div>
                </div>
                <div className="bg-[#FFFFFF] p-4">
                  <div className="font-mono-tech text-[10px] uppercase text-[#636369]">
                    {lang === 'en' ? 'Outsole' : 'Solado'}
                  </div>
                  <div className="mt-1 text-xs font-semibold text-[#0C0C0D]">
                    {mats.outsole || specs.outsole_pattern || '—'}
                  </div>
                </div>
              </div>
            </div>

            {/* Rodapé fixo da Gaveta */}
            <div className="safe-bottom sticky bottom-0 flex flex-wrap items-center gap-2 border-t border-[#0C0C0D]/12 bg-[#FFFFFF] px-6 pt-4">
              {comparable && (
                <button
                  type="button"
                  onClick={() => onToggleCompare?.(shoe)}
                  aria-pressed={isSelected}
                  className={`pressable inline-flex flex-1 items-center justify-center py-3 font-mono-tech text-xs font-bold uppercase tracking-wider ${
                    isSelected
                      ? 'bg-[#C8FF00] text-[#0C0C0D]'
                      : 'bg-[#0C0C0D] text-[#FFFFFF] hover:bg-[#222226]'
                  }`}
                >
                  {isSelected ? `✓ ${t('drawer.inArena')}` : `+ ${t('drawer.addToArena')}`}
                </button>
              )}
              <button
                type="button"
                onClick={() => {
                  const id = shoe.id
                  onClose?.()
                  onOpenFullPage?.(id)
                }}
                className="pressable inline-flex items-center justify-center border border-[#0C0C0D] bg-[#FFFFFF] px-4 py-3 font-mono-tech text-xs font-bold uppercase tracking-wider text-[#0C0C0D] hover:bg-[#F4F4F0]"
              >
                {t('drawer.openFullPage')}
              </button>
            </div>
          </motion.aside>
        </div>
      )}
    </AnimatePresence>
  )
}
