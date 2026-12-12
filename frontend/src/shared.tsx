import { Input } from './components/ui/input'
import React, { useEffect, useState, useRef } from 'react'
import { Button } from './components/ui/button'
import { useQuery, QueryClient } from '@tanstack/react-query'
import { X, ChevronRight, ChevronLeft, CloudOff, Download, Search, ChevronDown } from 'lucide-react'
export type Row = Record<string, any>
export type Device = Row & { id: string; units: Row[] }
export const client = new QueryClient({
  defaultOptions: { queries: { retry: false, refetchOnWindowFocus: false } },
})
let refreshing: Promise<boolean> | null = null
function refreshSession(){
  if (!refreshing) refreshing=fetch("/api/v1/auth/refresh",{method:"POST",headers:{"Content-Type":"application/json"},body:"{}"}).then(r=>r.ok).catch(()=>false).finally(()=>{refreshing=null})
  return refreshing
}
export async function api(path: string, body?: Row, method = body ? 'POST' : 'GET') {
  const key=crypto.randomUUID()
  const request=()=>fetch('/api/v1/' + path, {
    method,
    headers: { 'Content-Type': 'application/json', 'Idempotency-Key': key },
    body: body ? JSON.stringify(body) : undefined,
  })
  let res=await request()
  if(res.status===401 && !path.startsWith('auth/') && await refreshSession()) res=await request()
  if (res.status === 401 && !path.startsWith('auth/') && path !== 'me')
    window.dispatchEvent(new Event('expired'))
  const data = await res.json()
  if (!res.ok) throw Error(data.error || 'Request failed')
  return data
}
export function useData<T = Row[]>(url: string, enabled = true) {
  return useQuery<T>({ queryKey: ['live', url], queryFn: () => api(url), enabled })
}
export const num = (n: number, d = 0) =>
  Number(n || 0).toLocaleString('en-US', { maximumFractionDigits: d, minimumFractionDigits: d })
