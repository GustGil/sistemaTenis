import { useCallback, useEffect, useMemo, useRef, useState } from 'react'
import { getSneakerModalities, listSneakers } from '../api/client'
import { SneakerCard } from '../components/SneakerCard'
import { useI18n } from '../i18n/useI18n.js'
import { computeAverageRating, getRatingMetrics, RATING_METRICS } from '../utils/format'

const MODALITY_ICONS = {
  road_running: '🏃',
  trail_running: '⛰️',
  basketball: '🏀',
  training_gym: '🏋️',
  tennis_court: '🎾',
  volleyball: '🏐',
  casual_daily: '👟',
}

const INITIAL_FILTERS = {
  modality: '',
  search: '',
  category: '',
  brand: '',
  minPriceBrl: '',
  maxPriceBrl: '',
  min_cushioning: 0,
  min_grip: 0,
  min_comfort: 0,
  min_weight: 0,
  min_durability: 0,
  page: 1,
}

function parseFiltersFromSearch(search) {
  const params = new URLSearchParams(search)
  const toNum = (key, fallback = 0) => {
    const raw = params.get(key)
    if (!raw) return fallback
    const n = Number(raw)
    return Number.isFinite(n) ? n : fallback
  }
  const minCents = params.get('min_price_cents')
  const maxCents = params.get('max_price_cents')

  return {
    modality: params.get('modality') || '',
    search: params.get('search') || '',
    category: params.get('category') || '',
    brand: params.get('brand') || '',
    minPriceBrl: minCents ? String(Math.round(Number(minCents) / 100)) : '',
    maxPriceBrl: maxCents ? String(Math.round(Number(maxCents) / 100)) : '',
    min_cushioning: toNum('min_cushioning', 0),
    min_grip: toNum('min_grip', 0),
    min_comfort: toNum('min_comfort', 0),
    min_weight: toNum('min_weight', 0),
    min_durability: toNum('min_durability', 0),
    page: Math.max(1, toNum('page', 1)),
  }
}

function buildSearchParams(activeFilters) {
  const params = new URLSearchParams()
  if (activeFilters.modality.trim()) params.set('modality', activeFilters.modality.trim())
  if (activeFilters.search.trim()) params.set('search', activeFilters.search.trim())
  if (activeFilters.category.trim()) params.set('category', activeFilters.category.trim())
  if (activeFilters.brand.trim()) params.set('brand', activeFilters.brand.trim())
  if (activeFilters.minPriceBrl !== '') {
    params.set(
      'min_price_cents',
      String(Math.max(0, Math.round(Number(activeFilters.minPriceBrl) * 100))),
    )
  }
  if (activeFilters.maxPriceBrl !== '') {
    params.set(
      'max_price_cents',
      String(Math.max(0, Math.round(Number(activeFilters.maxPriceBrl) * 100))),
    )
  }
  for (const m of RATING_METRICS) {
    const val = activeFilters[`min_${m.key}`]
    if (val > 0) params.set(`min_${m.key}`, String(val))
  }
  if (activeFilters.page > 1) params.set('page', String(activeFilters.page))
  return params.toString()
}

