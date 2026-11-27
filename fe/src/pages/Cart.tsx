import { Link } from 'react-router'
import { useCart } from '../lib/cart'
import { vnd } from '../lib/format'
import { Empty, ProductImage, QtyInput } from '../components/ui'

export function Cart() {
  const cart = useCart()

  if (cart.lines.length === 0) {
    return (
      <Empty title="Giỏ hàng đang trống">
        <Link to="/" className="btn btn-primary">
          Tiếp tục mua sắm
        </Link>
      </Empty>
    )
  }

  return (
    <>
      <div className="page-head">
        <h1 className="page-title">Giỏ hàng</h1>
        <button
          className="btn btn-ghost btn-sm"
          onClick={() => confirm('Xóa toàn bộ giỏ hàng?') && cart.clear()}
        >
          Xóa tất cả
        </button>
      </div>
      <div className="two-col">
        <section className="panel">
          {cart.lines.map((l) => (
            <div className="cart-line" key={l.product_id}>
              <Link to={`/products/${l.product_id}`} className="cart-thumb">
                <ProductImage src={l.image_url} alt={l.name} category={l.category} />
              </Link>
              <div className="cart-info">
                <Link to={`/products/${l.product_id}`} className="cart-name">
                  {l.name}
                </Link>
                <span className="muted small">{vnd(l.price)}</span>
                {l.quantity > l.stock && <span className="stock stock-low">Kho có thể không đủ ({l.stock})</span>}
              </div>
              <QtyInput value={l.quantity} max={Math.max(l.stock, l.quantity)} onChange={(v) => cart.setQty(l.product_id, v)} />
              <div className="cart-sub">{vnd(l.price * l.quantity)}</div>
              <button className="icon-btn" onClick={() => cart.remove(l.product_id)} aria-label={`Xóa ${l.name}`}>
                ✕
              </button>
            </div>
          ))}
        </section>

        <aside className="panel summary-panel">
          <h2>Tóm tắt</h2>
          <Summary count={cart.count} total={cart.total} />
          <Link to="/checkout" className="btn btn-primary btn-block">
            Tiến hành đặt hàng →
          </Link>
          <Link to="/" className="btn btn-ghost btn-block">
            Tiếp tục mua sắm
          </Link>
        </aside>
      </div>
    </>
  )
}

export function Summary({ count, total }: { count: number; total: number }) {
  return (
    <div className="summary">
      <div>
        <span>Tạm tính ({count} sp)</span>
        <span>{vnd(total)}</span>
      </div>
      <div>
        <span>Phí giao hàng</span>
        <span className="free">Miễn phí</span>
      </div>
      <div className="summary-total">
        <span>Tổng</span>
        <span>{vnd(total)}</span>
      </div>
    </div>
  )
}
