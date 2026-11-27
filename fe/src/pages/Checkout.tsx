import { useState, type FormEvent } from 'react'
import { Link, Navigate, useNavigate } from 'react-router'
import { api, ApiError, errorText } from '../lib/api'
import { useCart } from '../lib/cart'
import { vnd } from '../lib/format'
import { useToast } from '../lib/toast'
import { Summary } from './Cart'

const PHONE_RE = /^[0-9+\-\s]{8,20}$/ // khớp phoneRe ở backend

type Form = { customer_name: string; phone: string; address: string }

export function Checkout() {
  const cart = useCart()
  const toast = useToast()
  const navigate = useNavigate()
  const [form, setForm] = useState<Form>({ customer_name: '', phone: '', address: '' })
  const [submitting, setSubmitting] = useState(false)
  const [error, setError] = useState<ApiError | string>()
  const [done, setDone] = useState(false)

  // Giỏ trống (và không phải vừa đặt xong) → quay về giỏ
  if (cart.lines.length === 0 && !done) return <Navigate to="/cart" replace />

  const submit = async (e: FormEvent) => {
    e.preventDefault()
    const body = {
      customer_name: form.customer_name.trim(),
      phone: form.phone.trim(),
      address: form.address.trim(),
      items: cart.lines.map((l) => ({ product_id: l.product_id, quantity: l.quantity })),
    }
    if (!body.customer_name || !body.address) return setError('Vui lòng nhập đầy đủ họ tên và địa chỉ')
    if (!PHONE_RE.test(body.phone)) return setError('Số điện thoại không hợp lệ (8–20 chữ số)')

    setError(undefined)
    setSubmitting(true)
    try {
      const order = await api.createOrder(body)
      setDone(true)
      cart.clear()
      toast.success(`Đặt hàng thành công! Mã đơn ${order.code}`)
      navigate(`/orders/${order.code}`, { state: { justCreated: true }, replace: true })
    } catch (err) {
      // Lỗi hiện ngay ở form (vd "Không đủ hàng: …") để khách sửa giỏ; toast kèm request_id.
      setError(err instanceof ApiError ? err : errorText(err))
      toast.error(err)
    } finally {
      setSubmitting(false)
    }
  }

  const field = (k: keyof Form) => ({
    value: form[k],
    onChange: (e: { target: { value: string } }) => setForm((f) => ({ ...f, [k]: e.target.value })),
  })

  const apiErr = error instanceof ApiError ? error : undefined

  return (
    <>
      <nav className="breadcrumb" aria-label="Breadcrumb">
        <Link to="/cart">Giỏ hàng</Link>
        <span>/</span>
        <span aria-current="page">Đặt hàng</span>
      </nav>
      <h1 className="page-title">Thông tin đặt hàng</h1>

      <div className="two-col">
        <form className="panel form-stack" onSubmit={submit} noValidate>
          <h2>Giao tới</h2>
          <label>
            Họ và tên
            <input required maxLength={100} autoComplete="name" placeholder="Nguyễn Văn A" {...field('customer_name')} />
          </label>
          <label>
            Số điện thoại
            <input required type="tel" maxLength={20} autoComplete="tel" placeholder="0901 234 567" {...field('phone')} />
          </label>
          <label>
            Địa chỉ nhận hàng
            <textarea required maxLength={500} rows={3} autoComplete="street-address" placeholder="Số nhà, đường, phường, quận, tỉnh/thành" {...field('address')} />
          </label>

          {error && (
            <div className="form-error" role="alert">
              <div>{typeof error === 'string' ? error : error.display}</div>
              {apiErr?.code === 'OUT_OF_STOCK' && (
                <div className="small">
                  Vui lòng <Link to="/cart">giảm số lượng trong giỏ</Link> rồi thử lại.
                </div>
              )}
              {apiErr?.requestId && <code className="small">request_id: {apiErr.requestId}</code>}
            </div>
          )}

          <button className="btn btn-primary btn-block" disabled={submitting}>
            {submitting ? 'Đang đặt hàng…' : `Đặt hàng · ${vnd(cart.total)}`}
          </button>
          <p className="muted small">Thanh toán khi nhận hàng (COD). Giá cuối cùng do hệ thống xác nhận khi tạo đơn.</p>
        </form>

        <aside className="panel summary-panel">
          <h2>Đơn hàng ({cart.count} sp)</h2>
          <ul className="mini-lines">
            {cart.lines.map((l) => (
              <li key={l.product_id}>
                <span>
                  {l.quantity} × {l.name}
                </span>
                <span>{vnd(l.price * l.quantity)}</span>
              </li>
            ))}
          </ul>
          <Summary count={cart.count} total={cart.total} />
          <Link to="/cart" className="btn btn-ghost btn-block">
            ← Sửa giỏ hàng
          </Link>
        </aside>
      </div>
    </>
  )
}
