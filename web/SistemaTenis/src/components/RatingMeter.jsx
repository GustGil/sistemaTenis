export function RatingMeter({
  label,
  value,
  isWinner = false,
  isHighlighted = false,
  compact = false,
  theme = 'light',
  onPointerEnter,
  onPointerLeave,
}) {
  const numeric =
    typeof value === 'number' && Number.isFinite(value) ? Math.max(0, Math.min(100, value)) : 0
  const hasValue = typeof value === 'number' && Number.isFinite(value) && value > 0
  const scale = hasValue ? numeric / 100 : 0
  const isDark = theme === 'dark'

  return (
    <div
      onPointerEnter={onPointerEnter}
      onPointerLeave={onPointerLeave}
      className={`${compact ? 'space-y-1' : 'space-y-1.5'} rounded-lg px-2 py-1 -mx-2 transition-colors duration-150 ${
        isHighlighted
          ? isDark
            ? 'bg-[#FFFFFF]/10'
            : 'bg-[#C8FF00]/30'
          : ''
      }`}
    >
      <div className="flex items-center justify-between gap-2 text-xs">
        <span
          className={`uppercase tracking-wider text-[11px] font-medium ${
            isDark
              ? isHighlighted
                ? 'text-[#FFFFFF]'
                : 'text-[#FFFFFF]/65'
              : isHighlighted
                ? 'text-[#0C0C0D] font-bold'
                : 'text-[#636369]'
          }`}
        >
          {label}
        </span>
        <span
          className={`font-mono-tech text-xs font-bold ${
            isWinner || isHighlighted
              ? isDark
                ? 'text-[#C8FF00]'
                : 'text-[#3A5200]'
              : isDark
                ? 'text-[#FFFFFF]'
                : 'text-[#0C0C0D]'
          }`}
        >
          {hasValue ? `${numeric}` : '—'}
        </span>
      </div>
      <div
        className={`h-1.5 w-full overflow-hidden ${
          isDark ? 'bg-[#FFFFFF]/12' : 'bg-[#0C0C0D]/10'
        }`}
      >
        <div
          className={`h-full w-full origin-left ${
            isWinner || isHighlighted || isDark ? 'bg-[#C8FF00]' : 'bg-[#0C0C0D]'
          }`}
          style={{
            transform: `scaleX(${scale})`,
            transition: 'transform 240ms var(--ease-out), background-color 150ms ease',
          }}
        />
      </div>
    </div>
  )
}
