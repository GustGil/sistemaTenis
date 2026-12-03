import { useEffect, useMemo, useState } from 'react'
import { compareSneakers } from '../api/client'
import { RadarChart } from '../components/RadarChart'
import { RatingMeter } from '../components/RatingMeter'
import { SneakerImage } from '../components/SneakerImage'
import { useI18n } from '../i18n/useI18n.js'
import { formatMillimeters, formatPrice, getRatingMetrics, RADAR_PALETTE } from '../utils/format'

export function ComparePage({
  searchQuery,
  compareIds,
  onRemoveCompare,
  onClearCompare,
  onNavigate,
}) {
  const { lang, t } = useI18n()
  const ratingMetrics = getRatingMetrics(lang)
  const effectiveIds = useMemo(() => {
    const params = new URLSearchParams(searchQuery)
    const raw = params.get('ids')
    if (raw) {
      const parsed = raw
        .split(',')
        .map((s) => s.trim())
        .filter(Boolean)
      return Array.from(new Set(parsed)).slice(0, 4)
    }
    return Array.from(new Set(compareIds)).slice(0, 4)
  }, [searchQuery, compareIds])

  const [data, setData] = useState({
    sneakers: [],
    winners: {},
    overall_winner_id: '',
    suggested_pairs: [],
  })
  const [loading, setLoading] = useState(false)
  const [error, setError] = useState('')
  const [focusedShoeId, setFocusedShoeId] = useState(null)
  const [activeMetricKey, setActiveMetricKey] = useState(null)

  useEffect(() => {
    if (effectiveIds.length < 2) {
      setData({ sneakers: [], winners: {}, overall_winner_id: '', suggested_pairs: [] })
      setError('')
      return
    }

    let active = true
    setLoading(true)
    setError('')
    compareSneakers(effectiveIds)
      .then((res) => {
        if (!active) return
        setData({
          sneakers: Array.isArray(res?.sneakers) ? res.sneakers : [],
          winners: res?.attribute_winners || res?.winners || {},
          overall_winner_id: res?.overall_winner_id || '',
          suggested_pairs: Array.isArray(res?.suggested_pairs) ? res.suggested_pairs : [],
        })
      })
      .catch((err) => {
        if (!active) return
        setError(err.message || 'Erro ao comparar tênis')
      })
      .finally(() => {
        if (active) setLoading(false)
      })
    return () => {
      active = false
    }
  }, [effectiveIds])

  const radarSeries = useMemo(
    () =>
      data.sneakers.map((shoe, idx) => ({
        id: shoe.id,
        name: shoe.name,
        ratings: shoe.ratings,
        sneaker: shoe,
        color: RADAR_PALETTE[idx % RADAR_PALETTE.length],
      })),
    [data.sneakers]
  )

  return (
    <div className="min-h-screen bg-[#F4F4F0] pb-20">
      <section className="dark-surface bg-[#0C0C0D] px-4 py-10 text-[#FFFFFF] sm:px-8 lg:px-12">
        <div className="flex flex-wrap items-end justify-between gap-4">
          <div>
            <h1 className="font-display text-5xl font-black uppercase leading-[0.88] text-[#FFFFFF] sm:text-7xl">
              {lang === 'en' ? (
                <>
                  HEAD-TO-HEAD{' '}
                  <span className="font-editorial font-normal italic lowercase tracking-normal text-[#C8FF00]">
                    arena
                  </span>
                </>
              ) : (
                <>
                  CONFRONTO{' '}
                  <span className="font-editorial font-normal italic lowercase tracking-normal text-[#C8FF00]">
                    direto
                  </span>
                </>
              )}
            </h1>
          </div>

          <div className="flex flex-wrap items-center gap-2.5">
            {effectiveIds.length > 0 && (
              <button
                type="button"
                onClick={() => {
                  onClearCompare()
                  onNavigate('/compare')
                }}
                className="pressable border border-[#FFFFFF]/20 px-4 py-2.5 font-mono-tech text-xs text-[#FFFFFF]/75 hover:border-[#FFFFFF] hover:text-[#FFFFFF]"
              >
                {t('compare.clearArena')}
              </button>
            )}
            <button
              type="button"
              onClick={() => onNavigate('/sneakers')}
              className="pressable bg-[#C8FF00] px-5 py-2.5 font-mono-tech text-xs font-extrabold uppercase tracking-wider text-[#0C0C0D] hover:bg-[#B8EC00]"
            >
              + {lang === 'en' ? 'Select in Catalog' : 'Selecionar no Mural'}
            </button>
          </div>
        </div>
      </section>

      {effectiveIds.length < 2 ? (
        <div className="flex flex-col items-center justify-center bg-[#FFFFFF] px-6 py-24 text-center">
          <h2 className="font-editorial text-4xl text-[#0C0C0D]">
            {effectiveIds.length === 1 ? t('compare.needMoreTitle') : t('compare.emptyTitle')}
          </h2>
          <p className="mt-2 max-w-md text-sm text-[#636369]">
            {effectiveIds.length === 1 ? t('compare.needMoreDesc') : t('compare.emptyDesc')}
          </p>
          <button
            type="button"
            onClick={() => onNavigate('/sneakers')}
            className="pressable mt-6 bg-[#0C0C0D] px-6 py-3.5 font-mono-tech text-xs font-bold uppercase tracking-wider text-[#C8FF00]"
          >
            {t('compare.goToCatalog')} →
          </button>
        </div>
      ) : loading ? (
        <div className="h-96 animate-pulse bg-[#FFFFFF]" />
      ) : error ? (
        <div
          role="alert"
          className="m-6 flex items-center justify-between border border-red-300 bg-red-50 p-6 text-sm font-medium text-red-900"
        >
          <span>{error}</span>
          <button
            type="button"
            onClick={() => onNavigate('/sneakers')}
            className="pressable bg-[#0C0C0D] px-4 py-2 font-mono-tech text-xs font-bold uppercase text-[#FFFFFF]"
          >
            {t('detail.backToCatalog')}
          </button>
        </div>
      ) : (
        <div>
          <section className="dark-surface grid border-t border-[#FFFFFF]/12 bg-[#141417] text-[#FFFFFF] lg:grid-cols-12">
            <div className="border-b border-[#FFFFFF]/10 p-6 sm:p-10 lg:col-span-5 lg:border-r lg:border-b-0">
              <h2 className="font-editorial text-3xl text-[#FFFFFF] sm:text-4xl">
                {lang === 'en'
                  ? 'Isolate each biomechanical silhouette'
                  : 'Isole cada silhueta biomecânica'}
              </h2>
              <p className="mt-2 text-xs leading-relaxed text-[#FFFFFF]/60">
                {lang === 'en'
                  ? 'Hover or tap a model below to highlight its geometry over the other contenders.'
                  : 'Passe o cursor ou toque em um modelo abaixo para destacar sua geometria sobre os demais competidores.'}
              </p>

              <div className="mt-6 space-y-2">
                {radarSeries.map((entry) => {
                  const isFocused = focusedShoeId === entry.id
                  const isOverallWinner = data.overall_winner_id && data.overall_winner_id === entry.id
                  return (
                    <div
                      key={entry.id}
                      onPointerEnter={() => setFocusedShoeId(entry.id)}
                      onPointerLeave={() => setFocusedShoeId(null)}
                      className={`flex items-center justify-between gap-3 border px-4 py-3 transition-colors duration-150 ${
                        isFocused
                          ? 'border-[#C8FF00] bg-[#FFFFFF]/12'
                          : isOverallWinner
                            ? 'border-[#C8FF00]/60 bg-[#C8FF00]/[0.08]'
                            : 'border-[#FFFFFF]/10 bg-[#FFFFFF]/[0.04]'
                      }`}
                    >
                      <button
                        type="button"
                        onClick={() =>
                          setFocusedShoeId((prev) => (prev === entry.id ? null : entry.id))
                        }
                        className="flex min-w-0 flex-1 items-center gap-3 text-left"
                      >
                        <span
                          className="h-3 w-3 shrink-0"
                          style={{ backgroundColor: entry.color }}
                        />
                        <div className="h-9 w-12 shrink-0 overflow-hidden border border-white/15 bg-[#141417]">
                          <SneakerImage sneaker={entry.sneaker} alt={entry.name} />
                        </div>
                        <span className="font-display truncate text-xl font-bold uppercase text-[#FFFFFF]">
                          {entry.name}
                        </span>
                        {isOverallWinner && (
                          <span className="shrink-0 bg-[#C8FF00] px-2 py-0.5 font-mono-tech text-[10px] font-extrabold uppercase text-[#0C0C0D]">
                            ★ {lang === 'en' ? 'Best Choice' : 'Melhor Escolha'}
                          </span>
                        )}
                      </button>
                      <button
                        type="button"
                        onClick={() => onRemoveCompare(entry.id)}
                        aria-label={`Remover ${entry.name}`}
                        className="pressable inline-flex h-7 w-7 shrink-0 items-center justify-center bg-[#FFFFFF]/10 font-mono-tech text-xs text-[#FFFFFF]/70 hover:bg-[#FFFFFF]/25 hover:text-[#FFFFFF]"
                      >
                        ×
                      </button>
                    </div>
                  )
                })}
              </div>
            </div>

            <div className="flex items-center justify-center p-6 sm:p-10 lg:col-span-7">
              <RadarChart
                series={radarSeries}
                focusedSeriesId={focusedShoeId}
                activeMetricKey={activeMetricKey}
                onHoverMetric={setActiveMetricKey}
                theme="dark"
                size={350}
              />
            </div>
          </section>

          <div className="divide-y divide-[#0C0C0D]/12 bg-[#FFFFFF] md:hidden">
            <div className="space-y-3 p-5">
              <h3 className="font-mono-tech text-xs font-bold uppercase tracking-widest text-[#3A5200]">
                {lang === 'en' ? 'IDEAL FOR...' : 'TÊNIS IDEAL PARA...'}
              </h3>
              {data.sneakers.map((shoe) => {
                const isOverallWinner =
                  data.overall_winner_id && data.overall_winner_id === shoe.id
                return (
                  <div
                    key={shoe.id}
                    className={`border p-3 ${
                      isOverallWinner
                        ? 'border-[#0C0C0D] bg-[#C8FF00]/15'
                        : 'border-[#0C0C0D]/10 bg-[#F4F4F0]'
                    }`}
                  >
                    <div className="flex flex-wrap items-center justify-between gap-2">
                      <div className="flex items-center gap-2.5">
                        <div className="h-10 w-14 shrink-0 overflow-hidden border border-[#0C0C0D]/15 bg-[#141417]">
                          <SneakerImage sneaker={shoe} alt={shoe.name} />
                        </div>
                        <span className="font-display text-lg font-extrabold uppercase text-[#0C0C0D]">
                          {shoe.name}
                        </span>
                      </div>
                      {isOverallWinner && (
                        <span className="bg-[#0C0C0D] px-2 py-0.5 font-mono-tech text-[10px] font-bold uppercase text-[#C8FF00]">
                          ★ {lang === 'en' ? 'Best Choice' : 'Melhor Escolha'}
                        </span>
                      )}
                    </div>
                    <p className="mt-1 text-xs text-[#636369]">{shoe.ideal_for || '—'}</p>
                  </div>
                )
              })}
            </div>
            {ratingMetrics.map((metric) => {
              const winnerId = data.winners?.[metric.key]
              return (
                <div key={metric.key} className="p-5">
                  <h3 className="font-mono-tech text-xs font-bold uppercase tracking-widest text-[#0C0C0D]">
                    {metric.label}
                  </h3>
                  <div className="mt-3 space-y-3">
                    {data.sneakers.map((shoe) => {
                      const isWinner = winnerId && winnerId === shoe.id
                      return (
                        <RatingMeter
                          key={shoe.id}
                          label={isWinner ? `${shoe.name} · ${lang === 'en' ? 'LEADER' : 'LÍDER'}` : shoe.name}
                          value={shoe.ratings?.[metric.key]}
                          isWinner={Boolean(isWinner)}
                          compact
                        />
                      )
                    })}
                  </div>
                </div>
              )
            })}
          </div>

          <div className="hidden overflow-x-auto border-b border-[#0C0C0D]/12 bg-[#FFFFFF] md:block">
            <table className="w-full min-w-[720px] border-collapse text-left">
              <thead>
                <tr className="border-b border-[#0C0C0D]/12 bg-[#F4F4F0]">
                  <th className="w-52 p-5 font-mono-tech text-[11px] font-bold uppercase tracking-widest text-[#636369]">
                    {lang === 'en' ? 'ATTRIBUTE' : 'ATRIBUTO'}
                  </th>
                  {data.sneakers.map((shoe, idx) => {
                    const color = RADAR_PALETTE[idx % RADAR_PALETTE.length]
                    const isOverallWinner =
                      data.overall_winner_id && data.overall_winner_id === shoe.id
                    return (
                      <th
                        key={shoe.id}
                        onPointerEnter={() => setFocusedShoeId(shoe.id)}
                        onPointerLeave={() => setFocusedShoeId(null)}
                        className={`border-l border-[#0C0C0D]/10 p-5 align-top ${
                          isOverallWinner ? 'bg-[#C8FF00]/15' : ''
                        }`}
                      >
                        <div className="mb-3 aspect-[16/10] w-full overflow-hidden border border-[#0C0C0D]/10 bg-[#141417]">
                          <SneakerImage sneaker={shoe} alt={shoe.name} />
                        </div>
                        <div className="flex flex-wrap items-center justify-between gap-2">
                          <div className="flex items-center gap-2">
                            <span className="h-2.5 w-2.5" style={{ backgroundColor: color }} />
                            <span className="font-mono-tech text-[10px] font-bold uppercase tracking-wider text-[#636369]">
                              {shoe.brand || 'SPEC'}
                            </span>
                          </div>
                          {isOverallWinner && (
                            <span className="bg-[#0C0C0D] px-2 py-0.5 font-mono-tech text-[10px] font-extrabold uppercase text-[#C8FF00]">
                              ★ {lang === 'en' ? 'Best Choice' : 'Melhor Escolha'}
                            </span>
                          )}
                        </div>
                        <button
                          type="button"
                          onClick={() => onNavigate(`/sneakers/${shoe.id}`)}
                          className="font-display mt-1 text-left text-2xl font-extrabold uppercase leading-tight text-[#0C0C0D] hover:underline"
                        >
                          {shoe.name}
                        </button>
                      </th>
                    )
                  })}
                </tr>
              </thead>
              <tbody className="divide-y divide-[#0C0C0D]/10 text-sm">
                <tr>
                  <td className="bg-[#F4F4F0]/50 p-5 font-mono-tech text-xs font-bold uppercase text-[#636369]">
                    {t('compare.rowPrice')}
                  </td>
                  {data.sneakers.map((shoe) => (
                    <td
                      key={shoe.id}
                      className="border-l border-[#0C0C0D]/10 p-5 font-mono-tech font-bold text-[#0C0C0D]"
                    >
                      {formatPrice(shoe, lang)}
                    </td>
                  ))}
                </tr>

                {ratingMetrics.map((metric) => {
                  const winnerId = data.winners?.[metric.key]
                  return (
                    <tr
                      key={metric.key}
                      onPointerEnter={() => setActiveMetricKey(metric.key)}
                      onPointerLeave={() => setActiveMetricKey(null)}
                    >
                      <td className="bg-[#F4F4F0]/50 p-5 font-mono-tech text-xs font-bold uppercase text-[#636369]">
                        {metric.label}
                      </td>
                      {data.sneakers.map((shoe) => {
                        const isWinner = winnerId && winnerId === shoe.id
                        return (
                          <td
                            key={shoe.id}
                            className={`border-l border-[#0C0C0D]/10 p-5 ${
                              isWinner ? 'bg-[#C8FF00]/18' : ''
                            }`}
                          >
                            <RatingMeter
                              label={
                                isWinner
                                  ? lang === 'en'
                                    ? 'LEADER'
                                    : 'LÍDER'
                                  : lang === 'en'
                                    ? 'INDEX'
                                    : 'ÍNDICE'
                              }
                              value={shoe.ratings?.[metric.key]}
                              isWinner={Boolean(isWinner)}
                              isHighlighted={activeMetricKey === metric.key}
                              compact
                            />
                          </td>
                        )
                      })}
                    </tr>
                  )
                })}

                <tr>
                  <td className="bg-[#F4F4F0]/50 p-5 font-mono-tech text-xs font-bold uppercase text-[#636369]">
                    {lang === 'en' ? 'Compound / Foam' : 'Composto / Espuma'}
                  </td>
                  {data.sneakers.map((shoe) => (
                    <td
                      key={shoe.id}
                      className="border-l border-[#0C0C0D]/10 p-5 text-xs font-semibold text-[#0C0C0D]"
                    >
                      {shoe.technical_specs?.cushioning_technology || '—'}
                    </td>
                  ))}
                </tr>

                <tr>
                  <td className="bg-[#F4F4F0]/50 p-5 font-mono-tech text-xs font-bold uppercase text-[#636369]">
                    {lang === 'en' ? 'Foam Stack' : 'Altura de Espuma'}
                  </td>
                  {data.sneakers.map((shoe) => (
                    <td
                      key={shoe.id}
                      className="border-l border-[#0C0C0D]/10 p-5 font-mono-tech text-xs font-bold text-[#0C0C0D]"
                    >
                      {formatMillimeters(shoe.dimensions?.foam_height_mm)}
                    </td>
                  ))}
                </tr>

                <tr>
                  <td className="bg-[#F4F4F0]/50 p-5 font-mono-tech text-xs font-bold uppercase text-[#3A5200]">
                    {lang === 'en' ? 'Ideal For...' : 'Tênis ideal para...'}
                  </td>
                  {data.sneakers.map((shoe) => (
                    <td
                      key={shoe.id}
                      className="border-l border-[#0C0C0D]/10 p-5 text-xs leading-relaxed text-[#0C0C0D]"
                    >
                      {shoe.ideal_for || '—'}
                    </td>
                  ))}
                </tr>
              </tbody>
            </table>
          </div>

          {data.suggested_pairs.length > 0 && (
            <section className="border-b border-[#0C0C0D]/12 bg-[#FFFFFF] px-6 py-8 sm:px-10">
              <div className="flex flex-wrap items-center justify-between gap-2 border-b border-[#0C0C0D]/10 pb-3">
                <h2 className="font-mono-tech text-xs font-bold uppercase tracking-[0.18em] text-[#0C0C0D]">
                  {lang === 'en' ? 'RECOMMENDED COMPARISONS' : 'COMPARAÇÕES RECOMENDADAS'}
                </h2>
                <span className="font-mono-tech text-[10px] text-[#636369]">
                  {lang === 'en'
                    ? 'Add up to 4 models to the arena'
                    : 'Adicione até 4 modelos na arena'}
                </span>
              </div>
              <div className="mt-5 grid gap-4 sm:grid-cols-2 lg:grid-cols-3">
                {data.suggested_pairs.map((pair) => {
                  const nextIds =
                    effectiveIds.length < 4
                      ? [...effectiveIds, pair.id]
                      : [...effectiveIds.slice(0, 3), pair.id]
                  return (
                    <article
                      key={pair.id}
                      className="flex flex-col justify-between border border-[#0C0C0D]/12 bg-[#F4F4F0] p-4"
                    >
                      <div>
                        <div className="mb-3 aspect-[16/10] w-full overflow-hidden border border-[#0C0C0D]/10 bg-[#141417]">
                          <SneakerImage sneaker={pair} alt={pair.name} />
                        </div>
                        <span className="font-mono-tech text-[10px] font-bold uppercase tracking-wider text-[#636369]">
                          {pair.brand || 'MODEL'}
                        </span>
                        <h3 className="font-display mt-1 text-xl font-extrabold uppercase text-[#0C0C0D]">
                          {pair.name}
                        </h3>
                        {pair.ideal_for && (
                          <p className="mt-1.5 text-xs text-[#636369]">{pair.ideal_for}</p>
                        )}
                      </div>
                      <div className="mt-4 flex items-center justify-between gap-2 border-t border-[#0C0C0D]/10 pt-3">
                        <span className="font-mono-tech text-xs font-bold text-[#0C0C0D]">
                          {pair.price || '—'}
                        </span>
                        <button
                          type="button"
                          onClick={() => onNavigate(`/compare?ids=${nextIds.join(',')}`)}
                          className="pressable bg-[#0C0C0D] px-3 py-1.5 font-mono-tech text-[11px] font-bold uppercase text-[#C8FF00]"
                        >
                          {effectiveIds.length < 4
                            ? lang === 'en'
                              ? '+ Add to Arena'
                              : '+ Adicionar à Arena'
                            : lang === 'en'
                              ? 'Swap & Compare'
                              : 'Trocar & Comparar'}
                        </button>
                      </div>
                    </article>
                  )
                })}
              </div>
            </section>
          )}
        </div>
      )}
    </div>
  )
}
