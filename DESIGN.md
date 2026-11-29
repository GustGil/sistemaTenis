# DESIGN.md — TRAINKI® (Editorial Footwear Biomechanics System)

## Direction Contract
- **Visual System**: Arquitetura Editorial Esportiva *Nike Running Lab × Awwwards* — layout *full-bleed* estruturado por linhas finas arquitetônicas (`1px solid rgba(12,12,13,0.1)`), escala tipográfica monumental (`Barlow Condensed` `800/900` + `Newsreader` itálico + `JetBrains Mono` tabular) e contraste entre **Alabaster Bone (`#F4F4F0`)**, **Deep Carbon (`#0C0C0D`)** e **Athletic Volt (`#C8FF00`)**.
- **Design Engineering (`emilkowalski/skills`)**:
  - **Command Palette (`⌘K` / `Ctrl+K`)**: abertura e fechamento instantâneos (`0ms`, regra de ações de teclado do `emil-design-eng`).
  - **Gaveta de Inspeção Rápida (`SneakerDrawer`)**: curva Vaul `cubic-bezier(0.32, 0.72, 0, 1)`, mantendo contexto espacial sem recarregar a página.
  - **Manipulação Direta 1:1 (`gestures` & `apple-design`)**: lente de Raio-X e simulador de carga corporal sem re-renders por frame durante arraste e com molas `bounce: 0` amortecidas criticamente.
  - **Mobile-Native**: `-webkit-tap-highlight-color: transparent`, `touch-action: manipulation`, `100svh` no Hero, `font-size: 16px` em inputs touch e `env(safe-area-inset-bottom)`.
- **Preserved Surface**: `/admin` (`PipelineDashboard.jsx` e `LoginPage.jsx`) mantido intacto.
