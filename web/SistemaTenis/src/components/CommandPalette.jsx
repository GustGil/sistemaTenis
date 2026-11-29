import { useEffect, useMemo, useRef, useState } from 'react'
import { listSneakers } from '../api/client'
import { computeAverageRating, formatPrice } from '../utils/format'

const QUICK_COMMANDS = [
  { id: 'nav-catalog', label: 'Abrir Mural de Catálogo', meta: 'ROTA', to: '/sneakers' },
  { id: 'nav-compare', label: 'Abrir Arena de Comparação', meta: 'ROTA', to: '/compare' },
  { id: 'nav-chat', label: 'Consultar Especialista IA', meta: 'IA RAG', to: '/chat' },
  {
    id: 'flt-cush',
    label: 'Filtrar: Amortecimento Alto (≥ 80)',
    meta: 'FILTRO',
    to: '/sneakers?min_cushioning=80',
  },
  {
    id: 'flt-light',
    label: 'Filtrar: Leveza de Competição (≥ 80)',
    meta: 'FILTRO',
    to: '/sneakers?min_weight=80',
  },
]

// Regra emil-design-eng: ações de teclado / command palette têm ZERO animação de abertura/fechamento (0ms).
export function CommandPalette({ open, onClose, onNavigate, onInspectSneaker }) {
  const [query, setQuery] = useState('')
  const [pool, setPool] = useState([])
  const [activeIndex, setActiveIndex] = useState(0)
  const inputRef = useRef(null)
  const loadedRef = useRef(false)

  const handleClose = () => {
    setQuery('')
    setActiveIndex(0)
    onClose?.()
  }

  useEffect(() => {
    if (!open) return
    requestAnimationFrame(() => {
      inputRef.current?.focus()
    })

    if (!loadedRef.current) {
      loadedRef.current = true
      listSneakers({ limit: 60, page: 1 })
        .then(({ items }) => setPool(items))
        .catch(() => {})
    }
  }, [open])

  const entries = useMemo(() => {
    const q = query.trim().toLowerCase()
    const matchedShoes = pool
      .filter((s) => {
        if (!q) return true
        const hay = `${s.name || ''} ${s.brand || ''} ${s.category || ''} ${s.technical_specs?.cushioning_technology || ''}`.toLowerCase()
        return hay.includes(q)
      })
      .slice(0, q ? 8 : 4)
      .map((shoe) => ({
        id: `shoe-${shoe.id}`,
        type: 'shoe',
        shoe,
        label: shoe.name,
        sub: [shoe.brand, shoe.category, formatPrice(shoe)].filter(Boolean).join(' · '),
        score: computeAverageRating(shoe.ratings),
      }))

    const matchedCmds = QUICK_COMMANDS.filter((c) =>
      !q ? true : c.label.toLowerCase().includes(q),
    ).map((cmd) => ({
      ...cmd,
      type: 'cmd',
    }))

    return q ? [...matchedShoes, ...matchedCmds] : [...matchedCmds, ...matchedShoes]
  }, [pool, query])

  if (!open) return null

  const executeEntry = (entry) => {
    if (!entry) return
    handleClose()
    if (entry.type === 'shoe') {
      onInspectSneaker?.(entry.shoe)
    } else if (entry.to) {
      onNavigate?.(entry.to)
    }
  }

  const handleKeyDown = (e) => {
    if (e.key === 'Escape') {
      e.preventDefault()
      handleClose()
      return
    }
    if (e.key === 'ArrowDown') {
      e.preventDefault()
      setActiveIndex((prev) => (entries.length ? (prev + 1) % entries.length : 0))
      return
    }
    if (e.key === 'ArrowUp') {
      e.preventDefault()
      setActiveIndex((prev) =>
        entries.length ? (prev - 1 + entries.length) % entries.length : 0,
      )
      return
    }
    if (e.key === 'Enter' && entries[activeIndex]) {
      e.preventDefault()
      executeEntry(entries[activeIndex])
    }
  }

  return (
    <div
      className="dark-surface fixed inset-0 z-50 flex items-start justify-center bg-[#0C0C0D]/70 px-4 pt-[12vh]"
      onMouseDown={(e) => {
        if (e.target === e.currentTarget) handleClose()
      }}
    >
      <div
        role="dialog"
        aria-modal="true"
        aria-label="Busca rápida do laboratório"
        onKeyDown={handleKeyDown}
        className="w-full max-w-xl overflow-hidden rounded-2xl bg-[#141417] text-[#FFFFFF] shadow-2xl ring-1 ring-[#FFFFFF]/12"
      >
        <div className="flex items-center gap-3 border-b border-[#FFFFFF]/10 px-4 py-3.5">
          <span className="font-mono-tech text-xs font-bold text-[#C8FF00]">⌕</span>
          <input
            ref={inputRef}
            type="text"
            value={query}
            onChange={(e) => {
              setQuery(e.target.value)
              setActiveIndex(0)
            }}
            placeholder="Buscar modelo, espuma, marca ou comando..."
            className="w-full bg-transparent text-sm text-[#FFFFFF] placeholder:text-[#FFFFFF]/40 focus:outline-none"
          />
          <button
            type="button"
            onClick={handleClose}
            className="rounded bg-[#FFFFFF]/10 px-2 py-1 font-mono-tech text-[10px] text-[#FFFFFF]/70 hover:text-[#FFFFFF]"
          >
            ESC
          </button>
        </div>

        <div className="max-h-[55vh] overflow-y-auto p-2">
          {entries.length === 0 ? (
            <div className="px-4 py-8 text-center text-xs text-[#FFFFFF]/50">
              Nenhum resultado para &ldquo;{query}&rdquo;.
            </div>
          ) : (
            entries.map((entry, idx) => {
              const active = idx === activeIndex
              return (
                <button
                  key={entry.id}
                  type="button"
                  onMouseEnter={() => setActiveIndex(idx)}
                  onClick={() => executeEntry(entry)}
                  className={`flex w-full items-center justify-between gap-3 rounded-xl px-3.5 py-2.5 text-left ${
                    active ? 'bg-[#C8FF00] text-[#0C0C0D]' : 'text-[#FFFFFF]/85'
                  }`}
                >
                  <div className="min-w-0">
                    <div className="truncate text-sm font-semibold">{entry.label}</div>
                    {entry.sub && (
                      <div
                        className={`truncate font-mono-tech text-[11px] ${
                          active ? 'text-[#0C0C0D]/75' : 'text-[#FFFFFF]/45'
                        }`}
                      >
                        {entry.sub}
                      </div>
                    )}
                  </div>

                  <span
                    className={`shrink-0 rounded px-2 py-0.5 font-mono-tech text-[10px] font-bold uppercase ${
                      active
                        ? 'bg-[#0C0C0D] text-[#C8FF00]'
                        : 'bg-[#FFFFFF]/10 text-[#FFFFFF]/70'
                    }`}
                  >
                    {entry.type === 'shoe'
                      ? entry.score !== null
                        ? `${entry.score}/100`
                        : 'FICHA'
                      : entry.meta}
                  </span>
                </button>
              )
            })
          )}
        </div>

        <div className="flex items-center justify-between border-t border-[#FFFFFF]/10 bg-[#0C0C0D] px-4 py-2 font-mono-tech text-[10px] text-[#FFFFFF]/45">
          <span>↑↓ navegar · ↵ inspecionar</span>
          <span>TRAINKI QUICK INDEX</span>
        </div>
      </div>
    </div>
  )
}
