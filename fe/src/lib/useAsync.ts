import { useCallback, useEffect, useRef, useState } from 'react'

export interface AsyncState<T> {
  data: T | undefined
  error: unknown
  loading: boolean
  reload: () => void
}

interface Result<T> {
  key: string
  data?: T
  error?: unknown
}

/**
 * Gọi hàm async mỗi khi deps (giá trị primitive) đổi.
 * Giữ data cũ trong lúc tải lại; bỏ kết quả của lần gọi đã lỗi thời (tránh race).
 */
export function useAsync<T>(fn: () => Promise<T>, deps: (string | number | boolean | undefined)[]): AsyncState<T> {
  const [tick, setTick] = useState(0)
  const key = JSON.stringify([...deps, tick])
  const [res, setRes] = useState<Result<T>>({ key: '' })
  const fnRef = useRef(fn)

  useEffect(() => {
    fnRef.current = fn
  })

  useEffect(() => {
    let alive = true
    fnRef
      .current()
      .then((data) => alive && setRes({ key, data }))
      .catch((error) => alive && setRes((r) => ({ key, data: r.data, error })))
    return () => {
      alive = false
    }
  }, [key])

  const reload = useCallback(() => setTick((t) => t + 1), [])
  const fresh = res.key === key
  return { data: res.data, error: fresh ? res.error : undefined, loading: !fresh, reload }
}
