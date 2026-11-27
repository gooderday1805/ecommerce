// Mọi lời gọi đều dùng đường dẫn tương đối /api → build một lần, chạy ở mọi môi trường.
// Không có URL backend hay secret nào trong code: ai đứng trước FE (Vite / Nginx / Ingress) tự chuyển /api.

export type Category = 'keyboard' | 'switch' | 'keycap'
export type OrderStatus = 'PENDING' | 'CONFIRMED' | 'SHIPPING' | 'DONE' | 'CANCELLED'

export interface Product {
  id: number
  name: string
  category: Category
  brand: string
  description: string
  price: number
  stock: number
  image_url: string
  created_at: string
  updated_at: string
}

export type ProductInput = Pick<Product, 'name' | 'category' | 'brand' | 'description' | 'price' | 'stock' | 'image_url'>

export interface OrderItem {
  product_id: number
  product_name: string
  unit_price: number
  quantity: number
}

export interface Order {
  code: string
  customer_name: string
  phone: string
  address: string
  total: number
  status: OrderStatus
  items: OrderItem[]
  created_at: string
}

export interface Page<T> {
  items: T[]
  total: number
  page: number
  size: number
}

export interface CreateOrderInput {
  customer_name: string
  phone: string
  address: string
  items: { product_id: number; quantity: number }[]
}

export interface Version {
  version: string
  commit: string
}

/** error.code từ backend → câu tiếng Việt hiển thị cho người dùng. */
export const ERROR_MESSAGES: Record<string, string> = {
  OUT_OF_STOCK: 'Không đủ hàng',
  NOT_FOUND: 'Không tìm thấy',
  VALIDATION_ERROR: 'Dữ liệu không hợp lệ',
  INVALID_STATUS: 'Không thể chuyển sang trạng thái này',
  PRODUCT_IN_USE: 'Sản phẩm đã có trong đơn hàng, không thể xóa',
  INTERNAL_ERROR: 'Hệ thống đang gặp sự cố, vui lòng thử lại',
  METHOD_NOT_ALLOWED: 'Thao tác không được hỗ trợ',
  UNAVAILABLE: 'Máy chủ đang tạm ngưng, vui lòng thử lại sau',
  NETWORK: 'Không kết nối được máy chủ',
}

export class ApiError extends Error {
  readonly status: number
  readonly code: string
  readonly detail: string
  readonly requestId?: string

  constructor(status: number, code: string, detail: string, requestId?: string) {
    super(ERROR_MESSAGES[code] ?? (detail || 'Có lỗi xảy ra'))
    this.name = 'ApiError'
    this.status = status
    this.code = code
    this.detail = detail
    this.requestId = requestId
  }

  /** Tiêu đề tiếng Việt theo error.code + chi tiết server gửi (nếu khác). */
  get display(): string {
    return this.detail && this.detail !== this.message ? `${this.message}: ${this.detail}` : this.message
  }
}

/** Câu hiển thị cho mọi loại lỗi (ApiError hoặc lỗi lạ). */
export const errorText = (err: unknown) => (err instanceof ApiError ? err.display : 'Có lỗi xảy ra')

async function request<T>(path: string, init?: RequestInit): Promise<T> {
  let res: Response
  try {
    res = await fetch(`/api${path}`, {
      ...init,
      headers: { Accept: 'application/json', ...(init?.body ? { 'Content-Type': 'application/json' } : {}), ...init?.headers },
    })
  } catch {
    throw new ApiError(0, 'NETWORK', '')
  }

  if (res.status === 204) return undefined as T

  const text = await res.text()
  let body: unknown
  try {
    body = text ? JSON.parse(text) : undefined
  } catch {
    /* không phải JSON, vd trang lỗi 502 HTML của proxy */
  }

  if (!res.ok) {
    const b = body as { error?: { code?: string; message?: string }; request_id?: string } | undefined
    const requestId = b?.request_id || res.headers.get('X-Request-Id') || undefined
    if (b?.error?.code) throw new ApiError(res.status, b.error.code, b.error.message ?? '', requestId)
    if (res.status >= 502 && res.status <= 504) throw new ApiError(res.status, 'UNAVAILABLE', '', requestId)
    throw new ApiError(res.status, 'INTERNAL_ERROR', `HTTP ${res.status}`, requestId)
  }
  if (body === undefined) throw new ApiError(res.status, 'INTERNAL_ERROR', 'Phản hồi không hợp lệ')
  return body as T
}

const qs = (params: Record<string, string | number | undefined>) => {
  const s = new URLSearchParams()
  for (const [k, v] of Object.entries(params)) if (v !== undefined && v !== '') s.set(k, String(v))
  const str = s.toString()
  return str ? `?${str}` : ''
}

const json = (method: string, data: unknown): RequestInit => ({ method, body: JSON.stringify(data) })

export const api = {
  version: () => request<Version>('/version'),

  listProducts: (p: { category?: string; q?: string; page?: number; size?: number }) =>
    request<Page<Product>>(`/products${qs(p)}`),
  getProduct: (id: number) => request<Product>(`/products/${id}`),
  createProduct: (in_: ProductInput) => request<Product>('/products', json('POST', in_)),
  updateProduct: (id: number, in_: ProductInput) => request<Product>(`/products/${id}`, json('PUT', in_)),
  deleteProduct: (id: number) => request<void>(`/products/${id}`, { method: 'DELETE' }),

  createOrder: (in_: CreateOrderInput) => request<Order>('/orders', json('POST', in_)),
  getOrder: (code: string) => request<Order>(`/orders/${encodeURIComponent(code)}`),
  listOrders: (p: { status?: string; page?: number; size?: number }) => request<Page<Order>>(`/orders${qs(p)}`),
  updateOrderStatus: (code: string, status: OrderStatus) =>
    request<Order>(`/orders/${encodeURIComponent(code)}/status`, json('PATCH', { status })),
}
