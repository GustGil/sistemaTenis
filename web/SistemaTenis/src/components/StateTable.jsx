import { useState } from 'react'
import { resolveSneakerImage } from '../utils/format'
import { STAGE_TARGET_LABELS, computeStageProgress } from '../utils/pipeline'

const STATUS_BADGE_META = {
  pending: {
    label: 'Aguardando Queries',
    tone: 'border-white/15 bg-white/[0.04] text-[#D8D8DF]',
  },
  'generated queries': {
    label: 'Queries Prontas',
    tone: 'border-sky-400/35 bg-sky-400/10 text-sky-200',
  },
  collecting: {
    label: 'Coletando na Web',
    tone: 'border-[#C8FF00]/45 bg-[#C8FF00]/12 text-[#C8FF00]',
  },
  data_extracted: {
    label: 'Specs Extraídas',
    tone: 'border-emerald-400/35 bg-emerald-400/10 text-emerald-200',
  },
  validating: {
    label: 'Auditando & Pontuando',
    tone: 'border-[#C8FF00]/45 bg-[#C8FF00]/12 text-[#C8FF00]',
  },
  'data fully collected': {
    label: 'Validado (0–100)',
    tone: 'border-violet-400/35 bg-violet-400/10 text-violet-200',
  },
  vectorizing: {
    label: 'Gerando Vetor 768D',
    tone: 'border-[#C8FF00]/45 bg-[#C8FF00]/12 text-[#C8FF00]',
  },
  vectorized: {
    label: '100% Coletado & Vetorizado',
    tone: 'border-emerald-400/40 bg-emerald-400/12 text-emerald-200',
  },
  collection_failed: {
    label: 'Falha na Coleta',
    tone: 'border-[#FF3B1D]/50 bg-[#FF3B1D]/15 text-[#FF8A75]',
  },
  validation_failed: {
    label: 'Falha na Validação',
    tone: 'border-[#FF3B1D]/50 bg-[#FF3B1D]/15 text-[#FF8A75]',
  },
  vectorization_failed: {
    label: 'Falha na Vetorização',
    tone: 'border-[#FF3B1D]/50 bg-[#FF3B1D]/15 text-[#FF8A75]',
  },
}

const ACTIVE_STATUSES = new Set(['collecting', 'validating', 'vectorizing'])

