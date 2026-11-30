import { useCallback, useEffect, useMemo, useState } from 'react'
import { getCurrentUser, logout } from './api/client'
import { useI18n } from './i18n/useI18n.js'
import { CommandPalette } from './components/CommandPalette'
import { CompareBar } from './components/CompareBar'
import { ErrorBoundary } from './components/ErrorBoundary'
import { Navbar } from './components/Navbar'
import { SneakerDrawer } from './components/SneakerDrawer'
import { AuthPage } from './pages/AuthPage'
import { CatalogPage } from './pages/CatalogPage'
import { ChatPage } from './pages/ChatPage'
import { ComparePage } from './pages/ComparePage'
import { LandingPage } from './pages/LandingPage'
import { LoginPage } from './pages/LoginPage'
import { PipelineDashboard } from './pages/PipelineDashboard'
import { SneakerDetailPage } from './pages/SneakerDetailPage'
import { hasComparableMetrics } from './utils/format'

const COMPARE_STORAGE_KEY = 'trainki_compare_items'

function loadStoredCompare() {
  try {
    const raw = sessionStorage.getItem(COMPARE_STORAGE_KEY)
    const parsed = raw ? JSON.parse(raw) : []
    return Array.isArray(parsed) ? parsed : []
  } catch {
    return []
  }
}

