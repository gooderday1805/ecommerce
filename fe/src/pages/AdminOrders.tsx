import { useState } from 'react'
import { Link, useSearchParams } from 'react-router'
import { api, type OrderStatus } from '../lib/api'
import { dateTime, NEXT_STATUS, STATUS_LABEL, STATUSES, vnd } from '../lib/format'
import { useToast } from '../lib/toast'
import { useAsync } from '../lib/useAsync'
import { Empty, ErrorState, Pagination, Spinner, StatusBadge } from '../components/ui'

export function AdminOrders() {
  const [params, setParams] = useSearchParams()
  const raw = params.get('status') ?? ''
  const status = (STATUSES as string[]).includes(raw) ? raw : ''
  const page = Math.max(1, Number(params.get('page')) || 1)
  const { data, error, loading, reload } = useAsync(() => api.listOrders({ status, page, size: 20 }), [status, page])
  const [busy, setBusy] = useState<string>()
  const toast = useToast()

  const move = async (code: string, next: OrderStatus) => {
    if (next === 'CANCELLED' && !confirm(`Hủy đơn ${code}? Tồn kho sẽ được hoàn lại.`)) return
    setBusy(code)
    try {
      await api.updateOrderStatus(code, next)
      toast.success(`${code} → ${STATUS_LABEL[next]}`)
      reload()
    } catch (e) {
      toast.error(e)
      reload() // trạng thái có thể đã bị người khác đổi (INVALID_STATUS)
    } finally {
      setBusy(undefined)
    }
  }

  return (
    <>
      <div className="page-head">
        <h1 className="page-title">Quản lý đơn hàng</h1>
        <button className="btn btn-ghost btn-sm" onClick={reload} disabled={loading}>
          ↻ Làm mới
        </button>
      </div>
      <div className="tabs tabs-wrap" role="tablist" aria-label="Lọc theo trạng thái">
        {['', ...STATUSES].map((s) => (
          <button
            key={s || 'all'}
            role="tab"
            aria-selected={status === s}
            className={`tab ${status === s ? 'tab-active' : ''}`}
            onClick={() => setParams(s ? { status: s } : {})}
          >
            {s ? STATUS_LABEL[s as OrderStatus] : 'Tất cả'}
          </button>
        ))}
      </div>

      {loading && !data ? (
        <Spinner />
      ) : error ? (
        <ErrorState error={error} onRetry={reload} />
      ) : data && data.items.length === 0 ? (
        <Empty title="Không có đơn hàng" />
      ) : (
        data && (
          <div className={`panel panel-flush table-wrap ${loading ? 'is-loading' : ''}`}>
            <table className="table table-admin">
              <thead>
                <tr>
                  <th>Mã đơn</th>
                  <th>Khách hàng</th>
                  <th>Sản phẩm</th>
                  <th className="right">Tổng</th>
                  <th>Trạng thái</th>
                  <th />
                </tr>
              </thead>
              <tbody>
                {data.items.map((o) => (
                  <tr key={o.code}>
                    <td>
                      <Link to={`/orders/${o.code}`} className="mono">
                        {o.code}
                      </Link>
                      <div className="muted small">{dateTime(o.created_at)}</div>
                    </td>
                    <td>
                      {o.customer_name}
                      <div className="muted small">{o.phone}</div>
                    </td>
                    <td className="small">
                      {o.items.map((it) => (
                        <div key={it.product_id}>
                          {it.quantity} × {it.product_name}
                        </div>
                      ))}
                    </td>
                    <td className="right nowrap">{vnd(o.total)}</td>
                    <td>
                      <StatusBadge status={o.status} />
                    </td>
                    <td className="right nowrap">
                      {NEXT_STATUS[o.status].map((n) => (
                        <button
                          key={n}
                          className={`btn btn-sm ${n === 'CANCELLED' ? 'btn-danger' : 'btn-ghost'}`}
                          disabled={busy === o.code}
                          onClick={() => move(o.code, n)}
                        >
                          {n === 'CANCELLED' ? 'Hủy' : `→ ${STATUS_LABEL[n]}`}
                        </button>
                      ))}
                    </td>
                  </tr>
                ))}
              </tbody>
            </table>
          </div>
        )
      )}
      {data && (
        <Pagination
          page={data.page}
          size={data.size}
          total={data.total}
          onChange={(p) => setParams({ ...(status ? { status } : {}), page: String(p) })}
        />
      )}
    </>
  )
}