export function CatalogPage({
  searchQuery,
  compareIds,
  onToggleCompare,
  onInspectSneaker,
  onNavigate,
}) {
  const [filters, setFilters] = useState(() => parseFiltersFromSearch(searchQuery))
  const [nameQuery, setNameQuery] = useState(() => parseFiltersFromSearch(searchQuery).search)
  const [modalities, setModalities] = useState([])
  const [sortBy, setSortBy] = useState('default')
  const [sidebarOpen, setSidebarOpen] = useState(true)
  const [mobileFiltersOpen, setMobileFiltersOpen] = useState(false)
  const [items, setItems] = useState([])
  const [meta, setMeta] = useState({ page: 1, limit: 16, total: 0 })
  const [loading, setLoading] = useState(true)
  const [error, setError] = useState('')
  const requestSeqRef = useRef(0)

  useEffect(() => {
    const parsed = parseFiltersFromSearch(searchQuery)
    setFilters(parsed)
    setNameQuery(parsed.search)
  }, [searchQuery])

  useEffect(() => {
    let active = true
    getSneakerModalities()
      .then((list) => {
        if (active && Array.isArray(list)) setModalities(list)
      })
      .catch(() => {})
    return () => {
      active = false
    }
  }, [])

  const priceRangeInvalid =
    filters.minPriceBrl !== '' &&
    filters.maxPriceBrl !== '' &&
    Number(filters.minPriceBrl) > Number(filters.maxPriceBrl)

  const fetchCatalog = useCallback(async (activeFilters) => {
    const seq = ++requestSeqRef.current
    setLoading(true)
    setError('')
    try {
      const apiParams = {
        modality: activeFilters.modality.trim() || undefined,
        search: activeFilters.search.trim() || undefined,
        category: activeFilters.category.trim() || undefined,
        brand: activeFilters.brand.trim() || undefined,
        min_price_cents:
          activeFilters.minPriceBrl !== ''
            ? Math.max(0, Math.round(Number(activeFilters.minPriceBrl) * 100))
            : undefined,
        max_price_cents:
          activeFilters.maxPriceBrl !== ''
            ? Math.max(0, Math.round(Number(activeFilters.maxPriceBrl) * 100))
            : undefined,
        min_cushioning: activeFilters.min_cushioning > 0 ? activeFilters.min_cushioning : undefined,
        min_grip: activeFilters.min_grip > 0 ? activeFilters.min_grip : undefined,
        min_comfort: activeFilters.min_comfort > 0 ? activeFilters.min_comfort : undefined,
        min_weight: activeFilters.min_weight > 0 ? activeFilters.min_weight : undefined,
        min_durability: activeFilters.min_durability > 0 ? activeFilters.min_durability : undefined,
        page: activeFilters.page,
        limit: 16,
      }
      const res = await listSneakers(apiParams)
      if (seq !== requestSeqRef.current) return
      setItems(res.items)
      setMeta(res.meta)
    } catch (err) {
      if (seq !== requestSeqRef.current) return
      setError(err.message || 'Erro ao carregar catálogo de tênis')
    } finally {
      if (seq === requestSeqRef.current) {
        setLoading(false)
      }
    }
  }, [])

  useEffect(() => {
    if (priceRangeInvalid) return
    const qs = buildSearchParams(filters)
    const nextUrl = qs ? `/sneakers?${qs}` : '/sneakers'
    if (`${window.location.pathname}${window.location.search}` !== nextUrl) {
      window.history.replaceState({}, '', nextUrl)
    }
    const timer = setTimeout(() => {
      fetchCatalog(filters)
    }, 260)
    return () => clearTimeout(timer)
  }, [filters, priceRangeInvalid, fetchCatalog])

  const updateFilter = (patch) => {
    setFilters((prev) => ({ ...prev, ...patch, page: patch.page ?? 1 }))
  }

  const clearFilters = () => {
    setFilters(INITIAL_FILTERS)
    setNameQuery('')
    setSortBy('default')
    onNavigate('/sneakers')
  }

  const displayedItems = useMemo(() => {
    const q = nameQuery.trim().toLowerCase()
    let list = q
      ? items.filter((s) =>
          `${s.name || ''} ${s.brand || ''} ${s.technical_specs?.cushioning_technology || ''}`
            .toLowerCase()
            .includes(q),
        )
      : items

    if (sortBy === 'default') return list
    const copy = [...list]
    if (sortBy === 'rating_desc') {
      return copy.sort(
        (a, b) => (computeAverageRating(b.ratings) ?? -1) - (computeAverageRating(a.ratings) ?? -1),
      )
    }
    if (sortBy === 'price_asc') {
      return copy.sort(
        (a, b) =>
          (a.price_cents > 0 ? a.price_cents : Number.MAX_SAFE_INTEGER) -
          (b.price_cents > 0 ? b.price_cents : Number.MAX_SAFE_INTEGER),
      )
    }
    if (sortBy === 'cushioning_desc') {
      return copy.sort((a, b) => (b.ratings?.cushioning ?? -1) - (a.ratings?.cushioning ?? -1))
    }
    if (sortBy === 'weight_desc') {
      return copy.sort((a, b) => (b.ratings?.weight ?? -1) - (a.ratings?.weight ?? -1))
    }
    return copy
  }, [items, nameQuery, sortBy])

  const { lang, t } = useI18n()
  const ratingMetrics = getRatingMetrics(lang)
  const quickChips = useMemo(
    () => [
      { key: 'min_cushioning', label: `${t('metrics.cushioningShort')} ≥ 80`, val: 80 },
      { key: 'min_weight', label: `${t('metrics.weightShort')} ≥ 80`, val: 80 },
      { key: 'min_grip', label: `${t('metrics.gripShort')} ≥ 80`, val: 80 },
      { key: 'min_durability', label: `${t('metrics.durabilityShort')} ≥ 80`, val: 80 },
    ],
    [t],
  )
  const totalPages = Math.max(1, Math.ceil((meta.total || 0) / (meta.limit || 16)))

  return (
    <div className="min-h-screen bg-[#F4F4F0] pb-28">
      {/* Cabeçalho Full-Bleed estilo Nike Footwear Wall */}
      <section className="border-b border-[#0C0C0D]/12 bg-[#FFFFFF] px-4 py-8 sm:px-8 lg:px-12">
        <div className="flex flex-col justify-between gap-4 md:flex-row md:items-end">
          <div>
            <span className="font-mono-tech text-[11px] font-bold uppercase tracking-[0.2em] text-[#3A5200]">
              FOOTWEAR WALL //{' '}
              {loading
                ? lang === 'en'
                  ? 'SYNCING'
                  : 'SINCRONIZANDO'
                : `${meta.total ?? items.length} ${lang === 'en' ? 'PAIRS' : 'PARES'}`}
            </span>
            <h1 className="font-display mt-1 text-5xl font-black uppercase leading-[0.88] text-[#0C0C0D] sm:text-7xl">
              {lang === 'en' ? (
                <>
                  ENGINEERING{' '}
                  <span className="font-editorial font-normal italic lowercase tracking-normal">
                    wall
                  </span>
                </>
              ) : (
                <>
                  MURAL DE{' '}
                  <span className="font-editorial font-normal italic lowercase tracking-normal">
                    engenharia
                  </span>
                </>
              )}
            </h1>
          </div>

          {/* Barra de controle Nike Wall: busca rápida + ocultar filtros + ordenar */}
          <div className="flex flex-wrap items-center gap-2.5">
            <input
              type="search"
              value={nameQuery}
              onChange={(e) => {
                const v = e.target.value
                setNameQuery(v)
                updateFilter({ search: v })
              }}
              placeholder={t('catalog.searchPlaceholder')}
              aria-label={t('catalog.searchPlaceholder')}
              className="w-48 border border-[#0C0C0D]/15 bg-[#F4F4F0] px-3.5 py-2 text-xs text-[#0C0C0D] placeholder:text-[#636369] focus:border-[#0C0C0D] focus:bg-[#FFFFFF] focus:outline-none sm:w-56"
            />

            <button
              type="button"
              onClick={() => setSidebarOpen((v) => !v)}
              className="pressable hidden border border-[#0C0C0D]/15 bg-[#FFFFFF] px-3.5 py-2 font-mono-tech text-xs font-semibold text-[#0C0C0D] hover:border-[#0C0C0D] lg:inline-flex"
            >
              {sidebarOpen
                ? lang === 'en'
                  ? 'Hide Filters'
                  : 'Ocultar Filtros'
                : lang === 'en'
                  ? 'Show Filters'
                  : 'Mostrar Filtros'}
            </button>

            <button
              type="button"
              aria-expanded={mobileFiltersOpen}
              aria-controls="wall-filters"
              onClick={() => setMobileFiltersOpen((v) => !v)}
              className="pressable bg-[#0C0C0D] px-4 py-2 font-mono-tech text-xs font-bold uppercase text-[#C8FF00] lg:hidden"
            >
              {mobileFiltersOpen
                ? lang === 'en'
                  ? 'Close Filters'
                  : 'Fechar Filtros'
                : lang === 'en'
                  ? 'Filters'
                  : 'Filtros'}
            </button>

            <select
              aria-label={t('catalog.sortLabel')}
              value={sortBy}
              onChange={(e) => setSortBy(e.target.value)}
              className="border border-[#0C0C0D]/15 bg-[#FFFFFF] px-3.5 py-2 font-mono-tech text-xs font-semibold text-[#0C0C0D] focus:border-[#0C0C0D] focus:outline-none"
            >
              <option value="default">
                {t('catalog.sortLabel')}: {t('catalog.sortFeatured')}
              </option>
              <option value="rating_desc">{t('catalog.sortRatingDesc')}</option>
              <option value="price_asc">{t('catalog.sortPriceAsc')}</option>
              <option value="cushioning_desc">
                {lang === 'en' ? 'Highest Cushioning' : 'Maior Amortecimento'}
              </option>
              <option value="weight_desc">{lang === 'en' ? 'Lightest' : 'Mais Leve'}</option>
            </select>
          </div>
        </div>

        {/* Chips rápidos */}
        <div className="mt-5 flex flex-wrap items-center gap-2 border-t border-[#0C0C0D]/10 pt-4">
          {quickChips.map((chip) => {
            const active = filters[chip.key] >= chip.val
            return (
              <button
                key={chip.key}
                type="button"
                aria-pressed={active}
                onClick={() => updateFilter({ [chip.key]: active ? 0 : chip.val })}
                className={`pressable px-3.5 py-1.5 font-mono-tech text-[11px] font-bold uppercase tracking-wider ${
                  active
                    ? 'bg-[#0C0C0D] text-[#C8FF00]'
                    : 'bg-[#F4F4F0] text-[#0C0C0D] hover:bg-[#0C0C0D]/10'
                }`}
              >
                {chip.label}
              </button>
            )
          })}
        </div>

        {/* Barra Busca por Modalidade + Ações Rápidas */}
        {modalities.length > 0 && (
          <div className="mt-5 border-t border-[#0C0C0D]/10 pt-4">
            <div className="mb-3 flex flex-wrap items-center justify-between gap-2">
              <span className="font-mono-tech text-[10px] font-bold uppercase tracking-[0.2em] text-[#636369]">
                {lang === 'en' ? 'BROWSE BY MODALITY' : 'BUSCA POR MODALIDADE'}
              </span>
              <div className="flex flex-wrap items-center gap-2">
                {compareIds.length >= 2 && (
                  <button
                    type="button"
                    onClick={() => onNavigate(`/compare?ids=${compareIds.join(',')}`)}
                    className="pressable bg-[#0C0C0D] px-3 py-1.5 font-mono-tech text-[11px] font-bold uppercase text-[#C8FF00]"
                  >
                    {lang === 'en'
                      ? `Compare (${compareIds.length})`
                      : `Comparar (${compareIds.length})`}
                  </button>
                )}
                <button
                  type="button"
                  onClick={() => onNavigate('/chat')}
                  className="pressable border border-[#0C0C0D]/20 bg-[#F4F4F0] px-3 py-1.5 font-mono-tech text-[11px] font-bold uppercase text-[#0C0C0D] hover:border-[#0C0C0D]"
                >
                  {lang === 'en' ? 'Ask AI Recommender ↗' : 'Perguntar ao Recomendador IA ↗'}
                </button>
              </div>
            </div>
            <div className="flex flex-wrap gap-2">
              <button
                type="button"
                onClick={() => updateFilter({ modality: '' })}
                className={`pressable inline-flex items-center gap-2 border px-3.5 py-2 text-xs font-semibold transition ${
                  !filters.modality
                    ? 'border-[#0C0C0D] bg-[#0C0C0D] text-[#C8FF00]'
                    : 'border-[#0C0C0D]/15 bg-[#F4F4F0] text-[#0C0C0D] hover:border-[#0C0C0D]'
                }`}
              >
                <span>✦</span>
                <span>{lang === 'en' ? 'All' : 'Todas'}</span>
              </button>
              {modalities.map((m) => {
                const active = filters.modality === m.slug
                return (
                  <button
                    key={m.slug}
                    type="button"
                    onClick={() => updateFilter({ modality: active ? '' : m.slug })}
                    className={`pressable inline-flex items-center gap-2 border px-3.5 py-2 text-xs font-semibold transition ${
                      active
                        ? 'border-[#0C0C0D] bg-[#0C0C0D] text-[#C8FF00]'
                        : 'border-[#0C0C0D]/15 bg-[#FFFFFF] text-[#0C0C0D] hover:border-[#0C0C0D]'
                    }`}
                  >
                    <span>{MODALITY_ICONS[m.slug] || '👟'}</span>
                    <span>{m.label}</span>
                    <span
                      className={`px-1.5 py-0.5 font-mono-tech text-[10px] ${
                        active ? 'bg-[#C8FF00]/20 text-[#C8FF00]' : 'bg-[#F4F4F0] text-[#636369]'
                      }`}
                    >
                      {m.count}
                    </span>
                  </button>
                )
              })}
            </div>
          </div>
        )}
      </section>

      {/* Corpo Full-Bleed: Coluna de filtros + Mural em grade de 1px */}
      <div className="grid lg:grid-cols-12">
        {/* Rail de Filtros */}
        <aside
          id="wall-filters"
          aria-label="Parâmetros técnicos"
          className={`border-b border-[#0C0C0D]/12 bg-[#FFFFFF] p-6 lg:border-r lg:border-b-0 ${
            mobileFiltersOpen ? 'block' : 'hidden'
          } ${sidebarOpen ? 'lg:col-span-3 lg:block' : 'lg:hidden'}`}
        >
          <div className="sticky top-20 space-y-5">
            <div className="flex items-center justify-between border-b border-[#0C0C0D]/10 pb-3">
              <span className="font-mono-tech text-xs font-bold uppercase tracking-widest text-[#0C0C0D]">
                {lang === 'en' ? 'PARAMETERS' : 'PARÂMETROS'}
              </span>
              <button
                type="button"
                onClick={clearFilters}
                className="pressable font-mono-tech text-[11px] font-bold uppercase text-[#3A5200] underline"
              >
                {t('catalog.clearFilters')}
              </button>
            </div>

            <div>
              <label
                htmlFor="f-brand"
                className="block font-mono-tech text-[10px] font-bold uppercase tracking-widest text-[#636369]"
              >
                {t('compare.rowBrand')}
              </label>
              <input
                id="f-brand"
                type="text"
                value={filters.brand}
                onChange={(e) => updateFilter({ brand: e.target.value })}
                placeholder="Ex.: Nike, Asics..."
                className="mt-1.5 w-full border border-[#0C0C0D]/15 bg-[#F4F4F0] px-3 py-2 text-sm text-[#0C0C0D] focus:border-[#0C0C0D] focus:bg-[#FFFFFF] focus:outline-none"
              />
            </div>

            <div>
              <label
                htmlFor="f-cat"
                className="block font-mono-tech text-[10px] font-bold uppercase tracking-widest text-[#636369]"
              >
                {lang === 'en' ? 'Category' : 'Categoria'}
              </label>
              <input
                id="f-cat"
                type="text"
                value={filters.category}
                onChange={(e) => updateFilter({ category: e.target.value })}
                placeholder="Ex.: Running..."
                className="mt-1.5 w-full border border-[#0C0C0D]/15 bg-[#F4F4F0] px-3 py-2 text-sm text-[#0C0C0D] focus:border-[#0C0C0D] focus:bg-[#FFFFFF] focus:outline-none"
              />
            </div>

            <div className="grid grid-cols-2 gap-2">
              <div>
                <label
                  htmlFor="f-minp"
                  className="block font-mono-tech text-[10px] font-bold uppercase text-[#636369]"
                >
                  {lang === 'en' ? 'Min (R$)' : 'Mín (R$)'}
                </label>
                <input
                  id="f-minp"
                  type="number"
                  min="0"
                  value={filters.minPriceBrl}
                  onChange={(e) => updateFilter({ minPriceBrl: e.target.value })}
                  placeholder="0"
                  className="mt-1.5 w-full border border-[#0C0C0D]/15 bg-[#F4F4F0] px-2.5 py-2 font-mono-tech text-sm text-[#0C0C0D] focus:border-[#0C0C0D] focus:bg-[#FFFFFF] focus:outline-none"
                />
              </div>
              <div>
                <label
                  htmlFor="f-maxp"
                  className="block font-mono-tech text-[10px] font-bold uppercase text-[#636369]"
                >
                  {lang === 'en' ? 'Max (R$)' : 'Máx (R$)'}
                </label>
                <input
                  id="f-maxp"
                  type="number"
                  min="0"
                  value={filters.maxPriceBrl}
                  onChange={(e) => updateFilter({ maxPriceBrl: e.target.value })}
                  placeholder="2000"
                  className="mt-1.5 w-full border border-[#0C0C0D]/15 bg-[#F4F4F0] px-2.5 py-2 font-mono-tech text-sm text-[#0C0C0D] focus:border-[#0C0C0D] focus:bg-[#FFFFFF] focus:outline-none"
                />
              </div>
            </div>

            {priceRangeInvalid && (
              <p role="alert" className="bg-red-50 p-2.5 text-xs font-medium text-red-800">
                {lang === 'en'
                  ? 'Minimum price exceeds maximum price.'
                  : 'O preço mínimo supera o máximo.'}
              </p>
            )}

            <div className="space-y-3 border-t border-[#0C0C0D]/10 pt-4">
              <div className="font-mono-tech text-[10px] font-bold uppercase tracking-widest text-[#0C0C0D]">
                {lang === 'en' ? 'BIOMECHANICAL FLOOR (0–100)' : 'PISO BIOMECÂNICO (0–100)'}
              </div>
              {ratingMetrics.map((metric) => {
                const field = `min_${metric.key}`
                const val = filters[field]
                return (
                  <div key={metric.key}>
                    <div className="flex items-center justify-between text-xs">
                      <label htmlFor={field} className="text-[#636369]">
                        {metric.label}
                      </label>
                      <span className="font-mono-tech font-bold text-[#0C0C0D]">
                        {val > 0 ? `≥ ${val}` : '—'}
                      </span>
                    </div>
                    <input
                      id={field}
                      type="range"
                      min="0"
                      max="100"
                      step="5"
                      value={val}
                      onChange={(e) => updateFilter({ [field]: Number(e.target.value) })}
                      className="mt-1 w-full accent-[#0C0C0D]"
                    />
                  </div>
                )
              })}
            </div>
          </div>
        </aside>

        {/* Mural de Cards */}
        <section className={sidebarOpen ? 'lg:col-span-9' : 'lg:col-span-12'}>
          {error && (
            <div
              role="alert"
              className="m-6 flex items-center justify-between border border-red-300 bg-red-50 px-4 py-3 text-sm font-medium text-red-900"
            >
              <span>{error}</span>
              <button
                type="button"
                onClick={() => fetchCatalog(filters)}
                className="pressable font-mono-tech text-xs font-bold uppercase text-red-800 underline"
              >
                Repetir
              </button>
            </div>
          )}

          {loading ? (
            <div
              className={`grid gap-px bg-[#0C0C0D]/10 ${
                sidebarOpen ? 'sm:grid-cols-2 xl:grid-cols-3' : 'sm:grid-cols-2 lg:grid-cols-4'
              }`}
            >
              {[1, 2, 3, 4, 5, 6].map((idx) => (
                <div key={idx} className="h-80 animate-pulse bg-[#FFFFFF]" />
              ))}
            </div>
          ) : displayedItems.length === 0 ? (
            <div className="flex flex-col items-center justify-center bg-[#FFFFFF] px-6 py-24 text-center">
              <p className="font-editorial text-4xl text-[#0C0C0D]">{t('catalog.emptyTitle')}</p>
              <p className="mt-2 text-sm text-[#636369]">{t('catalog.emptyDesc')}</p>
              <button
                type="button"
                onClick={clearFilters}
                className="pressable mt-6 bg-[#0C0C0D] px-6 py-3 font-mono-tech text-xs font-bold uppercase tracking-wider text-[#C8FF00]"
              >
                {t('catalog.clearFilters')}
              </button>
            </div>
          ) : (
            <>
              <div
                className={`grid gap-px border-b border-[#0C0C0D]/12 bg-[#0C0C0D]/12 ${
                  sidebarOpen ? 'sm:grid-cols-2 xl:grid-cols-3' : 'sm:grid-cols-2 lg:grid-cols-4'
                }`}
              >
                {displayedItems.map((sneaker) => (
                  <SneakerCard
                    key={sneaker.id}
                    sneaker={sneaker}
                    isSelected={compareIds.includes(sneaker.id)}
                    onToggleCompare={onToggleCompare}
                    onInspect={onInspectSneaker}
                    onOpenDetail={(id) => onNavigate(`/sneakers/${id}`)}
                  />
                ))}
              </div>

              {totalPages > 1 && (
                <div className="flex items-center justify-between px-6 py-8">
                  <button
                    type="button"
                    disabled={filters.page <= 1}
                    onClick={() => updateFilter({ page: filters.page - 1 })}
                    className="pressable border border-[#0C0C0D]/20 bg-[#FFFFFF] px-5 py-2.5 font-mono-tech text-xs font-bold uppercase text-[#0C0C0D] disabled:opacity-35"
                  >
                    ← {t('catalog.prevPage')}
                  </button>
                  <span className="font-mono-tech text-xs font-bold text-[#636369]">
                    {lang === 'en' ? 'PAGE' : 'PÁGINA'} {filters.page} / {totalPages}
                  </span>
                  <button
                    type="button"
                    disabled={filters.page >= totalPages}
                    onClick={() => updateFilter({ page: filters.page + 1 })}
                    className="pressable border border-[#0C0C0D]/20 bg-[#FFFFFF] px-5 py-2.5 font-mono-tech text-xs font-bold uppercase text-[#0C0C0D] disabled:opacity-35"
                  >
                    {t('catalog.nextPage')} →
                  </button>
                </div>
              )}
            </>
          )}
        </section>
      </div>
    </div>
  )
}
