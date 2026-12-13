import { Input } from './components/ui/input'
import { useState, useEffect, useRef } from 'react'
import { createRoot } from 'react-dom/client'
import { QueryClientProvider, useQuery } from '@tanstack/react-query'
import {
  LayoutDashboard,
  MapPin,
  PlugZap,
  RadioTower,
  CalendarDays,
  SlidersHorizontal,
  ChartNoAxesCombined,
  ReceiptText,
  Siren,
  SquareTerminal,
  FlaskConical,
  Settings,
  ScrollText,
  Building2,
  Search,
  Bell,
  ChevronDown,
  Menu,
  Moon,
  Sun,
  ArrowRight,
  LogOut,
  Plus,
  ArrowLeft,
  Check,
  AlertCircle,
  ChevronRight,
} from 'lucide-react'
import '@fontsource-variable/inter/index.css'
import './style.css'
import './tailwind.css'
import './console.css'
import { Button } from './components/ui/button'
import { UI, Brand, Select, api, Row, Device, client, useData, Export } from './shared'
import { Overview } from './Overview'
import { Sites, Stations, Station, Sessions, Reservations, Smart, Analytics } from './Operations'
import { Explorer, Dialog, Lab, Incidents } from './Management'
const menu = [
  [
    'Network',
    [
      ['overview', 'Overview', LayoutDashboard],
      ['sites', 'Charging sites', MapPin],
      ['stations', 'Station explorer', RadioTower],
      ['sessions', 'Live sessions', PlugZap],
      ['reservations', 'Reservations', CalendarDays],
    ],
  ],
  [
    'Operations',
    [
      ['smart', 'Smart charging', SlidersHorizontal],
      ['analytics', 'Energy analytics', ChartNoAxesCombined],
      ['billing', 'Billing', ReceiptText],
      ['incidents', 'Incident center', Siren],
      ['events', 'Event explorer', SquareTerminal],
    ],
  ],
  [
    'System',
    [
      ['lab', 'Simulation lab', FlaskConical],
      ['audit-logs', 'Audit logs', ScrollText],
      ['members', 'Settings', Settings],
    ],
  ],
] as const
const pageDescription: Record<string,string> = {
 overview:'Monitor fleet availability, energy demand and operational incidents.',
 sites:'Manage charging locations and their available power capacity.',
 stations:'Find, filter and manage individual charging stations.',
 station:'Inspect live telemetry, EVSE status and remote commands.',
 sessions:'Follow active charging sessions and delivered energy.',
 reservations:'Manage booking windows and connector availability.',
 smart:'Plan and balance charging demand against site limits.',
 analytics:'Explore delivered energy and historical trends.',
 billing:'Review simulated transactions and billing adjustments.',
 incidents:'Investigate and resolve operational exceptions.',
 events:'Inspect protocol events and command acknowledgements.',
 lab:'Simulate virtual device and network conditions.',
 'audit-logs':'Review recorded administrative actions.',
 members:'Manage organization membership and access.'
}
const access: Record<string, string[]> = {
  Driver: ['stations', 'reservations', 'sessions'],
  Finance: ['overview', 'sites', 'stations', 'analytics', 'billing'],
  Technician: ['overview', 'sites', 'stations', 'sessions', 'incidents', 'events'],
  Manager: [
    'overview',
    'sites',
    'stations',
    'sessions',
    'reservations',
    'smart',
    'analytics',
    'billing',
    'incidents',
    'events',
    'audit-logs',
  ],
  Operator: [
    'overview',
    'sites',
    'stations',
    'sessions',
    'reservations',
    'smart',
    'analytics',
    'billing',
    'incidents',
    'events',
    'lab',
    'audit-logs',
  ],
}
function Login({ done }: { done: (u: Row) => void }) {
  const [err, error] = useState(''),
    [busy, set] = useState(false)
  const { data: info } = useQuery({ queryKey: ['info'], queryFn: () => api('auth/info') })
  async function enter(body: Row) {
    set(true)
    error('')
    try {
      done((await api('auth/login', body)).user)
    } catch (e: any) {
      error(e.message)
    } finally {
      set(false)
    }
  }
  return (
    <div className="signin">
      <div className="cover">
        <Brand />
        <img src="/hub.png" alt="Virtual EV charging site" />
        <div className="coverfoot">
          <span className="pulse" /> Virtual network · OCPP 2.0.1
        </div>
      </div>
      <section>
        <form
          onSubmit={(e) => {
            e.preventDefault()
            enter(Object.fromEntries(new FormData(e.currentTarget)))
          }}
        >
          <Brand />
          <small className="eyebrow">OPERATIONS CONSOLE</small>
          <h1>Sign in to VoltMesh</h1>
          <p>Manage your charging network from one workspace.</p>
          <label>
            Email address
            <Input
              name="email"
              autoComplete="username"
              placeholder="you@company.com"
              type="email"
              required
            />
          </label>
          <label>
            Password
            <Input
              name="password"
              type="password"
              placeholder="Enter your password"
              autoComplete="current-password"
              required
            />
          </label>
          {err && <div className="warn" role="alert">{err}</div>}
          <Button variant="legacy" size="native" className="primary" disabled={busy}>
            {busy ? "Signing in…" : "Sign in"} <ArrowRight />
          </Button>
          {info?.demo && (
            <>
              <div className="divider">Local simulator</div>
              <Button variant="legacy" size="native"
                type="button"
                disabled={busy}
                onClick={() => enter({ email: 'admin@chargegrid.local', password: 'ChargeGrid-Demo!' })}
              >
                <FlaskConical /> Open demo workspace
              </Button>
            </>
          )}
        </form>
      </section>
    </div>
  )
}
function Console({ user, logout }: { user: Row; logout: () => void }) {
  const [dark,setDark]=useState(()=>{try{return localStorage.getItem('voltmesh-theme')==='dark'}catch{return false}})
  useEffect(()=>{document.documentElement.dataset.theme=dark?'dark':'light';try{localStorage.setItem('voltmesh-theme',dark?'dark':'light')}catch{};return ()=>{delete document.documentElement.dataset.theme}},[dark])
  const [route, setRoute] = useState(location.hash.slice(1)),
    [scope, setScope] = useState(''),
    [nav, setNav] = useState(false),
    [profile, setProfile] = useState(false),
    [stream, setStream] = useState(false)
  const [modal, show] = useState<{ kind: string; data: Row } | null>(null),
    [toast, notify] = useState<{ text: string; error: boolean } | null>(null)
  const menuButton=useRef<HTMLButtonElement>(null)
  const navPanel=useRef<HTMLElement>(null)
  useEffect(()=>{
    if(!nav)return
    navPanel.current?.querySelector<HTMLElement>('a[aria-current=page],a')?.focus()
    const key=(e:KeyboardEvent)=>{if(e.key==='Escape'){e.preventDefault();setNav(false);menuButton.current?.focus()}}
    window.addEventListener('keydown',key)
    return ()=>window.removeEventListener('keydown',key)
  },[nav])
  const can = (p: string) => user.role === 'Admin' || access[user.role]?.includes(p)
  const [name, id] = route.split('/')
  const page =
    name === 'station'
      ? 'station'
      : name && menu.some(([, items]) => items.some(([k]) => k === name)) && can(name)
        ? name
        : user.role === 'Driver'
          ? 'stations'
          : 'overview'
  const title = menu
    .flatMap(([, items]) => items.map(([key, title]) => ({ key, title })))
    .find((v) => v.key === page)?.title
  const single = ['station', 'lab', 'members'].includes(page)
  const site = single ? '' : page === 'stations' && id ? id : scope
  const q = 'site=' + encodeURIComponent(site)
  const { data: all = [], isLoading, error, dataUpdatedAt, refetch } = useData<Device[]>('stations')
  const { data: sites = [], isLoading: sitesLoading, error: sitesError } = useData('sites')
  const { data: live = [] } = useData(
    'sessions?live=1&' + q,
    can('sessions') || page === 'overview' || page === 'analytics',
  )
  const { data: inc = [] } = useData('incidents?' + q, can('incidents'))
  const active = inc.filter((v) => v.status !== 'Resolved').length
  const devices = all.filter((d) => !site || d.site === site)
  const open = (kind: string, data: Row = {}) => show({ kind, data })
  const go = (p: string) => {
    location.hash = p
    setNav(false)
    setProfile(false)
    window.scrollTo(0, 0)
  }
  useEffect(() => {
    const change = () => setRoute(location.hash.slice(1))
    const key = (e: KeyboardEvent) => {
      if ((e.ctrlKey || e.metaKey) && e.key === 'k') {
        e.preventDefault()
        open('find')
      }
    }
    window.addEventListener('hashchange', change)
    window.addEventListener('keydown', key)
    const feed = new EventSource('/api/v1/events/stream')
    let connected=false, lastFleet=0
    const refresh = () => {
      const now=Date.now(), includeFleet=now-lastFleet>=5000
      if(includeFleet)lastFleet=now
      void client.invalidateQueries({
        queryKey:['live'],
        predicate:query=>includeFleet||!['stations','sites'].includes(String(query.queryKey[1]))
      },{cancelRefetch:false})
    }
    feed.onmessage = () => {
      connected=true
      setStream(true)
      refresh()
    }
    feed.onerror = () => {
      connected=false
      setStream(false)
    }
    const fallback=window.setInterval(()=>{if(!connected)refresh()},10000)
    return () => {
      window.clearInterval(fallback)
      feed.close()
      window.removeEventListener('hashchange', change)
      window.removeEventListener('keydown', key)
    }
  }, [])
  useEffect(() => {
    if (!toast) return
    const t = setTimeout(() => notify(null), 4000)
    return () => clearTimeout(t)
  }, [toast])
  const act = async (path: string, body: Row, method?: string) => {
    try {
      const r = await api(path, body, method)
      client.invalidateQueries({ queryKey: ['live'] })
      notify({
        text:
          r.queued != null
            ? r.queued + ' device commands queued'
            : r.status === 'Queued'
              ? 'Queued · waiting for station response'
              : r.status || 'Saved successfully',
        error: false,
      })
      return r
    } catch (e: any) {
      notify({ text: e.message, error: true })
    }
  }
  const props: UI = {
    user,
    devices,
    sites,
    site,
    go,
    live,
    inc,
    act,
    open,
    book: (id, ev) => open('reserve', { id, ev }),
  }
  const pages: Record<string, JSX.Element> = {
    overview: <Overview {...props} />,
    sites: <Sites {...props} />,
    stations: <Stations {...props} />,
    station: <Station {...props} id={id} />,
    sessions: <Sessions {...props} />,
    reservations: <Reservations {...props} />,
    billing: <Sessions {...props} billing />,
    smart: <Smart {...props} key={site} />,
    analytics: <Analytics {...props} />,
    incidents: <Incidents {...props} />,
    lab: <Lab {...props} />,
  }
  return (
    <div className={'app ' + (nav ? 'navopen' : '')}>
      {nav && <div className="shade" onClick={() => setNav(false)} />}
      <aside ref={navPanel} id="workspace-navigation" aria-label="Workspace navigation">
        <Brand />
        <div className="workspace-label"><span className="workspace-mark"><Building2 size={17}/></span><div><b>{user.org === 'NUSA' ? 'Nusantara EV' : user.org}</b><small>Operations workspace</small></div></div>
        <nav aria-label="Console pages">
          {menu.map(
            ([group, items]) =>
              items.some(([k]) => can(k)) && (
                <div key={group}>
                  <small>{group}</small>
                  {items.map(
                    ([k, title, Icon]) =>
                      can(k) && (
                        <a
                          key={k}
                          className={
                            (k === (page === 'station' ? 'stations' : page) ? 'sel ' : '') + 'nav-' + k
                          }
                          aria-current={k === (page === 'station' ? 'stations' : page) ? 'page' : undefined}
                          href={'#' + k}
                          onClick={() => {
                            setNav(false)
                            window.scrollTo(0, 0)
                          }}
                        >
                          <Icon />
                          {title}
                          {k === 'incidents' && active > 0 && <span>{active}</span>}
                        </a>
                      ),
                  )}
                </div>
              ),
          )}
        </nav>
        <div className="system">
          <i className={stream ? 'pulse' : 'off'} />
          <div>
            {stream ? 'Live connection' : 'Reconnecting'}
            <small>Simulator · OCPP 2.0.1</small>
          </div>
        </div>
      </aside>
      <main>
        <div className="top">
          <Button variant="legacy" size="native" ref={menuButton} aria-label="Menu" aria-controls="workspace-navigation" aria-expanded={nav} className="icon mobile" onClick={() => setNav(true)}>
            <Menu />
          </Button>
          <Building2 className="office" />
          <b className="workspace">{user.org === 'NUSA' ? 'Nusantara EV' : user.org}</b>
          <ChevronRight className="chev" />
          <span className="crumb">{title || 'Station details'}</span>
          <div className="spacer" />
          <Button variant="legacy" size="native" className="search" onClick={() => open('find')} aria-label="Search stations">
            <Search />
            <span>Search stations</span>
            <kbd>{/Mac|iPhone|iPad/.test(navigator.platform) ? "⌘ K" : "Ctrl K"}</kbd>
          </Button>
          <Button variant="legacy" size="native" className="icon theme-toggle" aria-label={dark?"Switch to light theme":"Switch to dark theme"} onClick={()=>setDark(v=>!v)}>{dark?<Sun/>:<Moon/>}</Button>
          {can('incidents') && (
            <Button variant="legacy" size="native" aria-label="Incidents" className="icon bell" onClick={() => go('incidents')}>
              <Bell />
              {active > 0 && <i />}
            </Button>
          )}
          <Button variant="legacy" size="native" className="avatar" aria-label="Account menu" aria-expanded={profile} onClick={() => setProfile(!profile)}>
            <span>
              {user.name
                .split(' ')
                .slice(0, 2)
                .map((s: string) => s[0])
                .join('')}
            </span>
            <div>
              {user.name}
              <small>{user.role}</small>
            </div>
            <ChevronDown />
          </Button>
          {profile && (
            <div className="popup panel">
              <b>{user.email}</b>
              <p>
                {user.role} · {user.site || 'All sites'}
              </p>
              <Button variant="legacy" size="native" onClick={logout}>
                <LogOut />
                Sign out
              </Button>
            </div>
          )}
        </div>
        <div className="content">
          <div className="pagetitle">
            <div className="row">
              {page === 'station' && (
                <Button variant="legacy" size="native" className="icon" aria-label="Back to station explorer" onClick={() => go('stations')}>
                  <ArrowLeft />
                </Button>
              )}
              <div className="heading-copy"><small className="page-kicker">{page === 'overview' ? 'NETWORK OPERATIONS' : 'WORKSPACE'}</small><h1>{page === 'overview' ? 'Network overview' : title || id}</h1><p>{pageDescription[page]}</p></div>
              {page === 'overview' && (
                <span className="live">
                  <i className={stream ? 'pulse' : 'off'} />
                  {stream ? 'Live' : 'Polling'}
                </span>
              )}
            </div>
            <div className="row">
              {!single && (
                <Select
                  icon={<MapPin size={16} />}
                  label="Filter by charging site"
                  value={site}
                  set={(v) => {
                    if (id) go('stations')
                    setScope(v)
                  }}
                  items={[['', 'All sites'], ...sites.map((s) => [s.id, s.name])]}
                />
              )}
              {page === 'overview' && (
                <Export
                  name="network"
                  rows={devices.map(({ id, site_name, online, last_seen, units }) => ({
                    id,
                    site_name,
                    online,
                    last_seen,
                    power_w: units.reduce((s, u) => s + u.power_w, 0),
                  }))}
                />
              )}
              {page === 'reservations' && (
                <Button variant="default" onClick={() => props.book()}>
                  <Plus />
                  New reservation
                </Button>
              )}
              {user.role === 'Admin' && ['sites', 'stations'].includes(page) && (
                <Button variant="default" onClick={() => open(page === 'sites' ? 'site' : 'station')}>
                  <Plus />
                  {page === 'sites' ? 'Add site' : 'Provision station'}
                </Button>
              )}
            </div>
          </div>
          <div className="connection-strip" role="status"><span><i className={stream ? 'pulse' : 'off'}/>{stream ? 'Live event stream' : 'Fallback polling'}</span><span>{dataUpdatedAt ? 'Fleet updated '+new Date(dataUpdatedAt).toLocaleTimeString('en-GB',{timeZone:'Asia/Jakarta'})+' WIB' : 'Waiting for fleet data'}</span><span className="simulation-label">Virtual network</span></div>
          {(error || sitesError) && (!dataUpdatedAt || !sites.length) ? (
            <div className="panel network-empty" role="alert"><AlertCircle size={28}/><h2>Unable to refresh network</h2><p>Check the service connection, then try again.</p><Button variant="default" onClick={()=>{void refetch();void client.invalidateQueries({queryKey:['live','sites']})}}>Retry connection</Button></div>
          ) : isLoading || sitesLoading ? (
            <div className="network-loading" aria-busy="true" aria-label="Loading network"><div className="stats">{[1,2,3,4].map(n=><div key={n} className="panel skeleton-card"><span/><span/><span/></div>)}</div><div className="panel skeleton-chart"/></div>
          ) : !sites.length && page !== 'sites' && page !== 'members' ? (
            <div className="panel network-empty"><MapPin size={30}/><h2>No charging sites yet</h2><p>{user.role==='Admin'?'Create your first charging site to begin provisioning virtual stations.':'No charging sites are available in your access scope.'}</p>{user.role==='Admin'&&<Button variant="default" onClick={()=>open('site')}><Plus/> Add charging site</Button>}</div>
          ) : (
            <>{(error||sitesError)&&<div className="warn" role="alert">Latest refresh failed. Showing previously loaded network data.</div>}{pages[page] || <Explorer key={page} mode={page} {...props} />}</>
          )}
          <footer>
            VoltMesh Console <span>Virtual devices · Simulated billing · WIB (UTC+7)</span>
          </footer>
        </div>
      </main>
      {modal && <Dialog {...props} {...modal} close={() => show(null)} />}
      {toast && (
        <div role="status" className={'toast ' + (toast.error ? 'err' : '')}>
          {toast.error ? <AlertCircle /> : <Check />}
          {toast.text}
        </div>
      )}
    </div>
  )
}
function App() {
  const [user, set] = useState<Row | null | undefined>()
  useEffect(() => {
    api('me')
      .then(set)
      .catch(() => set(null))
    const clear = () => {
      client.clear()
      set(null)
    }
    window.addEventListener('expired', clear)
    return () => window.removeEventListener('expired', clear)
  }, [])
  if (user === undefined) return null
  return user ? (
    <Console
      user={user}
      logout={async () => {
        await api('auth/logout', {})
        client.clear()
        location.hash = ''
        set(null)
      }}
    />
  ) : (
    <Login done={set} />
  )
}
createRoot(document.getElementById('root')!).render(
  <QueryClientProvider client={client}>
    <App />
  </QueryClientProvider>,
)