export function StateTable({
  stageNumber,
  code,
  title,
  subtitle,
  nextStageTitle,
  accentColor = '#C8FF00',
  items = [],
  minimized = false,
  onToggleMinimize,
  selectedIds,
  onToggleSelectOne,
  onToggleSelectStage,
  busyIds,
  focusedId,
  onPause,
  onResume,
  onRollback,
  onStartSelectedInStage,
}) {
  const [selectedTargets, setSelectedTargets] = useState({})

  const stageIds = items.map((i) => i.id)
  const selectedInStageCount = stageIds.filter((id) => selectedIds.has(id)).length
  const allStageSelected = items.length > 0 && selectedInStageCount === items.length
  const partiallySelected = selectedInStageCount > 0 && !allStageSelected

  const activeCount = items.filter((i) => ACTIVE_STATUSES.has(i.status) && !i.paused).length
  const frozenCount = items.filter((i) => i.paused).length
  const failedCount = items.filter((i) => i.status?.endsWith('_failed')).length

  const avgStagePct =
    items.length > 0
      ? Math.round(
          items.reduce((acc, item) => acc + computeStageProgress(item, stageNumber).stagePct, 0) /
            items.length
        )
      : 0

  const handleRollbackClick = (item) => {
    const targets = item.allowed_rollback_targets || []
    if (targets.length === 0) return
    const chosen = selectedTargets[item.id] || targets[0]
    onRollback?.(item, chosen)
  }

  return (
    <section
      className="border border-white/12 bg-[#121215] transition-colors duration-200"
      aria-label={title}
    >
      {/* Cabeçalho da Tabela da Etapa (sempre visível, clicável para minimizar/expandir) */}
      <header className="flex flex-wrap items-center justify-between gap-4 border-b border-white/10 bg-[#16161A] px-5 py-4">
        <div className="flex min-w-0 flex-1 items-center gap-4">
          {/* Checkbox Selecionar Todos da Etapa */}
          <label
            className="relative flex h-5 w-5 shrink-0 cursor-pointer items-center justify-center"
            title={
              allStageSelected
                ? 'Desmarcar todos os tênis desta etapa'
                : 'Selecionar todos os tênis desta etapa'
            }
          >
            <input
              type="checkbox"
              checked={allStageSelected}
              disabled={items.length === 0}
              onChange={() => onToggleSelectStage?.(stageIds, !allStageSelected)}
              className="peer sr-only"
            />
            <span
              className={`flex h-4 w-4 items-center justify-center border transition-colors ${
                allStageSelected
                  ? 'border-[#C8FF00] bg-[#C8FF00] text-[#0C0C0D]'
                  : partiallySelected
                    ? 'border-[#C8FF00] bg-[#C8FF00]/20 text-[#C8FF00]'
                    : 'border-white/25 bg-[#0C0C0D] hover:border-white/50'
              } ${items.length === 0 ? 'opacity-35' : ''}`}
            >
              {allStageSelected && (
                <svg className="h-3 w-3" viewBox="0 0 16 16" fill="none">
                  <path
                    d="M3.5 8.5L6.5 11.5L12.5 4.5"
                    stroke="currentColor"
                    strokeWidth="2"
                    strokeLinecap="square"
                  />
                </svg>
              )}
              {partiallySelected && <span className="h-0.5 w-2 bg-[#C8FF00]" />}
            </span>
          </label>

          {/* Identificador da Etapa */}
          <div className="flex min-w-0 flex-1 flex-col sm:flex-row sm:items-center sm:gap-4">
            <div className="flex items-center gap-2.5">
              <span
                className="inline-block h-2.5 w-2.5 shrink-0"
                style={{ backgroundColor: accentColor }}
              />
              <span className="font-mono text-xs font-semibold tracking-wider text-[#9A9AA4]">
                {code}
              </span>
              <h2 className="font-display text-xl font-extrabold uppercase tracking-tight text-[#F4F4F0]">
                {title}
              </h2>
            </div>

            <p className="truncate text-xs text-[#9A9AA4]">{subtitle}</p>
          </div>
        </div>

        {/* Telemetria resumida da etapa + botão Minimizar/Expandir */}
        <div className="flex flex-wrap items-center gap-2.5">
          {selectedInStageCount > 0 && (
            <div className="flex items-center gap-1.5 border border-[#C8FF00]/40 bg-[#C8FF00]/10 px-2.5 py-1 text-xs font-medium text-[#C8FF00]">
              <span className="font-mono tabular-nums">{selectedInStageCount}</span>
              <span>selecionado(s)</span>
              {onStartSelectedInStage && (
                <button
                  type="button"
                  onClick={() =>
                    onStartSelectedInStage(stageIds.filter((id) => selectedIds.has(id)))
                  }
                  className="ml-1.5 bg-[#C8FF00] px-2 py-0.5 font-mono text-[11px] font-bold uppercase text-[#0C0C0D] transition-colors hover:bg-[#d8ff33]"
                >
                  Coletar estes
                </button>
              )}
            </div>
          )}

          {activeCount > 0 && (
            <span className="inline-flex items-center gap-1.5 border border-[#C8FF00]/35 bg-[#C8FF00]/10 px-2.5 py-1 font-mono text-xs text-[#C8FF00]">
              <span className="h-1.5 w-1.5 animate-ping bg-[#C8FF00]" />
              {activeCount} ativo(s)
            </span>
          )}

          {frozenCount > 0 && (
            <span className="inline-flex items-center gap-1.5 border border-amber-400/35 bg-amber-400/10 px-2.5 py-1 font-mono text-xs text-amber-300">
              {frozenCount} congelado(s)
            </span>
          )}

          {failedCount > 0 && (
            <span className="inline-flex items-center gap-1.5 border border-[#FF3B1D]/45 bg-[#FF3B1D]/15 px-2.5 py-1 font-mono text-xs text-[#FF8A75]">
              {failedCount} falha(s)
            </span>
          )}

          {items.length > 0 && (
            <span
              className="hidden border border-white/10 bg-[#0C0C0D] px-2.5 py-1 font-mono text-xs tabular-nums text-[#C8C8D2] md:inline-flex"
              title="Média de conclusão desta etapa"
            >
              Média {avgStagePct}% · Falta {Math.max(0, 100 - avgStagePct)}%
            </span>
          )}

          <span className="border border-white/15 bg-[#0C0C0D] px-2.5 py-1 font-mono text-xs font-semibold tabular-nums text-[#F4F4F0]">
            {items.length} {items.length === 1 ? 'tênis' : 'tênis'}
          </span>

          <button
            type="button"
            onClick={onToggleMinimize}
            aria-expanded={!minimized}
            className="inline-flex items-center gap-1.5 border border-white/15 bg-[#0C0C0D] px-3 py-1 text-xs font-medium text-[#D8D8DF] transition-colors hover:border-white/35 hover:text-white"
          >
            <span>{minimized ? 'Expandir' : 'Minimizar'}</span>
            <svg
              className={`h-3.5 w-3.5 transition-transform duration-200 ${
                minimized ? '-rotate-90' : 'rotate-0'
              }`}
              viewBox="0 0 16 16"
              fill="none"
            >
              <path
                d="M4 6L8 10L12 6"
                stroke="currentColor"
                strokeWidth="1.5"
                strokeLinecap="square"
              />
            </svg>
          </button>
        </div>
      </header>

      {/* Corpo da Tabela (oculto quando minimizado) */}
      {minimized ? (
        <div className="flex flex-wrap items-center justify-between gap-3 bg-[#0E0E11] px-5 py-2.5 text-xs text-[#8E8E98]">
          <span>
            Tabela minimizada —{' '}
            <strong className="font-mono text-[#D8D8DF]">{items.length}</strong> tênis nesta etapa
            {nextStageTitle ? ` (próximo destino: ${nextStageTitle})` : ''}.
          </span>
          <button
            type="button"
            onClick={onToggleMinimize}
            className="font-mono text-xs text-[#C8FF00] underline-offset-4 hover:underline"
          >
            Mostrar linhas
          </button>
        </div>
      ) : items.length === 0 ? (
        <div className="flex flex-col items-center justify-center gap-1 bg-[#0E0E11] px-6 py-8 text-center">
          <p className="text-xs font-medium text-[#8E8E98]">
            Nenhum tênis estacionado em {title}.
          </p>
          {nextStageTitle && (
            <p className="font-mono text-[11px] text-[#666670]">
              Assim que um tênis atingir 100% da etapa anterior, ele migrará automaticamente para
              cá.
            </p>
          )}
        </div>
      ) : (
        <div className="overflow-x-auto">
          <table className="w-full border-collapse text-left text-xs">
            <thead>
              <tr className="border-b border-white/10 bg-[#0C0C0D] font-mono text-[11px] uppercase tracking-wider text-[#8E8E98]">
                <th className="w-11 px-4 py-3 text-center">Sel.</th>
                <th className="px-4 py-3">Tênis / Identificação</th>
                <th className="px-4 py-3">Status & Estado Operacional</th>
                <th className="min-w-72 px-4 py-3">
                  Progresso da Etapa · Quanto Falta p/ Próxima
                </th>
                <th className="px-4 py-3">Telemetria / Diagnóstico</th>
                <th className="px-4 py-3 text-right">Ações Individuais</th>
              </tr>
            </thead>
            <tbody className="divide-y divide-white/8">
              {items.map((item) => {
                const isSelected = selectedIds.has(item.id)
                const isBusy = busyIds.has(item.id)
                const isFocused = item.id === focusedId
                const targets = item.allowed_rollback_targets || []
                const totalAttempts =
                  (item.collection_attempts || 0) +
                  (item.validation_attempts || 0) +
                  (item.vectorization_attempts || 0)

                const { stagePct, remainingPct, globalPct, nextLabel, substepText } =
                  computeStageProgress(item, stageNumber)

                const isActive = ACTIVE_STATUSES.has(item.status) && !item.paused
                const isFailed = item.status?.endsWith('_failed')
                const badgeMeta = STATUS_BADGE_META[item.status] || {
                  label: item.status,
                  tone: 'border-white/15 bg-white/5 text-[#D8D8DF]',
                }

                const barColor = item.paused
                  ? 'bg-amber-400'
                  : isFailed
                    ? 'bg-[#FF3B1D]'
                    : stagePct >= 100
                      ? 'bg-emerald-400'
                      : isActive
                        ? 'bg-[#C8FF00]'
                        : 'bg-sky-400'

                const thumbSrc = resolveSneakerImage(item)

                return (
                  <tr
                    key={item.id}
                    className={`transition-colors duration-150 ${
                      isSelected
                        ? 'bg-[#C8FF00]/[0.06]'
                        : isFocused
                          ? 'bg-white/[0.05]'
                          : 'hover:bg-white/[0.025]'
                    }`}
                  >
                    {/* Coluna 1: Checkbox individual */}
                    <td className="px-4 py-3.5 text-center align-middle">
                      <label className="inline-flex cursor-pointer items-center justify-center">
                        <input
                          type="checkbox"
                          checked={isSelected}
                          onChange={() => onToggleSelectOne?.(item.id)}
                          aria-label={`Selecionar ${item.name}`}
                          className="peer sr-only"
                        />
                        <span
                          className={`flex h-4 w-4 items-center justify-center border transition-colors ${
                            isSelected
                              ? 'border-[#C8FF00] bg-[#C8FF00] text-[#0C0C0D]'
                              : 'border-white/25 bg-[#0C0C0D] hover:border-white/50'
                          }`}
                        >
                          {isSelected && (
                            <svg className="h-3 w-3" viewBox="0 0 16 16" fill="none">
                              <path
                                d="M3.5 8.5L6.5 11.5L12.5 4.5"
                                stroke="currentColor"
                                strokeWidth="2"
                                strokeLinecap="square"
                              />
                            </svg>
                          )}
                        </span>
                      </label>
                    </td>

                    {/* Coluna 2: Tênis + Thumbnail + Marca/Categoria */}
                    <td className="px-4 py-3.5 align-middle">
                      <div className="flex items-center gap-3">
                        <div className="h-11 w-14 shrink-0 overflow-hidden border border-white/10 bg-[#0C0C0D]">
                          <img
                            src={thumbSrc}
                            alt={item.name}
                            loading="lazy"
                            className="h-full w-full object-cover"
                          />
                        </div>
                        <div className="min-w-0">
                          <div className="flex flex-wrap items-center gap-2">
                            <span className="font-semibold text-[#F4F4F0]">{item.name}</span>
                            {isFocused && (
                              <span className="border border-[#C8FF00]/50 bg-[#C8FF00]/15 px-1.5 py-0.5 font-mono text-[10px] font-bold uppercase text-[#C8FF00]">
                                Evento Ao Vivo
                              </span>
                            )}
                          </div>
                          <div className="mt-0.5 flex flex-wrap items-center gap-2 font-mono text-[11px] text-[#8E8E98]">
                            <span>
                              {[item.brand, item.category].filter(Boolean).join(' · ') ||
                                'Calçado Esportivo'}
                            </span>
                            {item.price && <span>· {item.price}</span>}
                            <span className="text-[#666672]">#{item.id.slice(-6)}</span>
                          </div>
                        </div>
                      </div>
                    </td>

                    {/* Coluna 3: Status / Congelado / Ativo */}
                    <td className="px-4 py-3.5 align-middle">
                      <div className="flex flex-wrap items-center gap-1.5">
                        <span
                          className={`inline-flex items-center gap-1.5 border px-2 py-0.5 font-mono text-[11px] font-medium ${badgeMeta.tone}`}
                        >
                          {isActive && (
                            <span className="h-1.5 w-1.5 animate-ping bg-current" />
                          )}
                          {badgeMeta.label}
                        </span>

                        {item.paused && (
                          <span
                            className="inline-flex items-center gap-1 border border-amber-400/45 bg-amber-400/15 px-2 py-0.5 font-mono text-[11px] font-semibold text-amber-300"
                            title={item.paused_reason || 'Processo congelado pelo operador'}
                          >
                            Congelado
                          </span>
                        )}
                      </div>
                      {item.paused && item.paused_reason && (
                        <p className="mt-1 max-w-52 truncate text-[11px] text-amber-300/80">
                          {item.paused_reason}
                        </p>
                      )}
                    </td>

                    {/* Coluna 4: Porcentagem da Etapa + Quanto falta para a próxima etapa */}
                    <td className="px-4 py-3.5 align-middle">
                      <div className="flex flex-wrap items-baseline justify-between gap-2">
                        <div className="flex items-center gap-2">
                          <span className="font-mono text-sm font-bold tabular-nums text-[#F4F4F0]">
                            {stagePct}%
                          </span>
                          <span className="text-[11px] text-[#9A9AA4]">desta etapa</span>
                        </div>

                        <span
                          className={`border px-2 py-0.5 font-mono text-[11px] font-semibold tabular-nums ${
                            remainingPct === 0
                              ? 'border-emerald-400/40 bg-emerald-400/10 text-emerald-300'
                              : 'border-white/12 bg-[#0C0C0D] text-[#C8FF00]'
                          }`}
                        >
                          {remainingPct === 0
                            ? '100% Concluído'
                            : `Falta ${remainingPct}% p/ ${nextLabel}`}
                        </span>
                      </div>

                      {/* Barra de Progresso da Etapa */}
                      <div className="mt-2 h-2 w-full overflow-hidden bg-[#0C0C0D] ring-1 ring-inset ring-white/10">
                        <div
                          className={`h-full transition-all duration-300 ${barColor}`}
                          style={{ width: `${Math.min(100, Math.max(4, stagePct))}%` }}
                        />
                      </div>

                      <div className="mt-1.5 flex items-center justify-between gap-2 text-[11px] text-[#8E8E98]">
                        <span className="truncate" title={substepText}>
                          {substepText}
                        </span>
                        <span className="shrink-0 font-mono tabular-nums text-[#6E6E78]">
                          Global: {globalPct}%
                        </span>
                      </div>
                    </td>

                    {/* Coluna 5: Telemetria / Evidências / Tentativas / Erro */}
                    <td className="max-w-xs px-4 py-3.5 align-middle">
                      <div className="flex flex-wrap items-center gap-2 font-mono text-[11px] text-[#C8C8D2]">
                        <span>Tentativas: {totalAttempts}/3</span>
                        {item.source_count > 0 && (
                          <span className="border border-emerald-400/30 bg-emerald-400/10 px-1.5 py-0.5 text-emerald-300">
                            {item.source_count} evidência(s)
                          </span>
                        )}
                      </div>
                      {item.last_error ? (
                        <p
                          className="mt-1 truncate font-mono text-[11px] text-[#FF8A75]"
                          title={item.last_error}
                        >
                          {item.last_error}
                        </p>
                      ) : (
                        <p className="mt-1 text-[11px] text-[#6E6E78]">Sem alertas registrados</p>
                      )}
                    </td>

                    {/* Coluna 6: Controles Individuais (Congelar/Retomar + Rollback para qualquer etapa) */}
                    <td className="px-4 py-3.5 text-right align-middle">
                      <div className="flex flex-wrap items-center justify-end gap-2">
                        {item.paused ? (
                          <button
                            type="button"
                            disabled={isBusy}
                            onClick={() => onResume?.(item)}
                            className="border border-emerald-400/40 bg-emerald-400/15 px-2.5 py-1 font-mono text-[11px] font-semibold text-emerald-200 transition-colors hover:bg-emerald-400/25 disabled:opacity-40"
                          >
                            Descongelar
                          </button>
                        ) : (
                          <button
                            type="button"
                            disabled={isBusy}
                            onClick={() => onPause?.(item)}
                            className="border border-amber-400/40 bg-amber-400/15 px-2.5 py-1 font-mono text-[11px] font-semibold text-amber-200 transition-colors hover:bg-amber-400/25 disabled:opacity-40"
                          >
                            Congelar
                          </button>
                        )}

                        {targets.length > 0 && (
                          <div className="flex items-center gap-1">
                            <select
                              aria-label={`Escolher etapa de rollback para ${item.name}`}
                              disabled={isBusy}
                              value={selectedTargets[item.id] || targets[0]}
                              onChange={(e) =>
                                setSelectedTargets((prev) => ({
                                  ...prev,
                                  [item.id]: e.target.value,
                                }))
                              }
                              className="border border-white/15 bg-[#0C0C0D] px-2 py-1 font-mono text-[11px] text-[#E4E4EC] focus:border-[#C8FF00] focus:outline-none"
                            >
                              {targets.map((target) => (
                                <option key={target} value={target}>
                                  {STAGE_TARGET_LABELS[target] || target}
                                </option>
                              ))}
                            </select>
                            <button
                              type="button"
                              disabled={isBusy}
                              onClick={() => handleRollbackClick(item)}
                              className="border border-white/20 bg-white/[0.06] px-2.5 py-1 font-mono text-[11px] font-semibold text-[#F4F4F0] transition-colors hover:border-[#C8FF00] hover:text-[#C8FF00] disabled:opacity-40"
                            >
                              Rollback
                            </button>
                          </div>
                        )}
                      </div>
                    </td>
                  </tr>
                )
              })}
            </tbody>
          </table>
        </div>
      )}
    </section>
  )
}
