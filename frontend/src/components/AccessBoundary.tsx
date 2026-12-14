import { ShieldAlert } from 'lucide-react'
import { Component, type ReactNode } from 'react'
import { AccessError } from '../store/access'
import { buttonClass } from './ui/Button'

export function AccessDenied({ message, home }: { message: string; home: string }) {
  return (
    <div className="mx-auto flex max-w-md flex-col items-center py-16 text-center">
      <span className="grid size-14 place-items-center rounded-full bg-danger-bg text-danger-fg">
        <ShieldAlert className="size-7" />
      </span>
      <h1 className="mt-5 text-xl font-semibold">Acceso denegado</h1>
      <p className="mt-2 text-sm text-fg-muted">{message}</p>
      <a href={`#${home}`} className={buttonClass('primary', 'mt-6')}>Ir a mi inicio</a>
    </div>
  )
}

/** Convierte cualquier AccessError lanzado por la capa de acceso en una pantalla de "Acceso denegado". */
export class AccessBoundary extends Component<{ children: ReactNode; home: string; resetKey: string }, { error: AccessError | null }> {
  state: { error: AccessError | null } = { error: null }
  static getDerivedStateFromError(error: unknown) {
    if (error instanceof AccessError) return { error }
    throw error
  }
  componentDidUpdate(prev: { resetKey: string }) {
    if (prev.resetKey !== this.props.resetKey && this.state.error) this.setState({ error: null })
  }
  render() {
    if (this.state.error) return <AccessDenied message={this.state.error.message} home={this.props.home} />
    return this.props.children
  }
}
