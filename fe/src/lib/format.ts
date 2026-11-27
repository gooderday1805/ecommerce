import type { Category, OrderStatus } from './api'

/** Tiền VND – số nguyên, format theo vi-VN. */
export const vnd = (n: number) => `${n.toLocaleString('vi-VN')} ₫`

export const dateTime = (iso: string) => {
  const d = new Date(iso)
  return Number.isNaN(d.getTime()) ? '' : d.toLocaleString('vi-VN', { dateStyle: 'short', timeStyle: 'short' })
}

export const CATEGORIES: Category[] = ['keyboard', 'switch', 'keycap']

export const CATEGORY_LABEL: Record<Category, string> = {
  keyboard: 'Bàn phím',
  switch: 'Switch',
  keycap: 'Keycap',
}

export const STATUSES: OrderStatus[] = ['PENDING', 'CONFIRMED', 'SHIPPING', 'DONE', 'CANCELLED']

export const STATUS_LABEL: Record<OrderStatus, string> = {
  PENDING: 'Chờ xác nhận',
  CONFIRMED: 'Đã xác nhận',
  SHIPPING: 'Đang giao',
  DONE: 'Hoàn tất',
  CANCELLED: 'Đã hủy',
}

/** Các bước tiếp theo hợp lệ – khớp luật chuyển trạng thái ở backend. */
export const NEXT_STATUS: Record<OrderStatus, OrderStatus[]> = {
  PENDING: ['CONFIRMED', 'CANCELLED'],
  CONFIRMED: ['SHIPPING', 'CANCELLED'],
  SHIPPING: ['DONE'],
  DONE: [],
  CANCELLED: [],
}

export const ORDER_FLOW: OrderStatus[] = ['PENDING', 'CONFIRMED', 'SHIPPING', 'DONE']

/** Định dạng mã đơn: KB-YYYYMMDD-XXXXXXXX (8 hex in hoa). */
export const ORDER_CODE_RE = /^KB-\d{8}-[0-9A-F]{8}$/
