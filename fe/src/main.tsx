import { StrictMode } from 'react'
import { createRoot } from 'react-dom/client'
import { BrowserRouter, Link, Navigate, Route, Routes } from 'react-router'
import { Layout } from './components/Layout'
import { Empty } from './components/ui'
import { CartProvider } from './lib/cart'
import { ToastProvider } from './lib/toast'
import { AdminOrders } from './pages/AdminOrders'
import { AdminProducts } from './pages/AdminProducts'
import { Cart } from './pages/Cart'
import { Checkout } from './pages/Checkout'
import { Home } from './pages/Home'
import { OrderDetail, OrderLookup } from './pages/Orders'
import { ProductDetail } from './pages/ProductDetail'
import './styles.css'

createRoot(document.getElementById('root')!).render(
  <StrictMode>
    <ToastProvider>
      <CartProvider>
        <BrowserRouter>
          <Routes>
            <Route element={<Layout />}>
              <Route index element={<Home />} />
              <Route path="products/:id" element={<ProductDetail />} />
              <Route path="cart" element={<Cart />} />
              <Route path="checkout" element={<Checkout />} />
              <Route path="orders" element={<OrderLookup />} />
              <Route path="orders/:code" element={<OrderDetail />} />
              <Route path="admin" element={<Navigate to="/admin/products" replace />} />
              <Route path="admin/products" element={<AdminProducts />} />
              <Route path="admin/orders" element={<AdminOrders />} />
              <Route
                path="*"
                element={
                  <Empty title="Không tìm thấy trang">
                    <Link to="/" className="btn btn-primary">
                      Về trang chủ
                    </Link>
                  </Empty>
                }
              />
            </Route>
          </Routes>
        </BrowserRouter>
      </CartProvider>
    </ToastProvider>
  </StrictMode>,
)
