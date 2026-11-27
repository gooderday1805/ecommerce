import { useEffect, useState } from 'react'
import { Link, NavLink, Outlet, useLocation } from 'react-router'
import { api, type Version } from '../lib/api'
import { useCart } from '../lib/cart'

export function Layout() {
  const { count } = useCart()
  const { pathname } = useLocation()
  const isAdmin = pathname.startsWith('/admin')

  useEffect(() => window.scrollTo(0, 0), [pathname])

  return (
    <div className="app">
      <header className={`header ${isAdmin ? 'header-admin' : ''}`}>
        <div className="container header-inner">
          <Link to={isAdmin ? '/admin/products' : '/'} className="logo" aria-label="KeyLab – trang chủ">
            <span className="logo-key">K</span>
            <span className="logo-key logo-key-accent">L</span>
            <span className="logo-text">
              KeyLab{isAdmin && <small className="logo-sub">admin</small>}
            </span>
          </Link>

          <nav className="nav">
            {isAdmin ? (
              <>
                <NavLink to="/admin/products">Sản phẩm</NavLink>
                <NavLink to="/admin/orders">Đơn hàng</NavLink>
                <NavLink to="/" end>
                  ← Cửa hàng
                </NavLink>
              </>
            ) : (
              <>
                <NavLink to="/" end>
                  Cửa hàng
                </NavLink>
                <NavLink to="/orders" end>
                  Tra cứu đơn
                </NavLink>
                <NavLink to="/admin/products">Quản trị</NavLink>
              </>
            )}
          </nav>

          {!isAdmin && (
            <Link to="/cart" className="cart-btn" aria-label={`Giỏ hàng, ${count} sản phẩm`}>
              <svg viewBox="0 0 24 24" width="20" height="20" aria-hidden>
                <path
                  d="M3 4h2l2.4 10.2a2 2 0 0 0 2 1.6h7.7a2 2 0 0 0 1.9-1.4L21 8H6.2"
                  fill="none"
                  stroke="currentColor"
                  strokeWidth="1.8"
                  strokeLinecap="round"
                  strokeLinejoin="round"
                />
                <circle cx="10" cy="20" r="1.4" fill="currentColor" />
                <circle cx="17" cy="20" r="1.4" fill="currentColor" />
              </svg>
              <span className="cart-label">Giỏ hàng</span>
              {count > 0 && <span className="cart-count">{count > 99 ? '99+' : count}</span>}
            </Link>
          )}
        </div>
      </header>

      <main className="container main">
        <Outlet />
      </main>

      <Footer />
    </div>
  )
}

const YEAR = new Date().getFullYear()
const POLL_MS = 15_000

type Health = { state: 'loading' } | { state: 'up'; v: Version } | { state: 'down' }

/** Footer gọi /api/version định kỳ → biết đang chạy bản nào, chấm xanh/đỏ theo tình trạng API. */
function Footer() {
  const [h, setH] = useState<Health>({ state: 'loading' })

  useEffect(() => {
    let alive = true
    const check = () =>
      api
        .version()
        .then((v) => alive && setH({ state: 'up', v }))
        .catch(() => alive && setH({ state: 'down' }))
    check()
    const t = setInterval(check, POLL_MS)
    return () => {
      alive = false
      clearInterval(t)
    }
  }, [])

  return (
    <footer className="footer">
      <div className="container footer-inner">
        <span>© {YEAR} KeyLab · Đồ án DevOps</span>
        <span className="version" title={h.state === 'up' ? `commit ${h.v.commit}` : undefined}>
          <span className={`dot ${h.state === 'up' ? 'dot-up' : h.state === 'down' ? 'dot-down' : ''}`} />
          {h.state === 'up' && (
            <>
              v{h.v.version}
              {h.v.commit && h.v.commit !== 'unknown' && <span className="mono"> · {h.v.commit.slice(0, 7)}</span>}
            </>
          )}
          {h.state === 'down' && 'API không phản hồi'}
          {h.state === 'loading' && '…'}
        </span>
      </div>
    </footer>
  )
}
