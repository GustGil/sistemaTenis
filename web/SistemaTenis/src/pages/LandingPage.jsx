import {
  AnimatePresence,
  motion,
  useMotionValue,
  useReducedMotion,
  useSpring,
  useTransform,
} from 'motion/react'
import { useEffect, useMemo, useRef, useState } from 'react'
import { listSneakers } from '../api/client'
import athleteStrideImg from '../assets/athlete-stride.jpg'
import craftSoleImg from '../assets/craft-sole.jpg'
import heroEditorialImg from '../assets/hero-editorial.jpg'
import { RadarChart } from '../components/RadarChart'
import { SneakerCard } from '../components/SneakerCard'
import { useI18n } from '../i18n/useI18n.js'
import { hasComparableMetrics } from '../utils/format'

const ZONES_BY_LANG = {
  pt: [
    {
      id: 'midsole',
      num: '01',
      title: 'Entressola',
      split: 30,
      axis: 'Amortecimento · Retorno',
      summary:
        'A espuma absorve de 2,4× a 3× o seu peso corporal a cada aterrissagem antes que o choque atinja meniscos e coluna.',
    },
    {
      id: 'upper',
      num: '02',
      title: 'Cabedal',
      split: 68,
      axis: 'Conforto · Leveza',
      summary:
        'Trama respirável e contenção de mediopé impedem microdeslizamentos internos, bolhas e fadiga térmica em treinos longos.',
    },
    {
      id: 'outsole',
      num: '03',
      title: 'Solado',
      split: 16,
      axis: 'Aderência · Durabilidade',
      summary:
        'Geometria de cravos e dureza da borracha garantem frenagem segura no asfalto molhado e centenas de quilômetros úteis.',
    },
  ],
  en: [
    {
      id: 'midsole',
      num: '01',
      title: 'Midsole',
      split: 30,
      axis: 'Cushioning · Rebound',
      summary:
        'Foam absorbs 2.4× to 3× your bodyweight on every footstrike before impact reaches your knees and spine.',
    },
    {
      id: 'upper',
      num: '02',
      title: 'Upper',
      split: 68,
      axis: 'Comfort · Lightweight',
      summary:
        'Breathable engineered mesh and midfoot lockdown prevent internal slip, blisters, and heat buildup on long runs.',
    },
    {
      id: 'outsole',
      num: '03',
      title: 'Outsole',
      split: 16,
      axis: 'Grip · Durability',
      summary:
        'Lug geometry and rubber durometer deliver confident braking on wet pavement and hundreds of durable kilometers.',
    },
  ],
}

const PROFILES_BY_LANG = {
  pt: [
    {
      id: 'long',
      label: 'Longão & Maratona',
      query: '/sneakers?min_cushioning=80',
      weights: { cushioning: 0.5, comfort: 0.32, durability: 0.18 },
      target: { cushioning: 94, comfort: 90, durability: 82, grip: 74, weight: 68 },
    },
    {
      id: 'speed',
      label: 'Tiros & Velocidade',
      query: '/sneakers?min_weight=80',
      weights: { weight: 0.54, grip: 0.28, cushioning: 0.18 },
      target: { weight: 95, grip: 86, cushioning: 76, comfort: 74, durability: 66 },
    },
    {
      id: 'daily',
      label: 'Rodagem Diária',
      query: '/sneakers?min_durability=80',
      weights: { durability: 0.4, comfort: 0.35, cushioning: 0.25 },
      target: { durability: 92, comfort: 88, cushioning: 84, grip: 80, weight: 76 },
    },
    {
      id: 'wet',
      label: 'Piso Molhado',
      query: '/sneakers?min_grip=80',
      weights: { grip: 0.6, durability: 0.25, comfort: 0.15 },
      target: { grip: 96, durability: 86, comfort: 80, cushioning: 76, weight: 72 },
    },
  ],
  en: [
    {
      id: 'long',
      label: 'Long Run & Marathon',
      query: '/sneakers?min_cushioning=80',
      weights: { cushioning: 0.5, comfort: 0.32, durability: 0.18 },
      target: { cushioning: 94, comfort: 90, durability: 82, grip: 74, weight: 68 },
    },
    {
      id: 'speed',
      label: 'Intervals & Speed',
      query: '/sneakers?min_weight=80',
      weights: { weight: 0.54, grip: 0.28, cushioning: 0.18 },
      target: { weight: 95, grip: 86, cushioning: 76, comfort: 74, durability: 66 },
    },
    {
      id: 'daily',
      label: 'Daily Mileage',
      query: '/sneakers?min_durability=80',
      weights: { durability: 0.4, comfort: 0.35, cushioning: 0.25 },
      target: { durability: 92, comfort: 88, cushioning: 84, grip: 80, weight: 76 },
    },
    {
      id: 'wet',
      label: 'Wet Pavement',
      query: '/sneakers?min_grip=80',
      weights: { grip: 0.6, durability: 0.25, comfort: 0.15 },
      target: { grip: 96, durability: 86, comfort: 80, cushioning: 76, weight: 72 },
    },
  ],
}

