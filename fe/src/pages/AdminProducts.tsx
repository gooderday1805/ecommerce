import { useState, type FormEvent } from 'react'
import { Link } from 'react-router'
import { api, ApiError, type Category, type Product, type ProductInput } from '../lib/api'
import { CATEGORIES, CATEGORY_LABEL, vnd } from '../lib/format'
import { useToast } from '../lib/toast'
import { useAsync } from '../lib/useAsync'
import { CategoryTag, Empty, ErrorState, Modal, Pagination, Spinner } from '../components/ui'

const EMPTY: ProductInput = { name: '', category: 'keyboard', brand: '', description: '', price: 0, stock: 0, image_url: '' }

export function AdminProducts() {
  const [page, setPage] = useState(1)
  const [category, setCategory] = useState('')
  const [q, setQ] = useState('')
  const [draftQ, setDraftQ] = useState('')
  const { data, error, loading, reload } = useAsync(
    () => api.listProducts({ page, size: 20, category, q }),
    [page, category, q],
  )
  const [editing, setEditing] = useState<Product | 'new' | null>(null)
  const [busy, setBusy] = useState<number>()
  const toast = useToast()

  const remove = async (p: Product) => {
    if (!confirm(`Xóa "${p.name}"? Thao tác này không hoàn tác được.`)) return
    setBusy(p.id)
    try {
      await api.deleteProduct(p.id)
      toast.success(`Đã xóa "${p.name}"`)
      // Xóa món cuối của trang → lùi một trang
      if (data && data.items.length === 1 && page > 1) setPage(page - 1)
      else reload()
    } catch (e) {
      toast.error(e)
    } finally {
      setBusy(undefined)
    }
  }

  return (
    <>
      <div className="page-head">
        <h1 className="page-title">Quản lý sản phẩm</h1>
        <button className="btn btn-primary" onClick={() => setEditing('new')}>
          + Thêm sản phẩm
        </button>
      </div>

      <div className="toolbar">
        <select
          aria-label="Lọc theo loại"
          value={category}
          onChange={(e) => {
            setCategory(e.target.value)
            setPage(1)
          }}
        >
          <option value="">Tất cả loại</option>
          {CATEGORIES.map((c) => (
            <option key={c} value={c}>
              {CATEGORY_LABEL[c]}
            </option>
          ))}
        </select>
        <form
          className="search"
          role="search"
          onSubmit={(e) => {
            e.preventDefault()
            setQ(draftQ.trim())
            setPage(1)
          }}
        >
          <input type="search" placeholder="Tìm theo tên…" aria-label="Tìm sản phẩm" maxLength={100} value={draftQ} onChange={(e) => setDraftQ(e.target.value)} />
          <button className="btn btn-dark btn-sm">Tìm</button>
        </form>
      </div>

      {loading && !data ? (
        <Spinner />
      ) : error ? (
        <ErrorState error={error} onRetry={reload} />
      ) : data && data.items.length === 0 ? (
        <Empty title="Chưa có sản phẩm" />
      ) : (
        data && (
          <div className={`panel panel-flush table-wrap ${loading ? 'is-loading' : ''}`}>
            <table className="table table-admin">
              <thead>
                <tr>
                  <th>#</th>
                  <th>Tên</th>
                  <th>Loại</th>
                  <th className="right">Giá</th>
                  <th className="right">Tồn kho</th>
                  <th />
                </tr>
              </thead>
              <tbody>
                {data.items.map((p) => (
                  <tr key={p.id}>
                    <td className="muted mono">{p.id}</td>
                    <td>
                      <Link to={`/products/${p.id}`}>{p.name}</Link>
                      {p.brand && <div className="muted small">{p.brand}</div>}
                    </td>
                    <td>
                      <CategoryTag category={p.category} />
                    </td>
                    <td className="right nowrap">{vnd(p.price)}</td>
                    <td className={`right ${p.stock === 0 ? 'text-danger' : p.stock <= 5 ? 'text-warn' : ''}`}>{p.stock}</td>
                    <td className="right nowrap">
                      <button className="btn btn-ghost btn-sm" onClick={() => setEditing(p)}>
                        Sửa
                      </button>
                      <button className="btn btn-danger btn-sm" disabled={busy === p.id} onClick={() => remove(p)}>
                        Xóa
                      </button>
                    </td>
                  </tr>
                ))}
              </tbody>
            </table>
          </div>
        )
      )}
      {data && <Pagination page={data.page} size={data.size} total={data.total} onChange={setPage} />}

      {editing && (
        <ProductForm
          product={editing === 'new' ? undefined : editing}
          onClose={() => setEditing(null)}
          onSaved={() => {
            setEditing(null)
            reload()
          }}
        />
      )}
    </>
  )
}

