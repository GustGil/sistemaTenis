import { Component } from 'react'

export class ErrorBoundary extends Component {
  constructor(props) {
    super(props)
    this.state = { hasError: false, message: '' }
  }

  static getDerivedStateFromError(error) {
    return {
      hasError: true,
      message: error?.message || 'Erro inesperado ao renderizar a interface.',
    }
  }

  render() {
    if (this.state.hasError) {
      return (
        <div className="mx-auto max-w-2xl px-4 py-16 sm:px-6">
          <div role="alert" className="rounded-2xl border border-red-300 bg-red-50 p-8 text-red-950">
            <p className="font-mono-tabular text-xs font-bold uppercase tracking-wider text-red-700">
              FALHA INESPERADA
            </p>
            <h1 className="font-serif-editorial mt-2 text-2xl font-medium text-[#0A0A0B]">
              Não foi possível exibir esta seção.
            </h1>
            <p className="mt-2 text-sm text-red-900">{this.state.message}</p>
            <div className="mt-6 flex flex-wrap gap-3">
              <button
                type="button"
                onClick={() => window.location.reload()}
                className="inline-flex items-center justify-center rounded-xl bg-[#0A0A0B] px-5 py-2.5 text-xs font-bold uppercase leading-none tracking-wider text-[#FFFFFF]"
              >
                Recarregar página
              </button>
              <button
                type="button"
                onClick={() => {
                  this.setState({ hasError: false, message: '' })
                  this.props.onReset?.()
                }}
                className="inline-flex items-center justify-center rounded-xl border border-[#0A0A0B] bg-[#FFFFFF] px-5 py-2.5 text-xs font-bold uppercase leading-none tracking-wider text-[#0A0A0B]"
              >
                Voltar ao Início
              </button>
            </div>
          </div>
        </div>
      )
    }
    return this.props.children
  }
}
