import { useCallback, useEffect, useMemo, useRef, useState } from 'react'
import {
  discoverSneakers,
  getPipelineSneakers,
  getPipelineStatus,
  pauseSneaker,
  resumeSneaker,
  rollbackSneaker,
  startPipeline,
  stopPipeline,
  subscribePipelineEvents,
} from '../api/client'
import { StateTable } from '../components/StateTable'
import { STAGE_TARGET_LABELS, computeStageProgress } from '../utils/pipeline'

const ACTIVE_STAGE_DEFINITIONS = [
  {
    key: 'stage_1',
    stageNumber: 1,
    code: 'ETAPA 01/05',
    title: 'Captura & Scraping Inicial',
    subtitle: 'Tênis extraídos da vitrine aguardando síntese de queries técnicas.',
    nextStageTitle: 'Etapa 02 · Síntese de Queries IA',
    accentColor: '#9A9AA4',
  },
  {
    key: 'stage_2',
    stageNumber: 2,
    code: 'ETAPA 02/05',
    title: 'Síntese de Queries IA',
    subtitle: 'Queries técnicas geradas pelo Gemini e prontas para busca web multi-fonte.',
    nextStageTitle: 'Etapa 03 · Coleta Web & Extração Agêntica',
    accentColor: '#38BDF8',
  },
  {
    key: 'stage_3',
    stageNumber: 3,
    code: 'ETAPA 03/05',
    title: 'Coleta Web & Extração Agêntica',
    subtitle:
      'Varredura multi-query, ranking de domínios (Tier 1–3), limpeza HTML e ExtractAndEvaluateSpecs.',
    nextStageTitle: 'Etapa 04 · Validação & Motor de Ratings',
    accentColor: '#C8FF00',
  },
  {
    key: 'stage_4',
    stageNumber: 4,
    code: 'ETAPA 04/05',
    title: 'Validação & Motor de Ratings (0–100)',
    subtitle:
      'Auditoria de coesão semântica com source_snippets e cálculo de ratings inteiros 0–100.',
    nextStageTitle: 'Etapa 05 · Vetorização Semântica 768D',
    accentColor: '#A78BFA',
  },
  {
    key: 'stage_5',
    stageNumber: 5,
    code: 'ETAPA 05/05',
    title: 'Vetorização Semântica 768D',
    subtitle:
      'Geração de embeddings vetoriais 768D para busca semântica RAG antes da conclusão 100%.',
    nextStageTitle: 'Acervo 100% Coletado',
    accentColor: '#34D399',
  },
]

const COMPLETED_TABLE_DEFINITION = {
  key: 'completed_100',
  stageNumber: 6,
  code: 'CONCLUÍDOS · 100%',
  title: 'Tênis 100% Coletados & Vetorizados',
  subtitle:
    'Tabela separada contendo exclusivamente os tênis que finalizaram todas as 5 etapas e estão ativos no catálogo e no Chat RAG.',
  nextStageTitle: '',
  accentColor: '#10B981',
}

function resolveStageBucket(status) {
  switch (status) {
    case 'pending':
      return 'stage_1'
    case 'generated queries':
      return 'stage_2'
    case 'collecting':
    case 'collection_failed':
      return 'stage_3'
    case 'data_extracted':
    case 'validating':
    case 'validation_failed':
      return 'stage_4'
    case 'data fully collected':
    case 'vectorizing':
    case 'vectorization_failed':
      return 'stage_5'
    case 'vectorized':
      return 'completed_100'
    default:
      return 'stage_3'
  }
}

function allowedRollbacksForStatus(status) {
  switch (status) {
    case 'vectorized':
    case 'vectorizing':
    case 'vectorization_failed':
      return ['data fully collected', 'data_extracted', 'generated queries', 'pending']
    case 'data fully collected':
    case 'validating':
    case 'validation_failed':
      return ['data_extracted', 'generated queries', 'pending']
    case 'data_extracted':
    case 'collecting':
    case 'collection_failed':
      return ['generated queries', 'pending']
    case 'generated queries':
      return ['pending']
    default:
      return []
  }
}

function mapEventStatus(rawStatus) {
  if (!rawStatus) return null
  if (rawStatus.startsWith('rollback:')) {
    return { status: rawStatus.slice('rollback:'.length) }
  }
  if (rawStatus === 'paused') {
    return { paused: true }
  }
  if (rawStatus === 'resumed') {
    return { paused: false }
  }
  if (rawStatus === 'collector_transient_released' || rawStatus === 'collector_quota_paused') {
    return { status: 'generated queries' }
  }
  const knownStatuses = new Set([
    'pending',
    'generated queries',
    'collecting',
    'data_extracted',
    'collection_failed',
    'validating',
    'data fully collected',
    'validation_failed',
    'vectorizing',
    'vectorized',
    'vectorization_failed',
  ])
  if (knownStatuses.has(rawStatus)) {
    return { status: rawStatus }
  }
  return null
}

