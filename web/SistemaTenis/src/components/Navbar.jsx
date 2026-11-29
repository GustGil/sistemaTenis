export function Navbar({
  currentPath,
  onNavigate,
  onOpenSearch,
  compareCount,
  user,
  checkingAuth = false,
  onLogout,
}) {
  const navItems = [
    { label: 'Explorar', path: '/' },
    { label: 'Mural', path: '/sneakers' },
    {
      label: compareCount > 0 ? `Arena (${compareCount})` : 'Arena',
      path: '/compare',
      highlight: compareCount >= 2,
    },
    { label: 'Consultor IA', path: '/chat', dot: true },
  ]

  const isActive = (path) => {
    if (path === '/') return currentPath === '/'
    return currentPath.startsWith(path)
  }

  return (
    <header className="dark-surface sticky top-0 z-40 border-b border-[#FFFFFF]/10 bg-[#0C0C0D]/90 text-[#FFFFFF] backdrop-blur-xl">
      <div className="flex w-full items-center justify-between gap-3 px-4 py-3 sm:px-8 lg:px-12">
        {/* Marca */}
        <button
          type="button"
          onClick={() => onNavigate('/')}
          className="pressable inline-flex items-center gap-3 text-left"
        >
          <span className="inline-flex h-7 w-7 items-center justify-center bg-[#C8FF00] font-display text-base font-black tracking-normal text-[#0C0C0D]">
            T
          </span>
          <span className="font-display text-2xl font-extrabold uppercase tracking-tight text-[#FFFFFF]">
            TRAINKI<span className="text-[#C8FF00]">®</span>
          </span>
        </button>

        {/* Pílula central editorial */}
        <nav
          className="hidden items-center gap-1 rounded-full bg-[#FFFFFF]/[0.07] p-1 md:flex"
          aria-label="Navegação principal"
        >
          {navItems.map((item) => {
            const active = isActive(item.path)
            return (
              <button
                key={item.path}
                type="button"
                aria-current={active ? 'page' : undefined}
                onClick={() => onNavigate(item.path)}
                className={`pressable inline-flex items-center justify-center gap-2 rounded-full px-4 py-1.5 text-xs font-semibold leading-none ${
                  active
                    ? 'bg-[#FFFFFF] text-[#0C0C0D]'
                    : item.highlight
                      ? 'bg-[#C8FF00] text-[#0C0C0D]'
                      : 'text-[#FFFFFF]/70 hover:text-[#FFFFFF]'
                }`}
              >
                {item.dot && (
                  <span
                    className={`h-1.5 w-1.5 rounded-full ${
                      active ? 'bg-[#0C0C0D]' : 'bg-[#C8FF00]'
                    }`}
                  />
                )}
                <span>{item.label}</span>
              </button>
            )
          })}
        </nav>

        {/* Ações rápidas: Busca ⌘K + Sessão */}
        <div className="flex items-center gap-2">
          <button
            type="button"
            onClick={onOpenSearch}
            aria-label="Buscar tênis ou comandos (Ctrl+K)"
            className="pressable inline-flex items-center gap-2.5 rounded-full bg-[#FFFFFF]/[0.08] px-3.5 py-1.5 text-xs text-[#FFFFFF]/80 hover:bg-[#FFFFFF]/14 hover:text-[#FFFFFF]"
          >
            <span>Buscar</span>
            <kbd className="hidden rounded bg-[#FFFFFF]/12 px-1.5 py-0.5 font-mono-tech text-[10px] text-[#C8FF00] sm:inline">
              ⌘K
            </kbd>
          </button>

          {checkingAuth ? (
            <span className="h-7 w-16 animate-pulse rounded-full bg-[#FFFFFF]/10" aria-hidden="true" />
          ) : user ? (
            <>
              {user.role === 'admin' && (
                <button
                  type="button"
                  onClick={() => onNavigate('/admin')}
                  className="pressable rounded-full bg-[#FFFFFF]/10 px-3 py-1.5 font-mono-tech text-[10px] font-bold text-[#C8FF00] hover:bg-[#FFFFFF]/18"
                >
                  ADMIN
                </button>
              )}
              <button
                type="button"
                onClick={onLogout}
                className="pressable rounded-full border border-[#FFFFFF]/15 px-3 py-1.5 text-xs font-medium text-[#FFFFFF]/75 hover:border-[#FFFFFF]/40 hover:text-[#FFFFFF]"
              >
                Sair
              </button>
            </>
          ) : (
            <button
              type="button"
              onClick={() => onNavigate('/login')}
              className="pressable rounded-full bg-[#C8FF00] px-4 py-1.5 text-xs font-bold uppercase tracking-wider text-[#0C0C0D] hover:bg-[#B8EC00]"
            >
              Entrar
            </button>
          )}
        </div>
      </div>

      {/* Sub-barra móvel */}
      <nav
        className="flex items-center gap-1.5 overflow-x-auto border-t border-[#FFFFFF]/10 px-4 py-2 md:hidden"
        aria-label="Navegação móvel"
      >
        {navItems.map((item) => {
          const active = isActive(item.path)
          return (
            <button
              key={item.path}
              type="button"
              aria-current={active ? 'page' : undefined}
              onClick={() => onNavigate(item.path)}
              className={`pressable inline-flex shrink-0 items-center gap-1.5 rounded-full px-3.5 py-1.5 text-xs font-semibold leading-none ${
                active
                  ? 'bg-[#FFFFFF] text-[#0C0C0D]'
                  : item.highlight
                    ? 'bg-[#C8FF00] text-[#0C0C0D]'
                    : 'bg-[#FFFFFF]/[0.08] text-[#FFFFFF]/75'
              }`}
            >
              {item.dot && (
                <span
                  className={`h-1.5 w-1.5 rounded-full ${active ? 'bg-[#0C0C0D]' : 'bg-[#C8FF00]'}`}
                />
              )}
              <span>{item.label}</span>
            </button>
          )
        })}
      </nav>
    </header>
  )
}