function computeMatch(sneaker, weights) {
  const r = sneaker?.ratings
  if (!r) return null
  let acc = 0
  for (const [k, w] of Object.entries(weights)) {
    acc += (Number(r[k]) || 0) * w
  }
  return Math.round(acc)
}

export function LandingPage({
  onNavigate,
  onInspectSneaker,
  onOpenSearch,
  compareIds = [],
  onToggleCompare,
}) {
  const { lang, t } = useI18n()
  const ZONES = ZONES_BY_LANG[lang] || ZONES_BY_LANG.pt
  const PROFILES = PROFILES_BY_LANG[lang] || PROFILES_BY_LANG.pt
  const shouldReduceMotion = useReducedMotion()
  const [pool, setPool] = useState([])
  const [totalCount, setTotalCount] = useState(null)
  const [loading, setLoading] = useState(true)

  const [activeZoneId, setActiveZoneId] = useState('midsole')
  const [activeProfileId, setActiveProfileId] = useState('long')

  // Simulador Biomecânico de Carga Corporal
  const [weightKg, setWeightKg] = useState(76)
  const [weeklyKm, setWeeklyKm] = useState(25)

  // 3D Spring Mouse Tilt (emil-design-eng: useSpring over motionValue, decorative only)
  const normX = useMotionValue(0)
  const normY = useMotionValue(0)
  const rotateY = useSpring(useTransform(normX, [-0.5, 0.5], [-4.5, 4.5]), {
    stiffness: 120,
    damping: 18,
  })
  const rotateX = useSpring(useTransform(normY, [-0.5, 0.5], [4.5, -4.5]), {
    stiffness: 120,
    damping: 18,
  })

  // X-Ray Lens 1:1 Pointer Tracking (gestures/SKILL.md: direct DOM writes during track, zero React re-renders)
  const lensRef = useRef(null)
  const topClipRef = useRef(null)
  const dividerRef = useRef(null)
  const readoutRef = useRef(null)
  const draggingRef = useRef(false)

  const setSplitDom = (pct) => {
    const clamped = Math.max(6, Math.min(94, pct))
    if (topClipRef.current) {
      topClipRef.current.style.clipPath = `inset(0 ${(100 - clamped).toFixed(1)}% 0 0)`
    }
    if (dividerRef.current) {
      dividerRef.current.style.left = `${clamped.toFixed(1)}%`
    }
    if (readoutRef.current) {
      readoutRef.current.textContent = `X-RAY ${Math.round(100 - clamped)}%`
    }
  }

  useEffect(() => {
    let active = true
    listSneakers({ limit: 20, page: 1 })
      .then(({ items, meta }) => {
        if (!active) return
        setPool(items)
        setTotalCount(typeof meta?.total === 'number' ? meta.total : items.length)
      })
      .catch(() => {
        if (active) setPool([])
      })
      .finally(() => {
        if (active) setLoading(false)
      })
    return () => {
      active = false
    }
  }, [])

  const activeZone = ZONES.find((z) => z.id === activeZoneId) || ZONES[0]
  const activeProfile = PROFILES.find((p) => p.id === activeProfileId) || PROFILES[0]

  const handleSelectZone = (zone) => {
    setActiveZoneId(zone.id)
    if (topClipRef.current) {
      topClipRef.current.style.transition = 'clip-path 280ms var(--ease-out)'
    }
    if (dividerRef.current) {
      dividerRef.current.style.transition = 'left 280ms var(--ease-out)'
    }
    setSplitDom(zone.split)
  }

  const updateLensFromClientX = (clientX) => {
    if (!lensRef.current) return
    const rect = lensRef.current.getBoundingClientRect()
    setSplitDom(((clientX - rect.left) / rect.width) * 100)
  }

  const onLensDown = (e) => {
    draggingRef.current = true
    e.currentTarget.setPointerCapture?.(e.pointerId)
    if (topClipRef.current) topClipRef.current.style.transition = 'none'
    if (dividerRef.current) dividerRef.current.style.transition = 'none'
    updateLensFromClientX(e.clientX)
  }

  const onLensMove = (e) => {
    if (lensRef.current && !shouldReduceMotion) {
      const rect = lensRef.current.getBoundingClientRect()
      normX.set((e.clientX - rect.left) / rect.width - 0.5)
      normY.set((e.clientY - rect.top) / rect.height - 0.5)
    }
    if (draggingRef.current) {
      updateLensFromClientX(e.clientX)
    }
  }

  const onLensUp = (e) => {
    draggingRef.current = false
    e.currentTarget.releasePointerCapture?.(e.pointerId)
  }

  const onLensLeave = () => {
    normX.set(0)
    normY.set(0)
  }

  // Cálculo físico real do Simulador Corporal (~1.040 passadas/km × ~2.6× peso corporal em corrida)
  const impactStats = useMemo(() => {
    const stepsPerWeek = Math.round(weeklyKm * 1040)
    const tonsPerWeek = Math.round((stepsPerWeek * weightKg * 2.6) / 1000)
    const recCushioning = Math.min(90, Math.max(55, Math.round(45 + (weightKg - 50) * 0.6 + weeklyKm * 0.22)))
    const recDurability = Math.min(90, Math.max(55, Math.round(50 + weeklyKm * 0.45)))
    return { stepsPerWeek, tonsPerWeek, recCushioning, recDurability }
  }, [weightKg, weeklyKm])

  const rankedRunway = useMemo(() => {
    const comparablePool = pool.filter(hasComparableMetrics)
    const base = comparablePool.length > 0 ? comparablePool : pool
    return [...base]
      .map((shoe) => ({ shoe, match: computeMatch(shoe, activeProfile.weights) }))
      .sort((a, b) => (b.match ?? -1) - (a.match ?? -1))
      .slice(0, 3)
  }, [pool, activeProfile])

  return (
    <div className="bg-[#F4F4F0] text-[#0C0C0D]">
      {/* =====================================================================
          ATO I — PALCO FULL-BLEED NIKE × AWWWARDS (100SVH CARBON)
         ===================================================================== */}
      <section className="dark-surface relative flex min-h-[calc(100svh-57px)] flex-col justify-between bg-[#0C0C0D] text-[#FFFFFF]">
        {/* Masthead Tipográfico Monumental */}
        <div className="px-4 pt-8 sm:px-8 lg:px-12 lg:pt-10">
          <div className="flex flex-wrap items-center justify-between gap-4 border-b border-[#FFFFFF]/12 pb-4 font-mono-tech text-[11px] uppercase tracking-[0.18em] text-[#FFFFFF]/55">
            <span className="inline-flex items-center gap-2 text-[#C8FF00]">
              <span className="h-2 w-2 rounded-full bg-[#C8FF00]" />
              FOOTWEAR INTELLIGENCE SYSTEM
            </span>
            <span>
              {totalCount !== null
                ? lang === 'en'
                  ? `${totalCount} INDEXED MODELS`
                  : `${totalCount} MODELOS INDEXADOS`
                : lang === 'en'
                  ? 'LIVE 0–100 INDEX'
                  : 'ÍNDICE 0–100 AO VIVO'}
            </span>
          </div>

          <motion.h1
            initial={shouldReduceMotion ? { opacity: 1 } : { opacity: 0, transform: 'translateY(14px)' }}
            animate={{ opacity: 1, transform: 'translateY(0px)' }}
            transition={{ duration: 0.5, ease: [0.23, 1, 0.32, 1] }}
            className="font-display mt-6 text-[clamp(3.4rem,9.2vw,8.6rem)] font-black uppercase leading-[0.86] tracking-[-0.025em] text-[#FFFFFF]"
          >
            {t('landing.heroLine1')}{' '}
            <span className="font-editorial font-normal italic lowercase tracking-normal text-[#C8FF00]">
              {t('landing.heroLine2').replace('.', '')}
            </span>
            .
          </motion.h1>
        </div>

        {/* Grade Arquitetônica Full-Bleed Assimétrica */}
        <div className="mt-8 grid flex-1 border-t border-[#FFFFFF]/12 lg:grid-cols-12">
          {/* Coluna Esquerda: Controles Anatômicos + Ação */}
          <div className="flex flex-col justify-between p-4 sm:p-8 lg:col-span-5 lg:p-12">
            <div>
              <p className="max-w-md text-base leading-relaxed text-[#FFFFFF]/72">
                {lang === 'en' ? (
                  <>
                    Trainki decodes foams, outsole geometry, and real millimeters into a universal{' '}
                    <strong className="font-mono-tech text-[#FFFFFF]">0 to 100</strong> scale — turning
                    hidden specs into the exact match for your body.
                  </>
                ) : (
                  <>
                    O Trainki decodifica espumas, geometria de solado e milímetros reais em uma escala
                    universal de <strong className="font-mono-tech text-[#FFFFFF]">0 a 100</strong> —
                    transformando especificações invisíveis na escolha exata para o seu corpo.
                  </>
                )}
              </p>

              <div className="mt-7 flex flex-wrap items-center gap-3">
                <button
                  type="button"
                  onClick={() => onNavigate('/sneakers')}
                  className="pressable inline-flex items-center gap-3 bg-[#C8FF00] px-6 py-3.5 font-mono-tech text-xs font-extrabold uppercase tracking-[0.14em] text-[#0C0C0D] hover:bg-[#B8EC00]"
                >
                  <span>{t('landing.ctaCatalog')}</span>
                  <span aria-hidden="true">↗</span>
                </button>
                <button
                  type="button"
                  onClick={() => onNavigate('/chat')}
                  className="pressable inline-flex items-center gap-2.5 border border-[#FFFFFF]/25 px-6 py-3.5 font-mono-tech text-xs font-bold uppercase tracking-[0.14em] text-[#FFFFFF] hover:border-[#C8FF00] hover:text-[#C8FF00]"
                >
                  <span>{t('landing.ctaChat')}</span>
                </button>
              </div>
            </div>

            {/* Inspecionador Interativo das 3 Zonas */}
            <div className="mt-10 border-t border-[#FFFFFF]/12 pt-6">
              <div className="font-mono-tech text-[10px] uppercase tracking-[0.2em] text-[#FFFFFF]/45">
                {lang === 'en'
                  ? 'SELECT A ZONE OR DRAG THE X-RAY BESIDE'
                  : 'SELECIONE A ZONA OU ARRASTE O RAIO-X AO LADO'}
              </div>

              <div className="mt-3 flex gap-1 bg-[#FFFFFF]/[0.06] p-1" role="tablist">
                {ZONES.map((z) => {
                  const active = z.id === activeZone.id
                  return (
                    <button
                      key={z.id}
                      type="button"
                      role="tab"
                      aria-selected={active}
                      onClick={() => handleSelectZone(z)}
                      className={`pressable relative flex-1 px-3 py-2.5 text-left ${
                        active ? 'text-[#0C0C0D]' : 'text-[#FFFFFF]/65 hover:text-[#FFFFFF]'
                      }`}
                    >
                      {active && (
                        <motion.span
                          layoutId="zone-active-bg"
                          transition={{ type: 'spring', bounce: 0, duration: 0.34 }}
                          className="absolute inset-0 bg-[#C8FF00]"
                        />
                      )}
                      <span className="relative z-10 block font-mono-tech text-[10px] font-bold">
                        {z.num}
                      </span>
                      <span className="relative z-10 block font-display text-lg font-bold uppercase leading-none">
                        {z.title}
                      </span>
                    </button>
                  )
                })}
              </div>

              <div className="mt-4 min-h-[76px]">
                <AnimatePresence mode="popLayout" initial={false}>
                  <motion.div
                    key={activeZone.id}
                    initial={
                      shouldReduceMotion
                        ? { opacity: 0 }
                        : { opacity: 0, transform: 'translateY(4px)', filter: 'blur(2px)' }
                    }
                    animate={{ opacity: 1, transform: 'translateY(0px)', filter: 'blur(0px)' }}
                    exit={
                      shouldReduceMotion
                        ? { opacity: 0 }
                        : { opacity: 0, transform: 'translateY(-4px)', filter: 'blur(2px)' }
                    }
                    transition={{ duration: 0.18, ease: [0.23, 1, 0.32, 1] }}
                  >
                    <div className="font-mono-tech text-[10px] font-bold uppercase tracking-widest text-[#C8FF00]">
                      {activeZone.axis}
                    </div>
                    <p className="mt-1 text-xs leading-relaxed text-[#FFFFFF]/75">
                      {activeZone.summary}
                    </p>
                  </motion.div>
                </AnimatePresence>
              </div>
            </div>
          </div>

          {/* Coluna Direita: Palco 3D Interativo de Raio-X */}
          <div
            className="relative flex items-center justify-center border-t border-[#FFFFFF]/12 bg-[#141417] p-4 sm:p-8 lg:col-span-7 lg:border-t-0 lg:border-l lg:p-10"
            style={{ perspective: '1100px' }}
          >
            <motion.div
              ref={lensRef}
              onPointerDown={onLensDown}
              onPointerMove={onLensMove}
              onPointerUp={onLensUp}
              onPointerCancel={onLensUp}
              onPointerLeave={onLensLeave}
              style={shouldReduceMotion ? undefined : { rotateX, rotateY }}
              className="relative aspect-[16/10] w-full max-w-2xl cursor-ew-resize select-none overflow-hidden shadow-2xl ring-1 ring-[#FFFFFF]/15 touch-none"
            >
              {/* Camada Estrutural (Macro Entressola & Solado) */}
              <img
                src={craftSoleImg}
                alt="Macro da entressola de espuma e borracha de tração"
                draggable={false}
                className="pointer-events-none absolute inset-0 h-full w-full object-cover"
              />
              <span className="pointer-events-none absolute top-3 right-3 bg-[#0C0C0D]/85 px-2.5 py-1 font-mono-tech text-[10px] font-bold uppercase tracking-widest text-[#C8FF00]">
                {lang === 'en' ? 'INTERNAL STRUCTURE' : 'ESTRUTURA INTERNA'}
              </span>

              {/* Camada Pista recortada a 120fps via clip-path */}
              <div
                ref={topClipRef}
                className="pointer-events-none absolute inset-0"
                style={{ clipPath: 'inset(0 70% 0 0)' }}
              >
                <img
                  src={heroEditorialImg}
                  alt={lang === 'en' ? 'High-performance running shoe on concrete' : 'Tênis esportivo de alta performance em concreto'}
                  draggable={false}
                  className="h-full w-full object-cover"
                />
                <span className="absolute top-3 left-3 bg-[#FFFFFF] px-2.5 py-1 font-mono-tech text-[10px] font-bold uppercase tracking-widest text-[#0C0C0D]">
                  {lang === 'en' ? 'TRACK EXTERIOR' : 'EXTERIOR DE PISTA'}
                </span>
              </div>

              {/* Linha de Corte + Puxador */}
              <div
                ref={dividerRef}
                aria-hidden="true"
                className="pointer-events-none absolute inset-y-0 w-[2px] bg-[#C8FF00]"
                style={{ left: '30%' }}
              >
                <div className="absolute top-1/2 left-1/2 flex h-10 w-10 -translate-x-1/2 -translate-y-1/2 items-center justify-center rounded-full bg-[#C8FF00] font-mono-tech text-xs font-extrabold text-[#0C0C0D] shadow-xl">
                  ↔
                </div>
              </div>

              <span
                ref={readoutRef}
                className="pointer-events-none absolute bottom-3 left-3 bg-[#0C0C0D]/85 px-2.5 py-1 font-mono-tech text-[10px] font-bold text-[#FFFFFF]"
              >
                X-RAY 70%
              </span>
            </motion.div>
          </div>
        </div>
      </section>

      {/* =====================================================================
          ATO II — LABORATÓRIO DE IMPACTO CORPORAL (INTERATIVO + HUMANIZADO)
         ===================================================================== */}
      <section className="border-b border-[#0C0C0D]/12 bg-[#F4F4F0]">
        <div className="grid lg:grid-cols-12">
          {/* Simulador Interativo de Carga Articular */}
          <div className="border-b border-[#0C0C0D]/12 p-6 sm:p-10 lg:col-span-6 lg:border-r lg:border-b-0 lg:p-14">
            <span className="font-mono-tech text-[11px] font-bold uppercase tracking-[0.2em] text-[#3A5200]">
              {lang === 'en' ? '01 // REAL LOAD SIMULATOR' : '01 // SIMULADOR DE CARGA REAL'}
            </span>
            <h2 className="font-display mt-3 text-5xl font-black uppercase leading-[0.9] text-[#0C0C0D] sm:text-6xl">
              {lang === 'en' ? (
                <>
                  HOW MUCH IMPACT DOES YOUR{' '}
                  <span className="font-editorial font-normal italic lowercase tracking-normal">
                    knee absorb?
                  </span>
                </>
              ) : (
                <>
                  QUANTO IMPACTO O SEU{' '}
                  <span className="font-editorial font-normal italic lowercase tracking-normal">
                    joelho absorve?
                  </span>
                </>
              )}
            </h2>
            <p className="mt-3 max-w-lg text-sm leading-relaxed text-[#636369]">
              {lang === 'en'
                ? 'Adjust your bodyweight and weekly mileage below. We estimate accumulated joint load and the minimum recommended floor on the Trainki scale.'
                : 'Ajuste seu peso e quilometragem semanal abaixo. Calculamos a carga acumulada sobre suas articulações e o piso mínimo recomendado na régua Trainki.'}
            </p>

            <div className="mt-8 space-y-6 bg-[#FFFFFF] p-6 ring-1 ring-[#0C0C0D]/10">
              <div>
                <div className="flex items-baseline justify-between">
                  <label
                    htmlFor="sim-weight"
                    className="font-mono-tech text-xs font-bold uppercase tracking-wider text-[#0C0C0D]"
                  >
                    {lang === 'en' ? 'Your Bodyweight' : 'Seu Peso Corporal'}
                  </label>
                  <span className="font-display text-3xl font-black text-[#0C0C0D]">
                    {weightKg} <span className="font-mono-tech text-xs font-normal">kg</span>
                  </span>
                </div>
                <input
                  id="sim-weight"
                  type="range"
                  min="45"
                  max="120"
                  step="1"
                  value={weightKg}
                  onChange={(e) => setWeightKg(Number(e.target.value))}
                  className="mt-2 w-full accent-[#0C0C0D]"
                />
              </div>

              <div>
                <div className="flex items-baseline justify-between">
                  <label
                    htmlFor="sim-km"
                    className="font-mono-tech text-xs font-bold uppercase tracking-wider text-[#0C0C0D]"
                  >
                    {lang === 'en' ? 'Weekly Running / Walking Volume' : 'Volume Semanal de Corrida / Caminhada'}
                  </label>
                  <span className="font-display text-3xl font-black text-[#0C0C0D]">
                    {weeklyKm}{' '}
                    <span className="font-mono-tech text-xs font-normal">
                      {lang === 'en' ? 'km/wk' : 'km/sem'}
                    </span>
                  </span>
                </div>
                <input
                  id="sim-km"
                  type="range"
                  min="5"
                  max="100"
                  step="5"
                  value={weeklyKm}
                  onChange={(e) => setWeeklyKm(Number(e.target.value))}
                  className="mt-2 w-full accent-[#0C0C0D]"
                />
              </div>

              {/* Resultado calculado ao vivo */}
              <div className="grid grid-cols-2 gap-px bg-[#0C0C0D]/10 pt-2">
                <div className="bg-[#0C0C0D] p-4 text-[#FFFFFF]">
                  <div className="font-mono-tech text-[10px] uppercase tracking-wider text-[#FFFFFF]/60">
                    {lang === 'en' ? 'Estimated Weekly Load' : 'Carga Semanal Estimada'}
                  </div>
                  <div className="font-display mt-1 text-4xl font-black text-[#C8FF00]">
                    {impactStats.tonsPerWeek.toLocaleString(lang === 'en' ? 'en-US' : 'pt-BR')} t
                  </div>
                  <div className="mt-0.5 font-mono-tech text-[10px] text-[#FFFFFF]/55">
                    ~{impactStats.stepsPerWeek.toLocaleString(lang === 'en' ? 'en-US' : 'pt-BR')}{' '}
                    {lang === 'en' ? 'footstrikes' : 'aterrissagens'}
                  </div>
                </div>

                <div className="bg-[#F4F4F0] p-4">
                  <div className="font-mono-tech text-[10px] uppercase tracking-wider text-[#636369]">
                    {lang === 'en' ? 'Recommended Floor' : 'Índice Recomendado'}
                  </div>
                  <div className="mt-1 font-mono-tech text-sm font-bold text-[#0C0C0D]">
                    {t('metrics.cushioningShort')} ≥ {impactStats.recCushioning}
                  </div>
                  <div className="mt-0.5 font-mono-tech text-sm font-bold text-[#0C0C0D]">
                    {t('metrics.durabilityShort')} ≥ {impactStats.recDurability}
                  </div>
                </div>
              </div>

              <button
                type="button"
                onClick={() =>
                  onNavigate(
                    `/sneakers?min_cushioning=${impactStats.recCushioning}&min_durability=${impactStats.recDurability}`,
                  )
                }
                className="pressable flex w-full items-center justify-between bg-[#0C0C0D] px-5 py-4 font-mono-tech text-xs font-bold uppercase tracking-wider text-[#C8FF00] hover:bg-[#1E1E22]"
              >
                <span>
                  {lang === 'en'
                    ? `Filter models for ${weightKg}kg & ${weeklyKm}km/wk`
                    : `Filtrar modelos para ${weightKg}kg & ${weeklyKm}km/sem`}
                </span>
                <span aria-hidden="true">→</span>
              </button>
            </div>
          </div>

          {/* História Humana & Revelação Editorial */}
          <div className="flex flex-col justify-between p-6 sm:p-10 lg:col-span-6 lg:p-14">
            <motion.figure
              initial={
                shouldReduceMotion
                  ? { opacity: 1 }
                  : { clipPath: 'inset(0 0 100% 0)', opacity: 0.5 }
              }
              whileInView={{ clipPath: 'inset(0 0 0% 0)', opacity: 1 }}
              viewport={{ once: true, margin: '-80px' }}
              transition={{ duration: 0.6, ease: [0.23, 1, 0.32, 1] }}
              className="overflow-hidden bg-[#0C0C0D]"
            >
              <img
                src={athleteStrideImg}
                alt={lang === 'en' ? 'Runner lacing up before training' : 'Atleta preparando o calçado antes do treino'}
                className="aspect-[16/9] w-full object-cover"
              />
            </motion.figure>

            <div className="mt-8">
              <span className="font-mono-tech text-[11px] font-bold uppercase tracking-[0.2em] text-[#3A5200]">
                {lang === 'en' ? '02 // WHY TRAINKI EXISTS' : '02 // DE ONDE SURGIU O TRAINKI'}
              </span>
              <h3 className="font-editorial mt-2 text-4xl leading-[1.08] text-[#0C0C0D] sm:text-5xl">
                {lang === 'en'
                  ? 'Built to translate marketing buzzwords into accessible science.'
                  : 'Criado para traduzir nomes comerciais em ciência acessível.'}
              </h3>
              <p className="mt-4 text-sm leading-relaxed text-[#636369]">
                {lang === 'en' ? (
                  <>
                    Every brand invents dozens of names for foams and plates, making honest
                    comparisons nearly impossible. Trainki puts every model on the same lab bench:
                    we gather spec sheets, normalize independent ratings on a{' '}
                    <strong className="text-[#0C0C0D]">0 to 100</strong> scale, and connect it all
                    to an AI fluent in footwear engineering.
                  </>
                ) : (
                  <>
                    Cada fabricante inventa dezenas de nomes para suas espumas e placas, tornando
                    quase impossível comparar dois tênis de forma honesta. O Trainki nasceu para
                    colocar todos os modelos na mesma bancada: coletamos fichas técnicas,
                    normalizamos avaliações independentes em notas de{' '}
                    <strong className="text-[#0C0C0D]">0 a 100</strong> e conectamos tudo a uma IA
                    que conhece o glossário real de engenharia esportiva.
                  </>
                )}
              </p>
            </div>
          </div>
        </div>
      </section>

      {/* =====================================================================
          ATO III — PISTA DE SELEÇÃO POR OBJETIVO + INSPEÇÃO RÁPIDA EM GAVETA
         ===================================================================== */}
      <section className="px-4 py-16 sm:px-8 lg:px-12 lg:py-24">
        <div className="flex flex-col justify-between gap-6 border-b border-[#0C0C0D]/12 pb-6 lg:flex-row lg:items-end">
          <div>
            <span className="font-mono-tech text-[11px] font-bold uppercase tracking-[0.2em] text-[#3A5200]">
              {lang === 'en' ? '03 // DYNAMIC CURATION' : '03 // CURADORIA DINÂMICA'}
            </span>
            <h2 className="font-display mt-2 text-5xl font-black uppercase leading-[0.88] text-[#0C0C0D] sm:text-7xl">
              {lang === 'en' ? (
                <>
                  CHOOSE YOUR{' '}
                  <span className="font-editorial font-normal italic lowercase tracking-normal">
                    terrain
                  </span>
                </>
              ) : (
                <>
                  ESCOLHA SEU{' '}
                  <span className="font-editorial font-normal italic lowercase tracking-normal">
                    terreno
                  </span>
                </>
              )}
            </h2>
          </div>

          <div className="flex flex-wrap gap-1 bg-[#0C0C0D]/[0.06] p-1" role="tablist">
            {PROFILES.map((p) => {
              const active = p.id === activeProfile.id
              return (
                <button
                  key={p.id}
                  type="button"
                  role="tab"
                  aria-selected={active}
                  onClick={() => setActiveProfileId(p.id)}
                  className={`pressable relative px-4 py-2.5 font-mono-tech text-xs font-bold uppercase leading-none ${
                    active ? 'text-[#FFFFFF]' : 'text-[#636369] hover:text-[#0C0C0D]'
                  }`}
                >
                  {active && (
                    <motion.span
                      layoutId="runway-profile-pill"
                      transition={{ type: 'spring', bounce: 0, duration: 0.34 }}
                      className="absolute inset-0 bg-[#0C0C0D]"
                    />
                  )}
                  <span className="relative z-10">{p.label}</span>
                </button>
              )
            })}
          </div>
        </div>

        <div className="mt-8 grid gap-px bg-[#0C0C0D]/12 ring-1 ring-[#0C0C0D]/12 lg:grid-cols-12">
          {/* Coluna Radar Alvo */}
          <div className="flex flex-col justify-between bg-[#0C0C0D] p-6 text-[#FFFFFF] lg:col-span-4">
            <div>
              <span className="font-mono-tech text-[10px] font-bold uppercase tracking-[0.2em] text-[#C8FF00]">
                {lang === 'en' ? 'TARGET PROFILE GEOMETRY' : 'GEOMETRIA IDEAL DO PERFIL'}
              </span>
              <h3 className="font-display mt-2 text-3xl font-extrabold uppercase text-[#FFFFFF]">
                {activeProfile.label}
              </h3>
            </div>

            <div className="my-4">
              <RadarChart
                ratings={activeProfile.target}
                theme="dark"
                size={290}
                showBenchmark={false}
              />
            </div>

            <button
              type="button"
              onClick={() => onNavigate(activeProfile.query)}
              className="pressable flex w-full items-center justify-between bg-[#C8FF00] px-4 py-3.5 font-mono-tech text-xs font-extrabold uppercase tracking-wider text-[#0C0C0D] hover:bg-[#B8EC00]"
            >
              <span>{lang === 'en' ? 'View all in Catalog' : 'Ver todos no Mural'}</span>
              <span aria-hidden="true">↗</span>
            </button>
          </div>

          {/* 3 Cards Studio com abertura instantânea na Gaveta */}
          <div className="grid gap-px bg-[#0C0C0D]/12 sm:grid-cols-3 lg:col-span-8">
            {loading ? (
              [1, 2, 3].map((idx) => (
                <div key={idx} className="h-80 animate-pulse bg-[#FFFFFF]" />
              ))
            ) : rankedRunway.length === 0 ? (
              <div className="col-span-3 flex flex-col items-center justify-center bg-[#FFFFFF] p-12 text-center">
                <p className="font-editorial text-2xl text-[#0C0C0D]">
                  {lang === 'en'
                    ? 'Catalog awaiting model synchronization.'
                    : 'Catálogo aguardando sincronização de modelos.'}
                </p>
              </div>
            ) : (
              rankedRunway.map(({ shoe, match }) => (
                <SneakerCard
                  key={shoe.id}
                  sneaker={shoe}
                  matchScore={match}
                  isSelected={compareIds.includes(shoe.id)}
                  onToggleCompare={onToggleCompare}
                  onInspect={onInspectSneaker}
                  onOpenDetail={(id) => onNavigate(`/sneakers/${id}`)}
                />
              ))
            )}
          </div>
        </div>
      </section>

      {/* =====================================================================
          RODAPÉ ARQUITETÔNICO
         ===================================================================== */}
      <footer className="dark-surface border-t border-[#FFFFFF]/10 bg-[#0C0C0D] px-4 py-12 text-[#FFFFFF] sm:px-8 lg:px-12">
        <div className="flex flex-col justify-between gap-8 md:flex-row md:items-end">
          <div>
            <div className="font-display text-5xl font-black uppercase tracking-tight text-[#FFFFFF] sm:text-7xl">
              TRAINKI<span className="text-[#C8FF00]">®</span>
            </div>
            <p className="mt-2 font-mono-tech text-xs text-[#FFFFFF]/50">
              {lang === 'en'
                ? 'FOOTWEAR ENGINEERING · STANDARDIZED 0–100 INDEX · RAG VECTOR SEARCH'
                : 'ENGENHARIA DE CALÇADOS · ÍNDICE PADRONIZADO 0–100 · BUSCA VETORIAL RAG'}
            </p>
          </div>

          <div className="flex flex-wrap gap-3">
            <button
              type="button"
              onClick={onOpenSearch}
              className="pressable border border-[#FFFFFF]/20 px-4 py-2.5 font-mono-tech text-xs text-[#FFFFFF]/80 hover:border-[#C8FF00] hover:text-[#C8FF00]"
            >
              {lang === 'en' ? 'Quick Search (⌘K)' : 'Busca Rápida (⌘K)'}
            </button>
            <button
              type="button"
              onClick={() => onNavigate('/sneakers')}
              className="pressable border border-[#FFFFFF]/20 px-4 py-2.5 font-mono-tech text-xs text-[#FFFFFF]/80 hover:border-[#FFFFFF] hover:text-[#FFFFFF]"
            >
              {lang === 'en' ? 'Full Catalog' : 'Mural Completo'}
            </button>
            <button
              type="button"
              onClick={() => onNavigate('/compare')}
              className="pressable border border-[#FFFFFF]/20 px-4 py-2.5 font-mono-tech text-xs text-[#FFFFFF]/80 hover:border-[#FFFFFF] hover:text-[#FFFFFF]"
            >
              {lang === 'en' ? 'Comparison Arena' : 'Arena Comparadora'}
            </button>
          </div>
        </div>
      </footer>
    </div>
  )
}