export function App() {
  const { t } = useI18n()
  const [locationState, setLocationState] = useState(() => ({
    pathname: window.location.pathname || '/',
    search: window.location.search || '',
  }))
  const [user, setUser] = useState(null)
  const [checkingAuth, setCheckingAuth] = useState(true)
  const [compareItems, setCompareItems] = useState(loadStoredCompare)
  const [paletteOpen, setPaletteOpen] = useState(false)
  const [inspectedSneaker, setInspectedSneaker] = useState(null)

  useEffect(() => {
    const handlePop = () => {
      setLocationState({
        pathname: window.location.pathname || '/',
        search: window.location.search || '',
      })
    }
    window.addEventListener('popstate', handlePop)
    return () => window.removeEventListener('popstate', handlePop)
  }, [])

  // Atalho global ⌘K / Ctrl+K (0ms de abertura — regra Raycast do emil-design-eng)
  useEffect(() => {
    const handleGlobalKey = (e) => {
      if ((e.metaKey || e.ctrlKey) && e.key.toLowerCase() === 'k') {
        e.preventDefault()
        setPaletteOpen((prev) => !prev)
      }
    }
    window.addEventListener('keydown', handleGlobalKey)
    return () => window.removeEventListener('keydown', handleGlobalKey)
  }, [])

  useEffect(() => {
    try {
      sessionStorage.setItem(COMPARE_STORAGE_KEY, JSON.stringify(compareItems))
    } catch {
      // ignora erro de storage
    }
  }, [compareItems])

  useEffect(() => {
    let active = true
    getCurrentUser()
      .then((u) => {
        if (active) setUser(u)
      })
      .catch(() => {
        if (active) setUser(null)
      })
      .finally(() => {
        if (active) setCheckingAuth(false)
      })
    return () => {
      active = false
    }
  }, [])

  const navigate = useCallback((to) => {
    const url = new URL(to, window.location.origin)
    window.history.pushState({}, '', `${url.pathname}${url.search}`)
    setLocationState({ pathname: url.pathname, search: url.search })
    window.scrollTo({ top: 0, behavior: 'auto' })
  }, [])

  const handleLogout = async () => {
    try {
      await logout()
    } finally {
      setUser(null)
    }
  }

  const toggleCompare = useCallback((sneaker) => {
    if (!sneaker?.id || !hasComparableMetrics(sneaker)) return
    setCompareItems((prev) => {
      const exists = prev.some((item) => item.id === sneaker.id)
      if (exists) {
        return prev.filter((item) => item.id !== sneaker.id)
      }
      if (prev.length >= 4) {
        return [...prev.slice(1), { id: sneaker.id, name: sneaker.name }]
      }
      return [...prev, { id: sneaker.id, name: sneaker.name }]
    })
  }, [])

  const removeCompare = useCallback((id) => {
    setCompareItems((prev) => prev.filter((item) => item.id !== id))
  }, [])

  const clearCompare = useCallback(() => {
    setCompareItems([])
  }, [])

  const compareIds = useMemo(() => compareItems.map((i) => i.id), [compareItems])
  const { pathname, search } = locationState

  // Rota /admin preservada intacta
  if (pathname.startsWith('/admin')) {
    if (checkingAuth) {
      return (
        <div className="flex min-h-screen items-center justify-center bg-slate-950 text-sm text-slate-400">
          Verificando sessão...
        </div>
      )
    }
    if (!user) {
      return <LoginPage onLoginSuccess={setUser} />
    }
    if (user.role !== 'admin') {
      return (
        <div className="flex min-h-screen flex-col items-center justify-center gap-4 bg-slate-950 px-4 text-center text-slate-200">
          <p className="text-sm">
            {t('app.adminRestrictedDesc')} (<strong>{user.role}</strong>)
          </p>
          <div className="flex gap-2">
            <button
              type="button"
              onClick={() => navigate('/')}
              className="rounded-lg border border-slate-700 bg-slate-900 px-4 py-2 text-xs hover:bg-slate-800"
            >
              {t('palette.cmdHome')}
            </button>
            <button
              type="button"
              onClick={handleLogout}
              className="rounded-lg border border-slate-700 bg-slate-900 px-4 py-2 text-xs hover:bg-slate-800"
            >
              {t('nav.logout')}
            </button>
          </div>
        </div>
      )
    }
    return <PipelineDashboard user={user} onLogout={handleLogout} onNavigate={navigate} />
  }

  const sneakerDetailMatch = pathname.match(/^\/sneakers\/([^/]+)$/)
  const showCompareBar =
    pathname === '/' ||
    pathname === '/sneakers' ||
    Boolean(sneakerDetailMatch) ||
    pathname === '/chat'

  const nextParam = new URLSearchParams(search).get('next') || '/chat'

  let pageContent = null
  if (pathname === '/') {
    pageContent = (
      <LandingPage
        onNavigate={navigate}
        onInspectSneaker={setInspectedSneaker}
        onOpenSearch={() => setPaletteOpen(true)}
        compareIds={compareIds}
        onToggleCompare={toggleCompare}
      />
    )
  } else if (pathname === '/sneakers') {
    pageContent = (
      <CatalogPage
        searchQuery={search}
        compareIds={compareIds}
        onToggleCompare={toggleCompare}
        onInspectSneaker={setInspectedSneaker}
        onNavigate={navigate}
      />
    )
  } else if (sneakerDetailMatch) {
    pageContent = (
      <SneakerDetailPage
        sneakerId={decodeURIComponent(sneakerDetailMatch[1])}
        compareIds={compareIds}
        onToggleCompare={toggleCompare}
        onNavigate={navigate}
      />
    )
  } else if (pathname === '/compare') {
    pageContent = (
      <ComparePage
        searchQuery={search}
        compareIds={compareIds}
        onRemoveCompare={removeCompare}
        onClearCompare={clearCompare}
        onNavigate={navigate}
      />
    )
  } else if (pathname === '/chat') {
    pageContent = (
      <ChatPage
        user={user}
        compareIds={compareIds}
        onToggleCompare={toggleCompare}
        onInspectSneaker={setInspectedSneaker}
        onSessionExpired={() => setUser(null)}
        onNavigate={navigate}
      />
    )
  } else if (pathname === '/login') {
    pageContent = (
      <AuthPage onAuthSuccess={setUser} nextPath={nextParam} onNavigate={navigate} />
    )
  } else {
    pageContent = (
      <LandingPage
        onNavigate={navigate}
        onInspectSneaker={setInspectedSneaker}
        onOpenSearch={() => setPaletteOpen(true)}
        compareIds={compareIds}
        onToggleCompare={toggleCompare}
      />
    )
  }

  return (
    <div className="min-h-screen bg-[#F4F4F0] text-[#0C0C0D]">
      <Navbar
        currentPath={pathname}
        onNavigate={navigate}
        onOpenSearch={() => setPaletteOpen(true)}
        compareCount={compareItems.length}
        user={user}
        checkingAuth={checkingAuth}
        onLogout={handleLogout}
      />

      <main key={pathname} className="stage-enter">
        <ErrorBoundary onReset={() => navigate('/')}>{pageContent}</ErrorBoundary>
      </main>

      <SneakerDrawer
        sneakerSummary={inspectedSneaker}
        onClose={() => setInspectedSneaker(null)}
        compareIds={compareIds}
        onToggleCompare={toggleCompare}
        onOpenFullPage={(id) => navigate(`/sneakers/${id}`)}
      />

      <CommandPalette
        open={paletteOpen}
        onClose={() => setPaletteOpen(false)}
        onNavigate={navigate}
        onInspectSneaker={setInspectedSneaker}
      />

      {showCompareBar && (
        <CompareBar
          selectedSneakers={compareItems}
          onRemove={removeCompare}
          onClear={clearCompare}
          onGoCompare={() => navigate(`/compare?ids=${compareIds.join(',')}`)}
        />
      )}
    </div>
  )
}

export default App