function ProductForm({ product, onClose, onSaved }: { product?: Product; onClose: () => void; onSaved: () => void }) {
  const [v, setV] = useState<ProductInput>(() =>
    product
      ? {
          name: product.name,
          category: product.category,
          brand: product.brand,
          description: product.description,
          price: product.price,
          stock: product.stock,
          image_url: product.image_url,
        }
      : EMPTY,
  )
  const [saving, setSaving] = useState(false)
  const [error, setError] = useState<string>()
  const toast = useToast()

  const set = <K extends keyof ProductInput>(k: K, val: ProductInput[K]) => setV((x) => ({ ...x, [k]: val }))
  const int = (s: string) => Math.max(0, Math.trunc(Number(s)) || 0)

  const submit = async (e: FormEvent) => {
    e.preventDefault()
    setSaving(true)
    setError(undefined)
    const body: ProductInput = { ...v, name: v.name.trim(), brand: v.brand.trim(), image_url: v.image_url.trim() }
    try {
      if (product) await api.updateProduct(product.id, body)
      else await api.createProduct(body)
      toast.success(product ? 'Đã lưu thay đổi' : 'Đã thêm sản phẩm')
      onSaved()
    } catch (err) {
      setError(err instanceof ApiError ? err.display : 'Có lỗi xảy ra')
    } finally {
      setSaving(false)
    }
  }

  return (
    <Modal title={product ? `Sửa sản phẩm #${product.id}` : 'Thêm sản phẩm'} onClose={onClose}>
      <form className="form-grid" onSubmit={submit}>
        <label className="span-2">
          Tên sản phẩm
          <input required maxLength={200} value={v.name} onChange={(e) => set('name', e.target.value)} autoFocus />
        </label>
        <label>
          Loại
          <select value={v.category} onChange={(e) => set('category', e.target.value as Category)}>
            {CATEGORIES.map((c) => (
              <option key={c} value={c}>
                {CATEGORY_LABEL[c]}
              </option>
            ))}
          </select>
        </label>
        <label>
          Thương hiệu
          <input maxLength={100} value={v.brand} onChange={(e) => set('brand', e.target.value)} />
        </label>
        <label>
          Giá (VND)
          <input required type="number" min={0} step={1000} value={v.price} onChange={(e) => set('price', int(e.target.value))} />
          <span className="muted small">{vnd(v.price)}</span>
        </label>
        <label>
          Tồn kho
          <input required type="number" min={0} step={1} value={v.stock} onChange={(e) => set('stock', int(e.target.value))} />
        </label>
        <label className="span-2">
          URL ảnh
          <input type="url" maxLength={500} placeholder="https://…" value={v.image_url} onChange={(e) => set('image_url', e.target.value)} />
        </label>
        <label className="span-2">
          Mô tả
          <textarea rows={4} maxLength={5000} value={v.description} onChange={(e) => set('description', e.target.value)} />
        </label>
        {error && (
          <div className="form-error span-2" role="alert">
            {error}
          </div>
        )}
        <div className="span-2 row row-end">
          <button type="button" className="btn btn-ghost" onClick={onClose}>
            Hủy
          </button>
          <button className="btn btn-primary" disabled={saving}>
            {saving ? 'Đang lưu…' : 'Lưu'}
          </button>
        </div>
      </form>
    </Modal>
  )
}
