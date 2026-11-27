import { useState } from 'react'
import { Link, useNavigate, useParams } from 'react-router'
import { api } from '../lib/api'
import { useCart } from '../lib/cart'
import { CATEGORY_LABEL, vnd } from '../lib/format'
import { useToast } from '../lib/toast'
import { useAsync } from '../lib/useAsync'
import { CategoryTag, ErrorState, ProductImage, QtyInput, Spinner, StockNote } from '../components/ui'

export function ProductDetail() {
  const id = Number(useParams().id)
  const { data: p, error, loading, reload } = useAsync(() => api.getProduct(id), [id])
  const [qty, setQty] = useState(1)
  const cart = useCart()
  const toast = useToast()
  const navigate = useNavigate()

  if (loading) return <Spinner />
  if (error || !p)
    return (
      <ErrorState error={error} onRetry={reload}>
        <Link to="/" className="btn btn-ghost">
          ← Về cửa hàng
        </Link>
      </ErrorState>
    )

  const inCart = cart.qtyOf(p.id)
  const available = Math.max(0, p.stock - inCart)
  const chosen = Math.min(qty, Math.max(available, 1))

  const add = (goCart: boolean) => {
    cart.add(p, chosen)
    toast.success(`Đã thêm ${chosen} × "${p.name}" vào giỏ`)
    setQty(1)
    if (goCart) navigate('/cart')
  }

  return (
    <>
      <nav className="breadcrumb" aria-label="Breadcrumb">
        <Link to="/">Cửa hàng</Link>
        <span>/</span>
        <Link to={`/?category=${p.category}`}>{CATEGORY_LABEL[p.category]}</Link>
        <span>/</span>
        <span aria-current="page">{p.name}</span>
      </nav>

      <div className="detail">
        <div className="detail-media">
          <ProductImage src={p.image_url} alt={p.name} category={p.category} label={p.brand} />
        </div>
        <div className="detail-info">
          <div className="card-meta">
            <CategoryTag category={p.category} />
            {p.brand && <span className="muted">{p.brand}</span>}
          </div>
          <h1>{p.name}</h1>
          <div className="price price-lg">{vnd(p.price)}</div>
          <StockNote stock={p.stock} />
          {p.description && <p className="detail-desc">{p.description}</p>}

          <div className="detail-actions">
            {available > 0 ? (
              <>
                <QtyInput value={chosen} max={available} onChange={setQty} />
                <button className="btn btn-ghost" onClick={() => add(false)}>
                  Thêm vào giỏ
                </button>
                <button className="btn btn-primary" onClick={() => add(true)}>
                  Mua ngay
                </button>
              </>
            ) : (
              <span className="muted">
                {p.stock === 0 ? 'Sản phẩm tạm hết hàng.' : `Bạn đã có ${inCart} sản phẩm này trong giỏ (tối đa).`}
              </span>
            )}
          </div>
          {inCart > 0 && (
            <p className="small">
              Đang có <strong>{inCart}</strong> trong giỏ · <Link to="/cart">Xem giỏ hàng →</Link>
            </p>
          )}
          <ul className="perks">
            <li>🚚 Giao hàng 2–4 ngày</li>
            <li>💵 Thanh toán khi nhận hàng</li>
            <li>↺ Đổi trả trong 7 ngày</li>
          </ul>
        </div>
      </div>
    </>
  )
}