export const money = (n: number) => 'Rp ' + num(n)
export const kw = (n: number) => num(n / 1000, n % 1000 ? 2 : 0) + ' kW'
export function clock(s: string, day = true) {
  return s
    ? new Date(s).toLocaleString('en-GB', {
        day: day ? '2-digit' : undefined,
        month: day ? 'short' : undefined,
        hour: '2-digit',
        minute: '2-digit',
        second: day ? undefined : '2-digit',
        timeZone: 'Asia/Jakarta',
      })
    : '—'
}
export function elapsed(t: string) {
  if (!t) return '—'
  const s = Math.max(0, Math.floor((Date.now() - Date.parse(t)) / 1000))
  return s >= 3600
    ? Math.floor(s / 3600) + 'h ' + Math.floor((s % 3600) / 60) + 'm'
    : Math.floor(s / 60) + 'm ' + (s % 60) + 's'
}
export function label(s: string) {
  return s
    ?.toLowerCase()
    .replaceAll('_', ' ')
    .replace(/^./, (a) => a.toUpperCase())
}
export function status(d: Device) {
  if (!d.online) return 'Offline'
  for (const st of ['Faulted', 'Occupied', 'Reserved', 'Available'])
    if (d.units.some((v) => v.status === st)) return st === 'Occupied' ? 'Charging' : st
  return 'Unavailable'
}
export function Brand() {
  return (
    <div className="brand">
      <img src="/symbol.svg" alt="" />
      VoltMesh
    </div>
  )
}
export function Badge({ v }: { v: string }) {
  return (
    <span className={'badge ' + v}>
      <i />
      {v}
    </span>
  )
}
export function Modal({
  title,
  children,
  close,
}: {
  title: string
  children: React.ReactNode
  close: () => void
}) {
  const dialog=useRef<HTMLElement>(null)
  const closeRef=useRef(close)
  closeRef.current=close
  useEffect(() => {
    const previous=document.activeElement as HTMLElement|null
    const node=dialog.current
    const focusables=()=>Array.from(node?.querySelectorAll<HTMLElement>('button:not([disabled]), input:not([disabled]), select:not([disabled]), textarea:not([disabled]), a[href], [tabindex="0"]')||[]).filter(el=>el.getClientRects().length>0)
    ;(focusables()[0]||node)?.focus()
    const key=(e:KeyboardEvent)=>{
      if(e.key==='Escape'){e.preventDefault();closeRef.current();return}
      if(e.key!=='Tab')return
      const elements=focusables(),first=elements[0],last=elements[elements.length-1]
      if(!first){e.preventDefault();node?.focus();return}
      if(e.shiftKey&&(document.activeElement===first||!node?.contains(document.activeElement))){e.preventDefault();last.focus()}
      else if(!e.shiftKey&&(document.activeElement===last||!node?.contains(document.activeElement))){e.preventDefault();first.focus()}
    }
    window.addEventListener('keydown',key)
    return ()=>{window.removeEventListener('keydown',key);previous?.focus()}
  },[])
  return (
    <div className="overlay" onMouseDown={(e) => e.target === e.currentTarget && close()}>
      <section ref={dialog} tabIndex={-1} role="dialog" aria-modal="true" aria-label={title} className="modal">
        <header>
          <h2>{title}</h2>
          <Button variant="legacy" size="native" className="icon" onClick={close} aria-label="Close">
            <X />
          </Button>
        </header>
        {children}
      </section>
    </div>
  )
}
export function Select({
  value,
  set,
  items,
  icon,
  label: accessibleName,
}: {
  value: string
  set: (s: string) => void
  items: (string | string[])[]
  icon?: React.ReactNode
  label?: string
}) {
  return (
    <div className="select">
      {icon}
      <select aria-label={accessibleName} value={value} onChange={(e) => set(e.target.value)}>
        {items.map((it) =>
          Array.isArray(it) ? (
            <option key={it[0]} value={it[0]}>
              {it[1]}
            </option>
          ) : (
            <option key={it}>{it}</option>
          ),
        )}
      </select>
      <ChevronDown size={14} />
    </div>
  )
}
export function Filter({
  q,
  set,
  placeholder = 'Search records',
}: {
  q: string
  set: (s: string) => void
  placeholder?: string
}) {
  return (
    <label className="filter">
      <Search size={17} />
      <Input aria-label={placeholder} value={q} placeholder={placeholder} onChange={(e) => set(e.target.value)} />
    </label>
  )
}
export function Table({
  cols,
  rows,
  size = 12,
  empty = 'No records to show',
  onRow,
}: {
  cols: string[]
  rows: React.ReactNode[][]
  size?: number
  empty?: string
  onRow?: (i: number) => void
}) {
  const [p, set] = useState(0)
  const start = Math.min(p * size, Math.max(0, Math.floor((rows.length - 1) / size) * size))
  return (
    <>
      <div className="scroll" tabIndex={0} role="region" aria-label="Scrollable results table">
        <table>
          <thead>
            <tr>
              {cols.map((c) => (
                <th key={c} scope="col">{c}</th>
              ))}
            </tr>
          </thead>
          <tbody>
            {rows.slice(start, start + size).map((r, i) => (
              <tr key={start+i} className={onRow ? 'click' : ''} tabIndex={onRow ? 0 : undefined} onKeyDown={e=>{if(onRow&&e.target===e.currentTarget&&(e.key==='Enter'||e.key===' ')){e.preventDefault();onRow(start+i)}}} onClick={e=>{if(!(e.target as HTMLElement).closest("button,a,input,select,textarea"))onRow?.(start+i)}}>
                {r.map((v, j) => (
                  <td key={j}>{v}</td>
                ))}
              </tr>
            ))}
          </tbody>
        </table>
        {!rows.length && (
          <div className="empty">
            <CloudOff />
            {empty}
          </div>
        )}
      </div>
      {rows.length > size && (
        <div className="pager">
          <span>
            {start + 1}–{Math.min(start + size, rows.length)} of {rows.length}
          </span>
          <Button size="icon" aria-label="Previous page" disabled={!start} onClick={() => set(start / size - 1)}>
            <ChevronLeft />
          </Button>
          <Button size="icon" aria-label="Next page" disabled={start + size >= rows.length} onClick={() => set(start / size + 1)}>
            <ChevronRight />
          </Button>
        </div>
      )}
    </>
  )
}
export function Export({ name, rows }: { name: string; rows: Row[] }) {
  function download() {
    if (!rows.length) return
    const fields = Object.keys(rows[0])
    const value = (v: any) => {
      const s = typeof v === 'object' ? JSON.stringify(v) : String(v)
      return '"' + (/^[=+@-]/.test(s) ? "'" : '') + s.replaceAll('"', '""') + '"'
    }
    const csv = [fields.join(','), ...rows.map((r) => fields.map((k) => value(r[k])).join(','))].join(
      '\r\n',
    )
    const a = document.createElement('a')
    a.href = URL.createObjectURL(new Blob([csv], { type: 'text/csv' }))
    a.download = 'VoltMesh-' + name + '.csv'
    a.click()
    setTimeout(() => URL.revokeObjectURL(a.href), 2000)
  }
  return (
    <Button variant="legacy" size="native" disabled={!rows.length} onClick={download}>
      <Download /> Export
    </Button>
  )
}
export type UI = {
  user: Row
  devices: Device[]
  sites: Row[]
  site: string
  go: (p: string) => void
  live: Row[]
  inc: Row[]
  book: (dev?: string, ev?: number) => void
  act: (path: string, body: Row, method?: string) => Promise<any>
  open: (kind: string, data?: Row) => void
}
