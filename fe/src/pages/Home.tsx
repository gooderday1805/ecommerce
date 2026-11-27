import { useState } from 'react'
import { Link, useSearchParams } from 'react-router'
import { api, type Category, type Product } from '../lib/api'
import { useCart } from '../lib/cart'
import { CATEGORIES, CATEGORY_LABEL, vnd } from '../lib/format'
import { useToast } from '../lib/toast'
import { useAsync } from '../lib/useAsync'
import { CategoryTag, Empty, ErrorState, Pagination, ProductImage, Spinner, StockNote } from '../components/ui'

const TABS: ('' | Category)[] = ['', ...CATEGORIES]
const PAGE_SIZE = 12

export function Home() {
  const [params, setParams] = useSearchParams()
  const rawCat = params.get('category') ?? ''
  const category = (CATEGORIES as string[]).includes(rawCat) ? rawCat : ''
  const q = params.get('q') ?? ''
  const page = Math.max(1, Number(params.get('page')) || 1)

  const update = (next: Record<string, string>) => {
    const p = new URLSearchParams(params)
    for (const [k, v] of Object.entries(next)) {
      if (v) p.set(k, v)
      else p.delete(k)
    }
    if (!('page' in next)) p.delete('page')
    setParams(p)
  }

  const { data, error, loading, reload } = useAsync(
    () => api.listProducts({ category, q, page, size: PAGE_SIZE }),
    [category, q, page],
  )

  return (
    <>
      <section className="hero">
        <div className="hero-copy">
          <p className="eyebrow">Mechanical keyboard store</p>
          <h1>
            Mỗi phím gõ là
            <br />
            một <span className="accent">trải nghiệm</span>.
          </h1>
          <p className="muted">Bàn phím cơ, switch và keycap chọn lọc. Thanh toán khi nhận hàng, giao nhanh toàn quốc.</p>
        </div>
        <div className="hero-keys" aria-hidden>
          {['Esc', 'K', 'E', 'Y', 'L', 'A', 'B', '↵'].map((k, i) => (
            <span key={k} className={`hk ${k === 'Esc' || k === '↵' ? 'hk-accent' : ''}`} style={{ animationDelay: `${i * 90}ms` }}>
              {k}
            </span>
          ))}
        </div>
      </section>

      <div className="toolbar">
        <div className="tabs" role="tablist" aria-label="Loại sản phẩm">
          {TABS.map((t) => (
            <button
              key={t || 'all'}
              role="tab"
              aria-selected={category === t}
              className={`tab ${category === t ? 'tab-active' : ''}`}
              onClick={() => update({ category: t })}
            >
              {t ? CATEGORY_LABEL[t] : 'Tất cả'}
            </button>
          ))}
        </div>
        {/* key={q}: ô tìm kiếm reset theo URL (vd khi bấm "Xóa bộ lọc") */}
        <SearchBox key={q} initial={q} onSearch={(v) => update({ q: v })} />
      </div>

      {loading && !data ? (
        <Spinner label="Đang tải sản phẩm…" />
      ) : error ? (
        <ErrorState error={error} onRetry={reload} />
      ) : data && data.items.length === 0 ? (
        <Empty title={q ? `Không có sản phẩm nào khớp "${q}"` : 'Không có sản phẩm phù hợp'}>
          {(q || category) && (
            <button className="btn btn-ghost" onClick={() => setParams({})}>
              Xóa bộ lọc
            </button>
          )}
        </Empty>
      ) : (
        data && (
          <>
            <p className="muted result-count">
              {data.total} sản phẩm{q && <> cho “{q}”</>}
            </p>
            <div className={`grid ${loading ? 'is-loading' : ''}`}>
              {data.items.map((p) => (
                <ProductCard key={p.id} p={p} />
              ))}
            </div>
            <Pagination page={data.page} size={data.size} total={data.total} onChange={(p) => update({ page: String(p) })} />
          </>
        )
      )}
    </>
  )
}

function ProductCard({ p }: { p: Product }) {
  const cart = useCart()
  const toast = useToast()
  const canAdd = p.stock > cart.qtyOf(p.id)

  return (
    <article className="card">
      <Link to={`/products/${p.id}`} className="card-media">
        <ProductImage src={p.image_url} alt={p.name} category={p.category} label={p.brand} />
        {p.stock === 0 && <span className="sold-out">Hết hàng</span>}
      </Link>
      <div className="card-body">
        <div className="card-meta">
          <CategoryTag category={p.category} />
          {p.brand && <span className="muted small">{p.brand}</span>}
        </div>
        <Link to={`/products/${p.id}`} className="card-title">
          {p.name}
        </Link>
        <div className="card-foot">
          <div>
            <div className="price">{vnd(p.price)}</div>
            <StockNote stock={p.stock} />
          </div>
          <button
            className="btn btn-primary btn-sm"
            disabled={!canAdd}
            title={p.stock > 0 && !canAdd ? 'Đã đạt số lượng tối đa trong giỏ' : undefined}
            onClick={() => {
              cart.add(p)
              toast.success(`Đã thêm "${p.name}" vào giỏ`)
            }}
          >
            {p.stock === 0 ? 'Hết' : canAdd ? '+ Giỏ' : 'Đủ SL'}
          </button>
        </div>
      </div>
    </article>
  )
}

function SearchBox({ initial, onSearch }: { initial: string; onSearch: (v: string) => void }) {
  const [value, setValue] = useState(initial)
  return (
    <form
      className="search"
      role="search"
      onSubmit={(e) => {
        e.preventDefault()
        onSearch(value.trim())
      }}
    >
      <input
        type="search"
        placeholder="Tìm theo tên…"
        aria-label="Tìm sản phẩm"
        value={value}
        maxLength={100}
        onChange={(e) => setValue(e.target.value)}
      />
      <button className="btn btn-dark btn-sm">Tìm</button>
    </form>
  )
}