export function PipelineDashboard({ user, onLogout, onNavigate }) {
  const [items, setItems] = useState([])
  const [pipelineStatus, setPipelineStatus] = useState({ state: 'idle' })
  const [sseConnected, setSseConnected] = useState(false)
  const [eventsLog, setEventsLog] = useState([])
  const [loading, setLoading] = useState(true)
  const [busyIds, setBusyIds] = useState(() => new Set())
  const [focusedId, setFocusedId] = useState('')
  const [globalBusy, setGlobalBusy] = useState(false)
  const [discoverLimit, setDiscoverLimit] = useState(5)
  const [discoverTopic, setDiscoverTopic] = useState('')
  const [discovering, setDiscovering] = useState(false)
  const [errorMsg, setErrorMsg] = useState('')
  const [actionNotice, setActionNotice] = useState('')

  // Visão ativa: 'active_pipeline' (apenas tênis percorrendo as 5 etapas) vs 'completed_vault' (tabela separada 100% coletados)
  const [activeView, setActiveView] = useState('active_pipeline')
  const [searchQuery, setSearchQuery] = useState('')
  const [stateFilter, setStateFilter] = useState('all') // 'all' | 'running' | 'frozen' | 'failed'
  const [minimizedStages, setMinimizedStages] = useState({})
  const [selectedIds, setSelectedIds] = useState(() => new Set())
  const [bulkRollbackTarget, setBulkRollbackTarget] = useState('generated queries')
  const [showEventsDrawer, setShowEventsDrawer] = useState(false)

  const hasConnectedRef = useRef(false)

  const addBusyIds = useCallback((ids) => {
    setBusyIds((prev) => {
      const next = new Set(prev)
      for (const id of ids) next.add(id)
      return next
    })
  }, [])

  const removeBusyIds = useCallback((ids) => {
    setBusyIds((prev) => {
      const next = new Set(prev)
      for (const id of ids) next.delete(id)
      return next
    })
  }, [])

  const refreshBoard = useCallback(async () => {
    try {
      const [board, status] = await Promise.all([getPipelineSneakers(), getPipelineStatus()])
      setItems((prev) => {
        const prevById = new Map(prev.map((p) => [p.id, p]))
        return (board.items || []).map((serverItem) => {
          const old = prevById.get(serverItem.id)
          if (old && old.status === serverItem.status && !old.paused) {
            return {
              ...serverItem,
              progress: Math.max(serverItem.progress || 0, old.progress || 0),
              step_message: old.step_message || serverItem.step_message,
              last_event_at: old.last_event_at,
            }
          }
          return serverItem
        })
      })
      setPipelineStatus(status || { state: 'idle' })
      setErrorMsg('')
    } catch (err) {
      setErrorMsg(err.message)
    } finally {
      setLoading(false)
    }
  }, [])

  useEffect(() => {
    refreshBoard()
  }, [refreshBoard])

  useEffect(() => {
    if (pipelineStatus.state !== 'running') return undefined
    const timer = setInterval(() => {
      refreshBoard()
    }, 3000)
    return () => clearInterval(timer)
  }, [pipelineStatus.state, refreshBoard])

  useEffect(() => {
    const unsubscribe = subscribePipelineEvents({
      onOpen: () => {
        setSseConnected(true)
        if (hasConnectedRef.current) {
          refreshBoard()
        }
        hasConnectedRef.current = true
      },
      onStatus: (statusPayload) => {
        setPipelineStatus(statusPayload)
      },
      onPipeline: (evt) => {
        setEventsLog((prev) => [evt, ...prev].slice(0, 40))

        if (
          evt.stage === 'pipeline' &&
          ['idle', 'running', 'stopping', 'failed'].includes(evt.status)
        ) {
          setPipelineStatus((prev) => ({
            ...prev,
            state: evt.status === 'failed' ? 'idle' : evt.status,
            last_error: evt.error || '',
          }))
          return
        }

        if (evt.status === 'stage_paused' || evt.status === 'collector_quota_paused') {
          if (evt.message) setActionNotice(evt.message)
          refreshBoard()
        }

        const sneakerId = evt.sneaker_id
        if (!sneakerId || sneakerId.startsWith('glossary:')) return

        setFocusedId(sneakerId)
        const mapped = mapEventStatus(evt.status)
        if (!mapped && typeof evt.progress !== 'number' && !evt.message) return

        setItems((prev) => {
          const idx = prev.findIndex((s) => s.id === sneakerId)
          if (idx === -1) {
            refreshBoard()
            return prev
          }
          const current = prev[idx]
          const nextStatus = mapped?.status || current.status
          const nextPaused = mapped?.paused !== undefined ? mapped.paused : current.paused
          const statusChanged = nextStatus !== current.status
          const updated = {
            ...current,
            status: nextStatus,
            allowed_rollback_targets: allowedRollbacksForStatus(nextStatus),
            paused: nextPaused,
            progress:
              typeof evt.progress === 'number' && evt.progress > 0
                ? evt.progress
                : statusChanged
                  ? 0
                  : current.progress,
            step_message: evt.message || (statusChanged ? '' : current.step_message),
            last_event_at: Date.now(),
            last_error: evt.error !== undefined ? evt.error : current.last_error,
          }
          const copy = [...prev]
          copy[idx] = updated
          return copy
        })
      },
      onError: () => {
        setSseConnected(false)
      },
    })

    return unsubscribe
  }, [refreshBoard])

  // Filtra itens por busca textual e filtro rápido de estado
  const filteredItems = useMemo(() => {
    const q = searchQuery.trim().toLowerCase()
    const activeSet = new Set(['collecting', 'validating', 'vectorizing'])

    return items.filter((item) => {
      if (stateFilter === 'running' && (!activeSet.has(item.status) || item.paused)) return false
      if (stateFilter === 'frozen' && !item.paused) return false
      if (stateFilter === 'failed' && !item.status?.endsWith('_failed')) return false

      if (!q) return true
      const haystack = [item.name, item.brand, item.category, item.status, item.id]
        .filter(Boolean)
        .join(' ')
        .toLowerCase()
      return haystack.includes(q)
    })
  }, [items, searchQuery, stateFilter])

  // Agrupa os tênis nas 5 tabelas do fluxo de coleta ativa + tabela separada de 100% coletados
  const stageBuckets = useMemo(() => {
    const buckets = {
      stage_1: [],
      stage_2: [],
      stage_3: [],
      stage_4: [],
      stage_5: [],
      completed_100: [],
    }

    for (const item of filteredItems) {
      const bucketKey = resolveStageBucket(item.status)
      buckets[bucketKey].push(item)
    }

    const activeSet = new Set(['collecting', 'validating', 'vectorizing'])
    for (const key of Object.keys(buckets)) {
      buckets[key].sort((a, b) => {
        if (a.id === focusedId) return -1
        if (b.id === focusedId) return 1
        const aActive = activeSet.has(a.status) && !a.paused
        const bActive = activeSet.has(b.status) && !b.paused
        if (aActive !== bActive) return aActive ? -1 : 1
        return (b.last_event_at || 0) - (a.last_event_at || 0)
      })
    }

    return buckets
  }, [filteredItems, focusedId])

  // Contagens globais (sem filtro de busca para o cabeçalho)
  const summaryStats = useMemo(() => {
    const activeItems = items.filter((i) => i.status !== 'vectorized')
    const completedItems = items.filter((i) => i.status === 'vectorized')
    const frozenItems = activeItems.filter((i) => i.paused)
    const failedItems = activeItems.filter((i) => i.status?.endsWith('_failed'))

    const stageCounts = {
      stage_1: 0,
      stage_2: 0,
      stage_3: 0,
      stage_4: 0,
      stage_5: 0,
      completed_100: completedItems.length,
    }
    for (const item of activeItems) {
      const b = resolveStageBucket(item.status)
      if (stageCounts[b] !== undefined) stageCounts[b]++
    }

    const avgPipelinePct =
      activeItems.length > 0
        ? Math.round(
            activeItems.reduce((acc, item) => {
              const stageNum =
                ACTIVE_STAGE_DEFINITIONS.find((d) => d.key === resolveStageBucket(item.status))
                  ?.stageNumber || 1
              return acc + computeStageProgress(item, stageNum).globalPct
            }, 0) / activeItems.length
          )
        : 0

    return {
      inProgressTotal: activeItems.length,
      completedTotal: completedItems.length,
      frozenTotal: frozenItems.length,
      failedTotal: failedItems.length,
      stageCounts,
      avgPipelinePct,
    }
  }, [items])

  const focusedItem = useMemo(
    () => items.find((s) => s.id === focusedId) || null,
    [items, focusedId]
  )

  const selectedItems = useMemo(
    () => items.filter((i) => selectedIds.has(i.id)),
    [items, selectedIds]
  )

  const applyUpdatedSneakers = useCallback((updatedList) => {
    const valid = updatedList.filter(Boolean)
    if (valid.length === 0) return
    const byId = new Map(valid.map((u) => [u.id, u]))
    setItems((prev) => prev.map((item) => byId.get(item.id) || item))
  }, [])

  // Controles de seleção (Checkboxes)
  const handleToggleSelectOne = useCallback((id) => {
    setSelectedIds((prev) => {
      const next = new Set(prev)
      if (next.has(id)) next.delete(id)
      else next.add(id)
      return next
    })
  }, [])

  const handleToggleSelectStage = useCallback((stageIds, shouldSelect) => {
    setSelectedIds((prev) => {
      const next = new Set(prev)
      for (const id of stageIds) {
        if (shouldSelect) next.add(id)
        else next.delete(id)
      }
      return next
    })
  }, [])

  const selectByPredicate = (predicate) => {
    const matched = items.filter(predicate).map((i) => i.id)
    setSelectedIds(new Set(matched))
  }

  const clearSelection = () => {
    setSelectedIds(new Set())
  }

  const toggleMinimizeStage = (stageKey) => {
    setMinimizedStages((prev) => ({
      ...prev,
      [stageKey]: !prev[stageKey],
    }))
  }

  const setAllStagesMinimized = (minimized) => {
    const next = {}
    for (const def of ACTIVE_STAGE_DEFINITIONS) {
      next[def.key] = minimized
    }
    setMinimizedStages(next)
  }

  // Ações Globais & Seletivas
  const handleStartAll = async () => {
    setGlobalBusy(true)
    setActionNotice('')
    try {
      const res = await startPipeline([])
      setPipelineStatus((prev) => ({ ...prev, state: res.state }))
      setActionNotice('Pipeline iniciado para todos os tênis ativos não congelados.')
      setErrorMsg('')
    } catch (err) {
      setErrorMsg(err.message)
    } finally {
      setGlobalBusy(false)
    }
  }

  const handleStartSelectedOnly = async (explicitIds) => {
    const targetIds = Array.isArray(explicitIds) ? explicitIds : Array.from(selectedIds)
    if (targetIds.length === 0) return
    setGlobalBusy(true)
    setActionNotice('')
    try {
      const res = await startPipeline(targetIds)
      setPipelineStatus((prev) => ({ ...prev, state: res.state }))
      await refreshBoard()
      setActionNotice(
        `Coleta iniciada exclusivamente para ${targetIds.length} tênis selecionado(s); demais itens em coleta foram congelados.`
      )
      setErrorMsg('')
    } catch (err) {
      setErrorMsg(err.message)
    } finally {
      setGlobalBusy(false)
    }
  }

  const handleStopAll = async () => {
    setGlobalBusy(true)
    try {
      const res = await stopPipeline()
      setPipelineStatus((prev) => ({ ...prev, state: res.state }))
      setActionNotice('Solicitação de parada graciosa enviada ao pipeline.')
      setErrorMsg('')
    } catch (err) {
      setErrorMsg(err.message)
    } finally {
      setGlobalBusy(false)
    }
  }

  const handleDiscoverNew = async (e) => {
    e?.preventDefault?.()
    const safeLimit = Math.max(1, Math.min(20, Number(discoverLimit) || 5))
    setDiscovering(true)
    setActionNotice('')
    setErrorMsg('')
    try {
      const res = await discoverSneakers(safeLimit, discoverTopic)
      await refreshBoard()
      setMinimizedStages((prev) => ({ ...prev, stage_1: false }))
      const count = res?.discovered ?? 0
      const skipped = res?.skipped_existing ?? 0
      setActionNotice(
        count > 0
          ? `${count} novo(s) tênis descoberto(s) e adicionado(s) à Etapa 01${skipped > 0 ? ` (${skipped} já existiam no catálogo)` : ''}.`
          : 'Nenhum novo modelo inédito encontrado nesta busca. Tente outro tema/marca ou aumente a quantidade.'
      )
    } catch (err) {
      setErrorMsg(err.message)
    } finally {
      setDiscovering(false)
    }
  }

  // Ações Individuais
  const handlePauseOne = async (item) => {
    addBusyIds([item.id])
    try {
      const updated = await pauseSneaker(item.id, 'Congelado manualmente pelo operador')
      applyUpdatedSneakers([updated])
      setErrorMsg('')
    } catch (err) {
      setErrorMsg(err.message)
    } finally {
      removeBusyIds([item.id])
    }
  }

  const handleResumeOne = async (item) => {
    addBusyIds([item.id])
    try {
      const updated = await resumeSneaker(item.id)
      applyUpdatedSneakers([updated])
      setErrorMsg('')
    } catch (err) {
      setErrorMsg(err.message)
    } finally {
      removeBusyIds([item.id])
    }
  }

  const handleRollbackOne = async (item, targetStatus) => {
    addBusyIds([item.id])
    try {
      const updated = await rollbackSneaker(item.id, targetStatus)
      applyUpdatedSneakers([updated])
      setActionNotice(
        `${item.name} movido via rollback para ${STAGE_TARGET_LABELS[targetStatus] || targetStatus}.`
      )
      setErrorMsg('')
    } catch (err) {
      setErrorMsg(err.message)
    } finally {
      removeBusyIds([item.id])
    }
  }

  // Ações em Lote (nos tênis marcados nas caixas de seleção)
  const handleBulkFreeze = async () => {
    const ids = Array.from(selectedIds)
    if (ids.length === 0) return
    addBusyIds(ids)
    try {
      if (pipelineStatus.state === 'running') {
        await stopPipeline().catch(() => {})
      }
      const results = await Promise.all(
        ids.map((id) => pauseSneaker(id, 'Congelado em lote pelo operador').catch(() => null))
      )
      applyUpdatedSneakers(results)
      await refreshBoard()
      setActionNotice(`${ids.length} tênis selecionado(s) foram congelados.`)
      setErrorMsg('')
    } catch (err) {
      setErrorMsg(err.message)
    } finally {
      removeBusyIds(ids)
    }
  }

  const handleBulkUnfreeze = async () => {
    const ids = Array.from(selectedIds)
    if (ids.length === 0) return
    addBusyIds(ids)
    try {
      const results = await Promise.all(ids.map((id) => resumeSneaker(id).catch(() => null)))
      applyUpdatedSneakers(results)
      setActionNotice(`${ids.length} tênis selecionado(s) foram descongelados.`)
      setErrorMsg('')
    } catch (err) {
      setErrorMsg(err.message)
    } finally {
      removeBusyIds(ids)
    }
  }

  const handleBulkRollback = async () => {
    if (selectedItems.length === 0 || !bulkRollbackTarget) return
    const eligible = selectedItems.filter((item) =>
      (item.allowed_rollback_targets || allowedRollbacksForStatus(item.status)).includes(
        bulkRollbackTarget
      )
    )
    if (eligible.length === 0) {
      setErrorMsg(
        `Nenhum dos tênis selecionados pode voltar para "${STAGE_TARGET_LABELS[bulkRollbackTarget] || bulkRollbackTarget}" a partir da etapa atual.`
      )
      return
    }

    const ids = eligible.map((i) => i.id)
    addBusyIds(ids)
    try {
      const results = await Promise.all(
        ids.map((id) =>
          rollbackSneaker(id, bulkRollbackTarget, 'Rollback em lote pelo operador').catch(
            () => null
          )
        )
      )
      applyUpdatedSneakers(results)
      await refreshBoard()
      setActionNotice(
        `Rollback aplicado: ${eligible.length} tênis movido(s) automaticamente para ${STAGE_TARGET_LABELS[bulkRollbackTarget] || bulkRollbackTarget}.`
      )
      setErrorMsg('')
    } catch (err) {
      setErrorMsg(err.message)
    } finally {
      removeBusyIds(ids)
    }
  }

  return (
    <div className="min-h-screen bg-[#0C0C0D] text-[#F4F4F0] selection:bg-[#C8FF00] selection:text-[#0C0C0D]">
      {/* Barra Superior de Comando & Telemetria */}
      <header className="sticky top-0 z-30 border-b border-white/12 bg-[#0C0C0D]/95 backdrop-blur-md">
        <div className="mx-auto flex max-w-[1440px] flex-wrap items-center justify-between gap-4 px-6 py-4">
          <div className="flex items-center gap-5">
            {onNavigate && (
              <button
                type="button"
                onClick={() => onNavigate('/')}
                className="inline-flex items-center gap-2 border border-white/15 bg-[#141418] px-3 py-1.5 font-mono text-xs uppercase tracking-wider text-[#D8D8DF] transition-colors hover:border-[#C8FF00] hover:text-[#C8FF00]"
              >
                <svg className="h-3.5 w-3.5" viewBox="0 0 16 16" fill="none">
                  <path
                    d="M10 3L5 8L10 13"
                    stroke="currentColor"
                    strokeWidth="1.5"
                    strokeLinecap="square"
                  />
                </svg>
                Vitrine
              </button>
            )}

            <div>
              <h1 className="font-display text-2xl font-black uppercase tracking-tight text-[#F4F4F0] sm:text-3xl">
                TRAINKI® · Central de Controle das 5 Etapas de Coleta
              </h1>
              <div className="mt-1 flex flex-wrap items-center gap-3 font-mono text-xs text-[#9A9AA4]">
                <span className="inline-flex items-center gap-1.5">
                  <span
                    className={`h-2 w-2 ${
                      pipelineStatus.state === 'running'
                        ? 'animate-ping bg-[#C8FF00]'
                        : 'bg-white/35'
                    }`}
                  />
                  Motor:{' '}
                  <strong
                    className={
                      pipelineStatus.state === 'running' ? 'text-[#C8FF00]' : 'text-[#F4F4F0]'
                    }
                  >
                    {pipelineStatus.state.toUpperCase()}
                  </strong>
                </span>
                <span>·</span>
                <span className="inline-flex items-center gap-1.5">
                  <span
                    className={`h-2 w-2 ${sseConnected ? 'bg-emerald-400' : 'bg-[#FF3B1D]'}`}
                  />
                  {sseConnected ? 'Telemetria SSE Online' : 'Reconectando SSE...'}
                </span>
                {user?.email && (
                  <>
                    <span>·</span>
                    <span>Operador: {user.email}</span>
                  </>
                )}
              </div>
            </div>
          </div>

          {/* Ações Globais do Motor */}
          <div className="flex flex-wrap items-center gap-2.5">
            {selectedIds.size > 0 && (
              <button
                type="button"
                disabled={globalBusy || pipelineStatus.state === 'running'}
                onClick={() => handleStartSelectedOnly()}
                className="bg-[#C8FF00] px-4 py-2 font-mono text-xs font-bold uppercase tracking-wider text-[#0C0C0D] transition-colors hover:bg-[#d8ff33] disabled:opacity-40"
              >
                Coletar Apenas Selecionados ({selectedIds.size})
              </button>
            )}

            <button
              type="button"
              disabled={globalBusy || pipelineStatus.state === 'running'}
              onClick={handleStartAll}
              className="border border-emerald-400/50 bg-emerald-400/15 px-3.5 py-2 font-mono text-xs font-semibold uppercase tracking-wider text-emerald-200 transition-colors hover:bg-emerald-400/25 disabled:opacity-40"
            >
              Iniciar Fluxo Geral
            </button>

            <button
              type="button"
              disabled={globalBusy || pipelineStatus.state === 'idle'}
              onClick={handleStopAll}
              className="border border-[#FF3B1D]/60 bg-[#FF3B1D]/20 px-3.5 py-2 font-mono text-xs font-semibold uppercase tracking-wider text-[#FF8A75] transition-colors hover:bg-[#FF3B1D]/30 disabled:opacity-40"
            >
              Parar Coleta
            </button>

            <button
              type="button"
              onClick={refreshBoard}
              className="border border-white/15 bg-[#141418] px-3 py-2 font-mono text-xs text-[#D8D8DF] transition-colors hover:border-white/40 hover:text-white"
            >
              Sincronizar
            </button>

            <button
              type="button"
              onClick={() => setShowEventsDrawer((v) => !v)}
              className={`border px-3 py-2 font-mono text-xs transition-colors ${
                showEventsDrawer
                  ? 'border-[#C8FF00] bg-[#C8FF00]/10 text-[#C8FF00]'
                  : 'border-white/15 bg-[#141418] text-[#D8D8DF] hover:border-white/40'
              }`}
            >
              Log SSE ({eventsLog.length})
            </button>

            {onLogout && (
              <button
                type="button"
                onClick={onLogout}
                className="border border-white/10 px-3 py-2 font-mono text-xs text-[#8E8E98] transition-colors hover:border-white/30 hover:text-white"
              >
                Sair
              </button>
            )}
          </div>
        </div>

        {/* Barra de Comando em Lote (ativa sempre que houver tênis selecionados nas checkboxes) */}
        {selectedIds.size > 0 && (
          <div className="border-t border-[#C8FF00]/35 bg-[#14160D] px-6 py-3">
            <div className="mx-auto flex max-w-[1440px] flex-wrap items-center justify-between gap-3">
              <div className="flex flex-wrap items-center gap-3">
                <span className="bg-[#C8FF00] px-2.5 py-1 font-mono text-xs font-bold uppercase text-[#0C0C0D]">
                  {selectedIds.size} tênis selecionado(s)
                </span>
                <span className="text-xs text-[#D8D8DF]">
                  Escolha a operação para aplicar ao lote selecionado:
                </span>
              </div>

              <div className="flex flex-wrap items-center gap-2">
                <button
                  type="button"
                  disabled={globalBusy}
                  onClick={() => handleStartSelectedOnly()}
                  className="bg-[#C8FF00] px-3.5 py-1.5 font-mono text-xs font-bold uppercase text-[#0C0C0D] transition-colors hover:bg-[#d8ff33] disabled:opacity-40"
                >
                  Iniciar Coleta Apenas Nestes ({selectedIds.size})
                </button>

                <button
                  type="button"
                  disabled={globalBusy}
                  onClick={handleBulkFreeze}
                  className="border border-amber-400/50 bg-amber-400/15 px-3 py-1.5 font-mono text-xs font-semibold text-amber-200 transition-colors hover:bg-amber-400/25 disabled:opacity-40"
                >
                  Congelar Selecionados
                </button>

                <button
                  type="button"
                  disabled={globalBusy}
                  onClick={handleBulkUnfreeze}
                  className="border border-emerald-400/50 bg-emerald-400/15 px-3 py-1.5 font-mono text-xs font-semibold text-emerald-200 transition-colors hover:bg-emerald-400/25 disabled:opacity-40"
                >
                  Descongelar Selecionados
                </button>

                <div className="flex items-center gap-1.5 border border-white/15 bg-[#0C0C0D] p-1">
                  <select
                    aria-label="Etapa de destino para rollback em lote"
                    value={bulkRollbackTarget}
                    onChange={(e) => setBulkRollbackTarget(e.target.value)}
                    className="bg-[#0C0C0D] px-2 py-1 font-mono text-xs text-[#F4F4F0] focus:outline-none"
                  >
                    {Object.entries(STAGE_TARGET_LABELS).map(([val, label]) => (
                      <option key={val} value={val}>
                        {label}
                      </option>
                    ))}
                  </select>
                  <button
                    type="button"
                    disabled={globalBusy}
                    onClick={handleBulkRollback}
                    className="border border-white/20 bg-white/10 px-3 py-1 font-mono text-xs font-semibold text-[#F4F4F0] transition-colors hover:border-[#C8FF00] hover:text-[#C8FF00] disabled:opacity-40"
                  >
                    Rollback p/ Etapa
                  </button>
                </div>

                <button
                  type="button"
                  onClick={clearSelection}
                  className="px-2.5 py-1.5 font-mono text-xs text-[#9A9AA4] hover:text-white"
                >
                  Limpar Seleção
                </button>
              </div>
            </div>
          </div>
        )}
      </header>

      <main className="mx-auto max-w-[1440px] space-y-6 px-6 py-6">
        {/* Seletor de Visão Principal: 5 Etapas em Coleta Ativa vs. Tabela Separada de 100% Coletados */}
        <section className="grid grid-cols-1 gap-4 lg:grid-cols-12">
          <div className="flex flex-wrap items-center justify-between gap-3 border border-white/12 bg-[#121215] p-4 lg:col-span-8">
            <div className="flex flex-wrap items-center gap-2">
              <button
                type="button"
                onClick={() => setActiveView('active_pipeline')}
                className={`flex items-center gap-2.5 border px-4 py-2.5 font-mono text-xs font-bold uppercase tracking-wider transition-colors ${
                  activeView === 'active_pipeline'
                    ? 'border-[#C8FF00] bg-[#C8FF00] text-[#0C0C0D]'
                    : 'border-white/15 bg-[#0C0C0D] text-[#D8D8DF] hover:border-white/35'
                }`}
              >
                <span>Em Coleta · 5 Etapas do Processo</span>
                <span
                  className={`px-2 py-0.5 font-mono text-xs tabular-nums ${
                    activeView === 'active_pipeline'
                      ? 'bg-[#0C0C0D] text-[#C8FF00]'
                      : 'bg-white/10 text-[#F4F4F0]'
                  }`}
                >
                  {summaryStats.inProgressTotal}
                </span>
              </button>

              <button
                type="button"
                onClick={() => setActiveView('completed_vault')}
                className={`flex items-center gap-2.5 border px-4 py-2.5 font-mono text-xs font-bold uppercase tracking-wider transition-colors ${
                  activeView === 'completed_vault'
                    ? 'border-emerald-400 bg-emerald-400 text-[#0C0C0D]'
                    : 'border-white/15 bg-[#0C0C0D] text-[#D8D8DF] hover:border-emerald-400/50'
                }`}
              >
                <span>Tabela Separada · 100% Coletados</span>
                <span
                  className={`px-2 py-0.5 font-mono text-xs tabular-nums ${
                    activeView === 'completed_vault'
                      ? 'bg-[#0C0C0D] text-emerald-300'
                      : 'bg-emerald-400/15 text-emerald-300'
                  }`}
                >
                  {summaryStats.completedTotal}
                </span>
              </button>
            </div>

            <div className="flex flex-wrap items-center gap-3 font-mono text-xs text-[#9A9AA4]">
              <span>
                Progresso Médio em Coleta:{' '}
                <strong className="text-[#C8FF00]">{summaryStats.avgPipelinePct}%</strong>
              </span>
              <span>·</span>
              <span>
                Congelados: <strong className="text-amber-300">{summaryStats.frozenTotal}</strong>
              </span>
              <span>·</span>
              <span>
                Falhas: <strong className="text-[#FF8A75]">{summaryStats.failedTotal}</strong>
              </span>
            </div>
          </div>

          {/* Telemetria de Evento em Tempo Real */}
          <div className="flex items-center justify-between gap-3 border border-white/12 bg-[#121215] px-4 py-3 lg:col-span-4">
            <div className="min-w-0">
              <div className="font-mono text-[11px] uppercase tracking-wider text-[#8E8E98]">
                {pipelineStatus.state === 'running'
                  ? 'Transmissão em Tempo Real'
                  : 'Último Evento Registrado'}
              </div>
              <div className="mt-0.5 truncate text-xs text-[#F4F4F0]">
                {focusedItem ? (
                  <>
                    <strong>{focusedItem.name}</strong>
                    {focusedItem.step_message ? ` · ${focusedItem.step_message}` : ''}
                  </>
                ) : (
                  'Aguardando eventos de transição entre etapas...'
                )}
              </div>
            </div>
            {focusedItem && (
              <span className="shrink-0 border border-[#C8FF00]/40 bg-[#C8FF00]/10 px-2 py-1 font-mono text-xs font-bold tabular-nums text-[#C8FF00]">
                {focusedItem.progress || 0}%
              </span>
            )}
          </div>
        </section>

        {/* Mapa Arquitetural das 5 Etapas (clicável para expandir/focar cada tabela) */}
        {activeView === 'active_pipeline' && (
          <section
            aria-label="Mapa das 5 etapas do processo de coleta"
            className="grid grid-cols-1 border border-white/12 bg-[#121215] sm:grid-cols-5"
          >
            {ACTIVE_STAGE_DEFINITIONS.map((def, index) => {
              const count = summaryStats.stageCounts[def.key] || 0
              const isMin = Boolean(minimizedStages[def.key])
              return (
                <button
                  key={def.key}
                  type="button"
                  onClick={() =>
                    setMinimizedStages((prev) => ({
                      ...prev,
                      [def.key]: false,
                    }))
                  }
                  className={`flex flex-col justify-between gap-2 p-4 text-left transition-colors hover:bg-white/[0.03] ${
                    index < 4 ? 'border-b border-white/10 sm:border-r sm:border-b-0' : ''
                  }`}
                >
                  <div className="flex items-center justify-between gap-2">
                    <span className="font-mono text-[11px] font-semibold tracking-wider text-[#8E8E98]">
                      {def.code}
                    </span>
                    <span
                      className="inline-block h-2 w-2"
                      style={{ backgroundColor: def.accentColor }}
                    />
                  </div>
                  <div className="font-display text-lg font-extrabold uppercase leading-tight text-[#F4F4F0]">
                    {def.title}
                  </div>
                  <div className="flex items-center justify-between gap-2 pt-1 font-mono text-xs">
                    <span className="font-bold tabular-nums text-[#C8FF00]">{count} tênis</span>
                    <span className="text-[11px] text-[#7A7A85]">
                      {isMin ? 'Minimizada' : 'Aberta'}
                    </span>
                  </div>
                </button>
              )
            })}
          </section>
        )}

        {/* Alertas / Avisos Operacionais */}
        {actionNotice && (
          <div className="flex items-center justify-between gap-3 border border-[#C8FF00]/40 bg-[#C8FF00]/10 px-4 py-2.5 text-xs text-[#E8FF99]">
            <span>{actionNotice}</span>
            <button
              type="button"
              onClick={() => setActionNotice('')}
              className="font-mono text-xs text-[#C8FF00] hover:underline"
            >
              Fechar
            </button>
          </div>
        )}

        {(errorMsg || pipelineStatus.last_error) && (
          <div className="flex items-center justify-between gap-3 border border-[#FF3B1D]/50 bg-[#FF3B1D]/15 px-4 py-2.5 text-xs text-[#FFA394]">
            <span>{errorMsg || pipelineStatus.last_error}</span>
            {errorMsg && (
              <button
                type="button"
                onClick={() => setErrorMsg('')}
                className="font-mono text-xs text-white hover:underline"
              >
                Limpar
              </button>
            )}
          </div>
        )}

        {/* Barra de Filtros, Busca Rápida, Seleção Rápida e Minimizar/Expandir Todas */}
        <section className="flex flex-wrap items-center justify-between gap-3 border border-white/12 bg-[#121215] px-4 py-3">
          <div className="flex flex-wrap items-center gap-2">
            <input
              type="search"
              value={searchQuery}
              onChange={(e) => setSearchQuery(e.target.value)}
              placeholder="Filtrar tênis por nome, marca, categoria ou ID..."
              className="w-64 border border-white/15 bg-[#0C0C0D] px-3 py-1.5 text-xs text-[#F4F4F0] placeholder-[#6E6E78] focus:border-[#C8FF00] focus:outline-none sm:w-80"
            />

            {[
              { id: 'all', label: 'Todos' },
              { id: 'running', label: 'Em Execução' },
              { id: 'frozen', label: 'Congelados' },
              { id: 'failed', label: 'Com Falha' },
            ].map((chip) => (
              <button
                key={chip.id}
                type="button"
                onClick={() => setStateFilter(chip.id)}
                className={`border px-2.5 py-1.5 font-mono text-xs transition-colors ${
                  stateFilter === chip.id
                    ? 'border-[#C8FF00] bg-[#C8FF00]/15 text-[#C8FF00]'
                    : 'border-white/12 bg-[#0C0C0D] text-[#9A9AA4] hover:text-white'
                }`}
              >
                {chip.label}
              </button>
            ))}
          </div>

          <div className="flex flex-wrap items-center gap-2">
            <button
              type="button"
              onClick={() =>
                selectByPredicate((i) =>
                  activeView === 'active_pipeline'
                    ? i.status !== 'vectorized'
                    : i.status === 'vectorized'
                )
              }
              className="border border-white/15 bg-[#0C0C0D] px-2.5 py-1.5 font-mono text-xs text-[#D8D8DF] hover:border-[#C8FF00] hover:text-[#C8FF00]"
            >
              Selecionar Todos Desta Visão
            </button>

            <button
              type="button"
              onClick={() => selectByPredicate((i) => i.paused && i.status !== 'vectorized')}
              className="border border-white/15 bg-[#0C0C0D] px-2.5 py-1.5 font-mono text-xs text-amber-300 hover:border-amber-400"
            >
              Selecionar Congelados
            </button>

            <button
              type="button"
              onClick={() => selectByPredicate((i) => i.status?.endsWith('_failed'))}
              className="border border-white/15 bg-[#0C0C0D] px-2.5 py-1.5 font-mono text-xs text-[#FF8A75] hover:border-[#FF3B1D]"
            >
              Selecionar Falhas
            </button>

            {activeView === 'active_pipeline' && (
              <>
                <button
                  type="button"
                  onClick={() => setAllStagesMinimized(false)}
                  className="border border-white/15 bg-[#0C0C0D] px-2.5 py-1.5 font-mono text-xs text-[#9A9AA4] hover:text-white"
                >
                  Expandir 5 Etapas
                </button>
                <button
                  type="button"
                  onClick={() => setAllStagesMinimized(true)}
                  className="border border-white/15 bg-[#0C0C0D] px-2.5 py-1.5 font-mono text-xs text-[#9A9AA4] hover:text-white"
                >
                  Minimizar 5 Etapas
                </button>
              </>
            )}
          </div>
        </section>

        {/* Log SSE Expansível */}
        {showEventsDrawer && (
          <section className="border border-white/15 bg-[#101013] p-4">
            <div className="flex items-center justify-between gap-2 border-b border-white/10 pb-2">
              <h2 className="font-mono text-xs font-bold uppercase tracking-wider text-[#C8FF00]">
                Stream de Eventos SSE em Tempo Real
              </h2>
              <button
                type="button"
                onClick={() => setEventsLog([])}
                className="font-mono text-xs text-[#8E8E98] hover:text-white"
              >
                Limpar Log
              </button>
            </div>
            {eventsLog.length === 0 ? (
              <p className="py-4 font-mono text-xs text-[#6E6E78]">
                Nenhum evento recebido nesta sessão ainda.
              </p>
            ) : (
              <ul className="mt-2 max-h-44 space-y-1 overflow-y-auto font-mono text-[11px] text-[#C8C8D2]">
                {eventsLog.map((ev, idx) => (
                  <li key={`${ev.timestamp || idx}-${idx}`} className="truncate">
                    <span className="text-[#6E6E78]">[{ev.stage}]</span>{' '}
                    <span className="text-[#F4F4F0]">{ev.sneaker_id || 'global'}</span> →{' '}
                    <span className="text-[#C8FF00]">{ev.status}</span>
                    {ev.message ? ` · ${ev.message}` : ''}
                    {ev.error ? <span className="text-[#FF8A75]"> ({ev.error})</span> : ''}
                  </li>
                ))}
              </ul>
            )}
          </section>
        )}

        {/* Listagem de Tabelas */}
        {loading ? (
          <div className="space-y-4">
            {[1, 2, 3].map((n) => (
              <div key={n} className="h-32 animate-pulse border border-white/10 bg-[#121215]" />
            ))}
          </div>
        ) : activeView === 'active_pipeline' ? (
          <div className="space-y-5">
            {ACTIVE_STAGE_DEFINITIONS.map((def) => (
              <div key={def.key} className="space-y-2">
                {def.key === 'stage_1' && (
                  <form
                    onSubmit={handleDiscoverNew}
                    className="flex flex-wrap items-end justify-between gap-4 border border-white/15 bg-[#121215] px-4 py-3.5"
                  >
                    <div className="min-w-0 flex-1">
                      <div className="font-mono text-[11px] font-bold uppercase tracking-wider text-[#C8FF00]">
                        ETAPA 01 · DESCOBERTA DE NOVOS TÊNIS
                      </div>
                      <p className="mt-0.5 text-xs text-[#9A9AA4]">
                        Busque novos modelos inéditos na web e envie diretamente para a Etapa 01/05.
                      </p>
                    </div>

                    <div className="flex flex-wrap items-end gap-2.5">
                      <div>
                        <label
                          htmlFor="discover-topic"
                          className="block font-mono text-[10px] uppercase tracking-wider text-[#8E8E98]"
                        >
                          Marca / Foco (opcional)
                        </label>
                        <input
                          id="discover-topic"
                          type="text"
                          value={discoverTopic}
                          onChange={(e) => setDiscoverTopic(e.target.value)}
                          placeholder="Ex.: Asics, Hoka, trilha..."
                          disabled={discovering}
                          className="mt-1 w-44 border border-white/15 bg-[#0C0C0D] px-3 py-1.5 text-xs text-[#F4F4F0] placeholder-[#6E6E78] focus:border-[#C8FF00] focus:outline-none disabled:opacity-50"
                        />
                      </div>

                      <div>
                        <label
                          htmlFor="discover-limit"
                          className="block font-mono text-[10px] uppercase tracking-wider text-[#8E8E98]"
                        >
                          Quantidade (1–20)
                        </label>
                        <div className="mt-1 flex items-center gap-1">
                          {[3, 5, 10].map((preset) => (
                            <button
                              key={preset}
                              type="button"
                              disabled={discovering}
                              onClick={() => setDiscoverLimit(preset)}
                              className={`border px-2 py-1.5 font-mono text-xs font-bold tabular-nums transition-colors ${
                                Number(discoverLimit) === preset
                                  ? 'border-[#C8FF00] bg-[#C8FF00]/15 text-[#C8FF00]'
                                  : 'border-white/15 bg-[#0C0C0D] text-[#9A9AA4] hover:text-white'
                              }`}
                            >
                              {preset}
                            </button>
                          ))}
                          <input
                            id="discover-limit"
                            type="number"
                            min={1}
                            max={20}
                            value={discoverLimit}
                            onChange={(e) => setDiscoverLimit(e.target.value)}
                            disabled={discovering}
                            aria-label="Quantidade de novos tênis para descobrir"
                            className="w-16 border border-white/15 bg-[#0C0C0D] px-2.5 py-1.5 text-center font-mono text-xs font-bold tabular-nums text-[#F4F4F0] focus:border-[#C8FF00] focus:outline-none disabled:opacity-50"
                          />
                        </div>
                      </div>

                      <button
                        type="submit"
                        disabled={discovering}
                        className="border border-[#C8FF00] bg-[#C8FF00] px-4 py-2 font-mono text-xs font-extrabold uppercase tracking-wider text-[#0C0C0D] transition-colors hover:bg-[#B8EC00] disabled:cursor-not-allowed disabled:opacity-50"
                      >
                        {discovering
                          ? 'Descobrindo...'
                          : `Descobrir +${Math.max(1, Math.min(20, Number(discoverLimit) || 5))} Tênis`}
                      </button>
                    </div>
                  </form>
                )}

                <StateTable
                  stageNumber={def.stageNumber}
                  code={def.code}
                  title={def.title}
                  subtitle={def.subtitle}
                  nextStageTitle={def.nextStageTitle}
                  accentColor={def.accentColor}
                  items={stageBuckets[def.key] || []}
                  minimized={Boolean(minimizedStages[def.key])}
                  onToggleMinimize={() => toggleMinimizeStage(def.key)}
                  selectedIds={selectedIds}
                  onToggleSelectOne={handleToggleSelectOne}
                  onToggleSelectStage={handleToggleSelectStage}
                  busyIds={busyIds}
                  focusedId={focusedId}
                  onPause={handlePauseOne}
                  onResume={handleResumeOne}
                  onRollback={handleRollbackOne}
                  onStartSelectedInStage={handleStartSelectedOnly}
                />
              </div>
            ))}
          </div>
        ) : (
          <div className="space-y-5">
            <StateTable
              key={COMPLETED_TABLE_DEFINITION.key}
              stageNumber={COMPLETED_TABLE_DEFINITION.stageNumber}
              code={COMPLETED_TABLE_DEFINITION.code}
              title={COMPLETED_TABLE_DEFINITION.title}
              subtitle={COMPLETED_TABLE_DEFINITION.subtitle}
              nextStageTitle={COMPLETED_TABLE_DEFINITION.nextStageTitle}
              accentColor={COMPLETED_TABLE_DEFINITION.accentColor}
              items={stageBuckets.completed_100 || []}
              minimized={Boolean(minimizedStages.completed_100)}
              onToggleMinimize={() => toggleMinimizeStage('completed_100')}
              selectedIds={selectedIds}
              onToggleSelectOne={handleToggleSelectOne}
              onToggleSelectStage={handleToggleSelectStage}
              busyIds={busyIds}
              focusedId={focusedId}
              onPause={handlePauseOne}
              onResume={handleResumeOne}
              onRollback={handleRollbackOne}
            />
          </div>
        )}
      </main>
    </div>
  )
}
