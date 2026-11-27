import { createContext, useCallback, useContext, useMemo, useState, type ReactNode } from 'react'
import { ApiError } from './api'

type Kind = 'success' | 'error' | 'info'
interface Toast {
  id: number
  kind: Kind
  text: string
  sub?: string
}

interface ToastCtx {
  show: (kind: Kind, text: string, sub?: string) => void
  success: (text: string) => void
  /** Hiện lỗi API kèm request_id để tra log (Loki/Grafana). */
  error: (err: unknown) => void
}

const Ctx = createContext<ToastCtx | null>(null)
let seq = 0

export function ToastProvider({ children }: { children: ReactNode }) {
  const [toasts, setToasts] = useState<Toast[]>([])

  const dismiss = useCallback((id: number) => setToasts((t) => t.filter((x) => x.id !== id)), [])

  const show = useCallback(
    (kind: Kind, text: string, sub?: string) => {
      const id = ++seq
      setToasts((t) => [...t.slice(-3), { id, kind, text, sub }])
      setTimeout(() => dismiss(id), kind === 'error' ? 7000 : 4000)
    },
    [dismiss],
  )

  const value = useMemo<ToastCtx>(
    () => ({
      show,
      success: (text) => show('success', text),
      error: (err) => {
        if (err instanceof ApiError) show('error', err.display, err.requestId ? `request_id: ${err.requestId}` : undefined)
        else show('error', 'Có lỗi xảy ra')
      },
    }),
    [show],
  )

  return (
    <Ctx.Provider value={value}>
      {children}
      <div className="toasts" role="status" aria-live="polite">
        {toasts.map((t) => (
          <div key={t.id} className={`toast toast-${t.kind}`}>
            <span className="toast-dot" aria-hidden />
            <div className="toast-body">
              <div>{t.text}</div>
              {t.sub && <code className="toast-sub">{t.sub}</code>}
            </div>
            <button className="toast-close" onClick={() => dismiss(t.id)} aria-label="Đóng thông báo">
              ✕
            </button>
          </div>
        ))}
      </div>
    </Ctx.Provider>
  )
}

// oxlint-disable-next-line react/only-export-components
export function useToast() {
  const c = useContext(Ctx)
  if (!c) throw new Error('useToast must be used inside ToastProvider')
  return c
}
