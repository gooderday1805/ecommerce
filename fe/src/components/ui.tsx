import { useEffect, useState, type ReactNode } from 'react'
import { ApiError, type Category, type OrderStatus } from '../lib/api'
import { CATEGORY_LABEL, STATUS_LABEL } from '../lib/format'

const GLYPH: Record<Category, string> = { keyboard: 'Esc', switch: 'Sw', keycap: 'Aa' }

/** Ảnh sản phẩm, fallback thành "keycap" khi không có URL hoặc ảnh lỗi. */
export function ProductImage({ src, alt, category, label }: { src: string; alt: string; category: Category; label?: string }) {
  const [broken, setBroken] = useState(false)
  if (!src || broken) {
    return (
      <div className={`img-fallback cat-${category}`} role="img" aria-label={alt}>
        <span className="keycap" aria-hidden>
          <span>{GLYPH[category]}</span>
        </span>
        {label && <span className="img-fallback-label">{label}</span>}
      </div>
    )
  }
  return <img src={src} alt={alt} loading="lazy" onError={() => setBroken(true)} />
}

export function CategoryTag({ category }: { category: Category }) {
  return <span className={`tag cat-${category}`}>{CATEGORY_LABEL[category]}</span>
}

export function StatusBadge({ status }: { status: OrderStatus }) {
  return <span className={`badge badge-${status.toLowerCase()}`}>{STATUS_LABEL[status]}</span>
}

export function StockNote({ stock }: { stock: number }) {
  if (stock <= 0) return <span className="stock stock-out">Hết hàng</span>
  if (stock <= 5) return <span className="stock stock-low">Chỉ còn {stock}</span>
  return <span className="stock stock-ok">Còn hàng</span>
}

/** Spinner chỉ hiện sau 150ms để không nháy khi API trả nhanh. */
export function Spinner({ label = 'Đang tải…' }: { label?: string }) {
  const [visible, setVisible] = useState(false)
  useEffect(() => {
    const t = setTimeout(() => setVisible(true), 150)
    return () => clearTimeout(t)
  }, [])
  return (
    <div className="state" aria-busy="true">
      {visible && (
        <>
          <span className="spinner" />
          <span className="muted">{label}</span>
        </>
      )}
    </div>
  )
}

/** Khối lỗi dùng chung: thông báo thân thiện + nút thử lại, không bao giờ trắng trang. */
export function ErrorState({ error, onRetry, children }: { error: unknown; onRetry?: () => void; children?: ReactNode }) {
  const e = error instanceof ApiError ? error : undefined
  const notFound = e?.code === 'NOT_FOUND'
  return (
    <div className="state state-error" role="alert">
      <div className={`state-icon ${notFound ? 'state-icon-muted' : ''}`}>{notFound ? '?' : '!'}</div>
      <div className="state-title">{e?.display ?? 'Có lỗi xảy ra'}</div>
      {e?.code === 'INTERNAL_ERROR' && <p className="muted small">Máy chủ đang gặp sự cố. Bạn thử lại sau ít phút nhé.</p>}
      {e?.requestId && <code className="muted small">request_id: {e.requestId}</code>}
      <div className="row">
        {onRetry && !notFound && (
          <button className="btn btn-ghost" onClick={onRetry}>
            ↻ Thử lại
          </button>
        )}
        {children}
      </div>
    </div>
  )
}

export function Empty({ title, children }: { title: string; children?: ReactNode }) {
  return (
    <div className="state">
      <div className="state-icon state-icon-muted">∅</div>
      <div className="state-title">{title}</div>
      {children}
    </div>
  )
}

export function Pagination({ page, size, total, onChange }: { page: number; size: number; total: number; onChange: (p: number) => void }) {
  const pages = Math.max(1, Math.ceil(total / Math.max(size, 1)))
  if (pages <= 1) return null
  return (
    <nav className="pagination" aria-label="Phân trang">
      <button className="btn btn-ghost btn-sm" disabled={page <= 1} onClick={() => onChange(page - 1)}>
        ← Trước
      </button>
      <span className="muted">
        Trang {page} / {pages}
      </span>
      <button className="btn btn-ghost btn-sm" disabled={page >= pages} onClick={() => onChange(page + 1)}>
        Sau →
      </button>
    </nav>
  )
}

export function QtyInput({ value, max, onChange }: { value: number; max: number; onChange: (v: number) => void }) {
  const top = Math.max(1, max)
  const clamp = (v: number) => Math.max(1, Math.min(v, top))
  return (
    <div className="qty">
      <button type="button" onClick={() => onChange(clamp(value - 1))} disabled={value <= 1} aria-label="Giảm">
        −
      </button>
      <input
        type="number"
        inputMode="numeric"
        min={1}
        max={top}
        value={value}
        onChange={(e) => onChange(clamp(Math.trunc(Number(e.target.value)) || 1))}
        aria-label="Số lượng"
      />
      <button type="button" onClick={() => onChange(clamp(value + 1))} disabled={value >= top} aria-label="Tăng">
        +
      </button>
    </div>
  )
}

export function Modal({ title, onClose, children }: { title: string; onClose: () => void; children: ReactNode }) {
  useEffect(() => {
    const onKey = (e: KeyboardEvent) => e.key === 'Escape' && onClose()
    window.addEventListener('keydown', onKey)
    return () => window.removeEventListener('keydown', onKey)
  }, [onClose])

  return (
    <div className="modal-backdrop" onMouseDown={onClose}>
      <div className="modal" role="dialog" aria-modal="true" aria-label={title} onMouseDown={(e) => e.stopPropagation()}>
        <div className="modal-head">
          <h3>{title}</h3>
          <button className="icon-btn" onClick={onClose} aria-label="Đóng">
            ✕
          </button>
        </div>
        {children}
      </div>
    </div>
  )
}
