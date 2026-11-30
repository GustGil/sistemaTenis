import { AnimatePresence, motion, useReducedMotion } from 'motion/react'
import { useI18n } from '../i18n/useI18n.js'

export function CompareBar({ selectedSneakers, onRemove, onClear, onGoCompare }) {
  const { t } = useI18n()
  const shouldReduceMotion = useReducedMotion()
  const hasItems = Array.isArray(selectedSneakers) && selectedSneakers.length > 0
  const canCompare = hasItems && selectedSneakers.length >= 2

  return (
    <AnimatePresence>
      {hasItems && (
        <div className="safe-bottom pointer-events-none fixed inset-x-0 bottom-0 z-40 flex justify-center px-3 sm:px-6">
          <motion.aside
            aria-label="Doca da Arena de Comparação"
            initial={
              shouldReduceMotion
                ? { opacity: 0 }
                : { opacity: 0, transform: 'translateY(110%) scale(0.96)' }
            }
            animate={
              shouldReduceMotion
                ? { opacity: 1 }
                : { opacity: 1, transform: 'translateY(0%) scale(1)' }
            }
            exit={
              shouldReduceMotion
                ? { opacity: 0 }
                : { opacity: 0, transform: 'translateY(110%) scale(0.96)' }
            }
            transition={{ duration: 0.26, ease: [0.32, 0.72, 0, 1] }}
            className="glass-pill-dark dark-surface pointer-events-auto flex w-full max-w-4xl flex-col gap-2.5 rounded-full px-4 py-2.5 text-[#FFFFFF] sm:flex-row sm:items-center sm:justify-between"
          >
            <div className="flex max-h-20 flex-wrap items-center gap-1.5 overflow-y-auto">
              <span className="inline-flex items-center gap-1.5 rounded-full bg-[#C8FF00] px-3 py-1 font-mono-tech text-[10px] font-extrabold uppercase leading-none tracking-wider text-[#0C0C0D]">
                <span>ARENA</span>
                <span>{selectedSneakers.length}/4</span>
              </span>

              <AnimatePresence mode="popLayout" initial={false}>
                {selectedSneakers.map((item) => (
                  <motion.span
                    key={item.id}
                    layout={!shouldReduceMotion}
                    initial={shouldReduceMotion ? { opacity: 0 } : { opacity: 0, scale: 0.94 }}
                    animate={shouldReduceMotion ? { opacity: 1 } : { opacity: 1, scale: 1 }}
                    exit={shouldReduceMotion ? { opacity: 0 } : { opacity: 0, scale: 0.94 }}
                    transition={{ duration: 0.16, ease: [0.23, 1, 0.32, 1] }}
                    className="inline-flex items-center gap-1.5 rounded-full bg-[#FFFFFF]/12 py-1 pr-1.5 pl-3 text-xs leading-none text-[#FFFFFF]"
                  >
                    <span className="max-w-[120px] truncate font-medium sm:max-w-[155px]">
                      {item.name}
                    </span>
                    <button
                      type="button"
                      onClick={() => onRemove(item.id)}
                      aria-label={t('compareBar.removeAria', { name: item.name })}
                      className="pressable inline-flex h-5 w-5 items-center justify-center rounded-full font-mono-tech text-xs text-[#FFFFFF]/70 hover:bg-[#FFFFFF]/20 hover:text-[#FFFFFF]"
                    >
                      ×
                    </button>
                  </motion.span>
                ))}
              </AnimatePresence>
            </div>

            <div className="flex shrink-0 items-center justify-end gap-2">
              <button
                type="button"
                onClick={onClear}
                className="pressable rounded-full px-3 py-1.5 font-mono-tech text-[11px] text-[#FFFFFF]/65 hover:text-[#FFFFFF]"
              >
                {t('compareBar.clear')}
              </button>
              <button
                type="button"
                disabled={!canCompare}
                onClick={onGoCompare}
                className={`pressable rounded-full px-4 py-2 font-mono-tech text-[11px] font-bold uppercase leading-none tracking-wider ${
                  canCompare
                    ? 'bg-[#C8FF00] text-[#0C0C0D] hover:bg-[#B8EC00]'
                    : 'cursor-not-allowed bg-[#FFFFFF]/10 text-[#FFFFFF]/40'
                }`}
              >
                {canCompare
                  ? t('compareBar.confront', { count: selectedSneakers.length })
                  : t('compareBar.needOneMore')}
              </button>
            </div>
          </motion.aside>
        </div>
      )}
    </AnimatePresence>
  )
}
