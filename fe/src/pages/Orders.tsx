import { useState } from 'react'
import { Link, useLocation, useNavigate, useParams } from 'react-router'
import { api } from '../lib/api'
import { dateTime, ORDER_CODE_RE, ORDER_FLOW, STATUS_LABEL, vnd } from '../lib/format'
import { useToast } from '../lib/toast'
import { useAsync } from '../lib/useAsync'
import { ErrorState, Spinner, StatusBadge } from '../components/ui'

export function OrderLookup() {
  const [code, setCode] = useState('')
  const [hint, setHint] = useState<string>()
  const navigate = useNavigate()
  return (
    <div className="lookup">
      <h1 className="page-title">Tra cứu đơn hàng</h1>
      <p className="muted">Nhập mã đơn bạn nhận được sau khi đặt hàng (dạng KB-20261124-1A2B3C4D).</p>
      <form
        className="search search-lg"
        role="search"
        onSubmit={(e) => {
          e.preventDefault()
          const c = code.trim().toUpperCase()
          if (!c) return
          if (!ORDER_CODE_RE.test(c)) return setHint('Mã đơn chưa đúng định dạng KB-YYYYMMDD-XXXXXXXX')
          navigate(`/orders/${c}`)
        }}
      >
        <input
          className="mono"
          placeholder="KB-…"
          aria-label="Mã đơn hàng"
          value={code}
          onChange={(e) => {
            setCode(e.target.value)
            setHint(undefined)
          }}
          autoFocus
        />
        <button className="btn btn-primary">Tra cứu</button>
      </form>
      {hint && <p className="text-warn small">{hint}</p>}
    </div>
  )
}

export function OrderDetail() {
  const code = useParams().code ?? ''
  const justCreated = (useLocation().state as { justCreated?: boolean } | null)?.justCreated
  const { data: o, error, loading, reload } = useAsync(() => api.getOrder(code), [code])
  const toast = useToast()

  if (loading && !o) return <Spinner label="Đang tải đơn hàng…" />
  if (error || !o)
    return (
      <ErrorState error={error} onRetry={reload}>
        <Link to="/orders" className="btn btn-ghost">
          ← Tra cứu mã khác
        </Link>
      </ErrorState>
    )

  const step = ORDER_FLOW.indexOf(o.status)
  const copy = () =>
    navigator.clipboard?.writeText(o.code).then(
      () => toast.success('Đã sao chép mã đơn'),
      () => undefined,
    )

  return (
    <div className="order">
      {justCreated && (
        <div className="success-banner">
          <strong>Cảm ơn bạn đã đặt hàng!</strong> Hãy lưu lại mã đơn <code>{o.code}</code> để tra cứu.
        </div>
      )}
      <div className="order-head">
        <div>
          <p className="eyebrow">Đơn hàng</p>
          <h1 className="mono">
            {o.code}{' '}
            <button className="btn btn-ghost btn-sm" onClick={copy} aria-label="Sao chép mã đơn">
              Sao chép
            </button>
          </h1>
          <p className="muted">Đặt lúc {dateTime(o.created_at)}</p>
        </div>
        <div className="row">
          <StatusBadge status={o.status} />
          <button className="btn btn-ghost btn-sm" onClick={reload} disabled={loading}>
            ↻ Cập nhật
          </button>
        </div>
      </div>

      {o.status === 'CANCELLED' ? (
        <div className="panel muted">Đơn hàng đã bị hủy. Tồn kho đã được hoàn lại.</div>
      ) : (
        <ol className="steps">
          {ORDER_FLOW.map((s, i) => (
            <li key={s} className={i <= step ? 'step-done' : ''} aria-current={i === step ? 'step' : undefined}>
              <span className="step-dot">{i < step || o.status === 'DONE' ? '✓' : i + 1}</span>
              {STATUS_LABEL[s]}
            </li>
          ))}
        </ol>
      )}

      <div className="order-grid">
        <section className="panel">
          <h2>Sản phẩm</h2>
          <table className="table">
            <tbody>
              {o.items.map((it) => (
                <tr key={it.product_id}>
                  <td>
                    <Link to={`/products/${it.product_id}`}>{it.product_name}</Link>
                    <div className="muted small">
                      {vnd(it.unit_price)} × {it.quantity}
                    </div>
                  </td>
                  <td className="right">{vnd(it.unit_price * it.quantity)}</td>
                </tr>
              ))}
            </tbody>
            <tfoot>
              <tr>
                <td>Tổng cộng</td>
                <td className="right price">{vnd(o.total)}</td>
              </tr>
            </tfoot>
          </table>
        </section>
        <section className="panel">
          <h2>Giao tới</h2>
          <p>
            <strong>{o.customer_name}</strong>
          </p>
          <p className="muted">{o.phone}</p>
          <p className="muted pre-line">{o.address}</p>
          <p className="muted small">Thanh toán khi nhận hàng (COD)</p>
        </section>
      </div>
    </div>
  )
}
