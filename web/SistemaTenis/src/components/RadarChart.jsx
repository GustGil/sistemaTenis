import { motion, useReducedMotion } from 'motion/react'
import { useState } from 'react'
import { RADAR_PALETTE, RATING_METRICS } from '../utils/format'

const RINGS = [25, 50, 75, 100]

function polarToCartesian(cx, cy, radius, angleRad) {
  return {
    x: cx + radius * Math.cos(angleRad),
    y: cy + radius * Math.sin(angleRad),
  }
}

export function RadarChart({
  ratings,
  series,
  focusedSeriesId = null,
  activeMetricKey = null,
  onHoverMetric,
  theme = 'light',
  size = 340,
  showBenchmark = true,
}) {
  const shouldReduceMotion = useReducedMotion()
  const [internalMetric, setInternalMetric] = useState(null)
  const highlightedMetric = activeMetricKey ?? internalMetric
  const isDark = theme === 'dark'

  const normalizedSeries = Array.isArray(series)
    ? series.filter((s) => s?.ratings)
    : ratings
      ? [{ id: 'primary', name: 'Modelo', ratings, color: '#C8FF00' }]
      : []

  const hasAnyMetric = normalizedSeries.some((s) =>
    RATING_METRICS.some(
      (m) =>
        typeof s.ratings?.[m.key] === 'number' &&
        Number.isFinite(s.ratings[m.key]) &&
        s.ratings[m.key] > 0,
    ),
  )

  if (!hasAnyMetric) {
    return (
      <div
        className={`flex h-64 flex-col items-center justify-center border border-dashed p-6 text-center ${
          isDark
            ? 'border-[#FFFFFF]/15 bg-[#FFFFFF]/[0.03] text-[#FFFFFF]/60'
            : 'border-[#0C0C0D]/15 bg-[#0C0C0D]/[0.03] text-[#636369]'
        }`}
      >
        <span className="font-mono-tech text-[11px] font-bold uppercase tracking-widest">
          Sem Telemetria 0–100
        </span>
        <p className="mt-2 max-w-xs text-xs opacity-80">
          As especificações numéricas deste calçado ainda estão na fila de extração do pipeline.
        </p>
      </div>
    )
  }

  const cx = size / 2
  const cy = size / 2 + 6
  const maxRadius = size * 0.31
  const count = RATING_METRICS.length
  const angleFor = (index) => -Math.PI / 2 + (index * 2 * Math.PI) / count

  const benchmarkRadius = 0.7 * maxRadius
  const benchmarkPoints = RATING_METRICS.map((_, idx) => {
    const p = polarToCartesian(cx, cy, benchmarkRadius, angleFor(idx))
    return `${p.x.toFixed(1)},${p.y.toFixed(1)}`
  }).join(' ')

  const gridStroke = isDark ? 'rgba(255,255,255,0.13)' : 'rgba(12,12,13,0.12)'

  return (
    <div className="flex w-full flex-col items-center justify-center">
      <svg
        viewBox={`-34 -16 ${size + 68} ${size + 32}`}
        className="w-full max-w-[380px] select-none"
        role="img"
        aria-label="Gráfico de radar biomecânico (0 a 100)"
      >
        {RINGS.map((ring) => {
          const r = (ring / 100) * maxRadius
          const pts = RATING_METRICS.map((_, idx) => {
            const p = polarToCartesian(cx, cy, r, angleFor(idx))
            return `${p.x.toFixed(1)},${p.y.toFixed(1)}`
          }).join(' ')
          return (
            <polygon
              key={ring}
              points={pts}
              fill="none"
              stroke={gridStroke}
              strokeWidth="1"
            />
          )
        })}

        {showBenchmark && (
          <polygon
            points={benchmarkPoints}
            fill="none"
            stroke={isDark ? 'rgba(200,255,0,0.35)' : 'rgba(12,12,13,0.3)'}
            strokeWidth="1"
            strokeDasharray="3 3"
          />
        )}

        {RATING_METRICS.map((metric, idx) => {
          const outer = polarToCartesian(cx, cy, maxRadius, angleFor(idx))
          const isAxisActive = highlightedMetric === metric.key
          return (
            <line
              key={metric.key}
              x1={cx}
              y1={cy}
              x2={outer.x}
              y2={outer.y}
              stroke={isAxisActive ? '#C8FF00' : gridStroke}
              strokeWidth={isAxisActive ? '1.8' : '1'}
            />
          )
        })}

        {normalizedSeries.map((entry, sIdx) => {
          const strokeColor = entry.color || RADAR_PALETTE[sIdx % RADAR_PALETTE.length]
          const isDimmed = focusedSeriesId && focusedSeriesId !== entry.id
          const isFocused = focusedSeriesId === entry.id

          const pts = RATING_METRICS.map((metric, idx) => {
            const raw = typeof entry.ratings?.[metric.key] === 'number' ? entry.ratings[metric.key] : 0
            const clamped = Math.max(0, Math.min(100, raw))
            const r = (clamped / 100) * maxRadius
            return polarToCartesian(cx, cy, r, angleFor(idx))
          })
          const polyStr = pts.map((p) => `${p.x.toFixed(1)},${p.y.toFixed(1)}`).join(' ')

          return (
            <motion.g
              key={entry.id}
              initial={shouldReduceMotion ? { opacity: 1 } : { opacity: 0, scale: 0.92 }}
              animate={{
                opacity: isDimmed ? 0.2 : 1,
                scale: isFocused ? 1.02 : 1,
              }}
              transition={{ duration: 0.22, ease: [0.23, 1, 0.32, 1] }}
              style={{ transformOrigin: `${cx}px ${cy}px` }}
            >
              <polygon
                points={polyStr}
                fill={strokeColor}
                fillOpacity={normalizedSeries.length > 1 ? (isFocused ? 0.3 : 0.14) : 0.34}
                stroke={normalizedSeries.length === 1 && !isDark ? '#0C0C0D' : strokeColor}
                strokeWidth={isFocused ? '2.6' : '2'}
                strokeLinejoin="round"
              />
              {pts.map((pt, idx) => {
                const mKey = RATING_METRICS[idx].key
                const activeDot = highlightedMetric === mKey
                return (
                  <circle
                    key={mKey}
                    cx={pt.x}
                    cy={pt.y}
                    r={activeDot ? '5.8' : '3.8'}
                    fill={strokeColor}
                    stroke="#0C0C0D"
                    strokeWidth="1.5"
                    style={{ transition: 'r 140ms var(--ease-out)' }}
                  />
                )
              })}
            </motion.g>
          )
        })}

        {RATING_METRICS.map((metric, idx) => {
          const angle = angleFor(idx)
          const labelRadius = maxRadius + 29
          const lp = polarToCartesian(cx, cy, labelRadius, angle)
          const cos = Math.cos(angle)
          const anchor = cos > 0.25 ? 'start' : cos < -0.25 ? 'end' : 'middle'
          const isAxisActive = highlightedMetric === metric.key

          const primaryVal =
            normalizedSeries.length === 1
              ? Math.max(0, Math.min(100, Number(normalizedSeries[0].ratings?.[metric.key]) || 0))
              : null

          return (
            <g
              key={metric.key}
              onPointerEnter={() => {
                setInternalMetric(metric.key)
                onHoverMetric?.(metric.key)
              }}
              onPointerLeave={() => {
                setInternalMetric(null)
                onHoverMetric?.(null)
              }}
              className="cursor-pointer"
            >
              <circle cx={lp.x} cy={lp.y} r="22" fill="transparent" />
              <text
                x={lp.x}
                y={primaryVal !== null ? lp.y - 5 : lp.y}
                textAnchor={anchor}
                dominantBaseline="central"
                className={`text-[10px] font-bold uppercase tracking-wider ${
                  isDark
                    ? isAxisActive
                      ? 'fill-[#C8FF00]'
                      : 'fill-[#FFFFFF]/80'
                    : isAxisActive
                      ? 'fill-[#0C0C0D]'
                      : 'fill-[#636369]'
                }`}
              >
                {metric.label}
              </text>
              {primaryVal !== null && (
                <text
                  x={lp.x}
                  y={lp.y + 10}
                  textAnchor={anchor}
                  dominantBaseline="central"
                  className={`font-mono-tech text-[11px] font-bold ${
                    isDark ? 'fill-[#C8FF00]' : 'fill-[#0C0C0D]'
                  }`}
                >
                  {primaryVal}
                </text>
              )}
            </g>
          )
        })}
      </svg>
    </div>
  )
}
