import { Card } from './components/ui/card'
import { Button } from './components/ui/button'
import { useState } from 'react'
import {
  ResponsiveContainer,
  Area,
  Line,
  ComposedChart,
  CartesianGrid,
  Tooltip,
  XAxis,
  YAxis,
  PieChart,
  Pie,
  Cell,
} from 'recharts'
import {
  Zap,
  Server,
  PlugZap,
  Activity,
  ArrowRight,
  TriangleAlert,
  Unplug,
  CalendarDays,
  Siren,
  RadioTower,
  ChevronRight,
} from 'lucide-react'
import {
  UI,
  Row,
  Select,
  num,
  kw,
  elapsed,
  clock,
  label,
  status,
  Table,
  Badge,
  useData,
  Export,
} from './shared'
const palette: Record<string, string> = {
  Charging: '#11bd8a',
  Available: '#5087f5',
  Reserved: '#9f78ed',
  Faulted: '#ffae46',
  Offline: '#b3bfce',
  Unavailable: '#ed7181',
}
function Distribution({ devices }: UI) {
  const counts: Row = {}
  for (const d of devices) {
    const k = status(d)
    counts[k] = (counts[k] || 0) + 1
  }
  const data = Object.keys(palette)
    .map((name) => ({ name, value: counts[name] || 0 }))
    .filter((v) => v.name !== 'Unavailable' || v.value)
  return (
    <Card className="panel distribution">
      <header>
        <h2>Station status</h2>
        <RadioTower size={18} />
      </header>
      <div className="ring">
        <PieChart width={170} height={170}>
          <Pie
            isAnimationActive={false}
            dataKey="value"
            data={data}
            startAngle={90}
            endAngle={-270}
            innerRadius={61}
            outerRadius={79}
            paddingAngle={2}
            stroke="none"
          >
            {data.map((v) => (
              <Cell key={v.name} fill={palette[v.name]} />
            ))}
          </Pie>
        </PieChart>
        <div>
          <strong>{devices.length}</strong>
          <small>Stations</small>
        </div>
      </div>
      <div className="legend">
        {data.map((a) => (
          <div key={a.name}>
            <i style={{ background: palette[a.name] }} />
            {a.name}
            <b>{a.value}</b>
            <small>{num((100 * a.value) / (devices.length || 1), 0)}%</small>
          </div>
        ))}
      </div>
    </Card>
  )
}
export function Energy({ site, analytics = false }: { site: string; analytics?: boolean }) {
  const [range, setRange] = useState('Last 24 hours')
  const { data: series = [] } = useData('analytics?site=' + site)
  const step = range === 'Last 7 days' ? 24 : 1
  const len = step === 1 ? 24 : 7
  const hour = 3600000
  const t = Math.floor(Date.now() / hour) * hour
  const capacity = new Map(series.map((h) => [Date.parse(h.at_hour), h.wh]))
  const data = Array.from({ length: len }, (_, i) => {
    const at = t - hour * (len - i) * step
    const sum = (delta: number) =>
      Array.from({ length: step }, (_, j) => capacity.get(at + (j - delta) * hour) || 0).reduce(
        (a, b) => a + b,
        0,
      ) / 1000
    const local = new Date(at + 7 * hour)
    return {
      time:
        step === 1
          ? String(local.getUTCHours()).padStart(2, '0') + ':00'
          : local.toLocaleDateString('en-GB', { day: 'numeric', month: 'short', timeZone: 'UTC' }),
      current: +sum(0).toFixed(2),
      previous: +sum(step * len).toFixed(2),
    }
  })
  const sum = data.reduce((a, b) => a + b.current, 0)
  const prev = data.reduce((a, b) => a + b.previous, 0)
  return (
    <Card className="panel energy">
      <header>
        <h2>Energy delivered</h2>
        <div className="row">
          {analytics && <Export name="energy" rows={data} />}
          <Select
            icon={<CalendarDays size={15} />}
            value={range}
            set={setRange}
            items={['Last 24 hours', 'Last 7 days']}
          />
        </div>
      </header>
      <div className="chartstat">
        <strong>
          {num(sum, 1)} <small>kWh</small>
        </strong>
        {prev > 0 && (
          <span className={sum >= prev ? 'up' : 'down'}>
            {sum >= prev ? '↗' : '↘'} {num(Math.abs((100 * sum) / prev - 100), 1)}%
          </span>
        )}
      </div>
      <div className="keys">
        <span />
        Current period
        <span />
        Previous period
      </div>
      <div className="plot">
        <ResponsiveContainer width="100%" height="100%">
          <ComposedChart data={data} margin={{ left: -10, top: 12, bottom: 0, right: 14 }}>
            <defs>
              <linearGradient id="mint" x1="0" y1="0" x2="0" y2="1">
                <stop offset="0%" stopColor="#14c38f" stopOpacity=".25" />
                <stop offset="100%" stopColor="#14c38f" stopOpacity=".015" />
              </linearGradient>
            </defs>
            <CartesianGrid vertical={false} strokeDasharray="4 4" stroke="#dfe6ed" />
            <XAxis
              dataKey="time"
              axisLine={false}
              tickLine={false}
              minTickGap={22}
              tickMargin={10}
              tick={{ fill: '#758399', fontSize: 11 }}
            />
            <YAxis
              axisLine={false}
              tickLine={false}
              tickMargin={8}
              tick={{ fill: '#758399', fontSize: 11 }}
              tickFormatter={(n) => (n >= 1000 ? n / 1000 + 'k' : n)}
            />
            <Tooltip
              formatter={(v: number, n: string) => [
                num(v, 2) + ' kWh',
                n === 'current' ? 'Current' : 'Previous',
              ]}
              contentStyle={{ borderRadius: 10, border: '1px solid #e2e8ef', fontSize: 12 }}
            />
            <Line
              type="monotone"
              dataKey="previous"
              stroke="#a3b4c9"
              strokeWidth={2}
              strokeDasharray="5 5"
              dot={false}
              isAnimationActive={false}
            />
            <Area
              type="monotone"
              dataKey="current"
              stroke="#05ae80"
              fill="url(#mint)"
              strokeWidth={2.7}
              isAnimationActive={false}
              dot={false}
            />
          </ComposedChart>
        </ResponsiveContainer>
      </div>
    </Card>
  )
}
export function KPIs({ devices, sites, live, site }: UI) {
  const online = devices.filter((d) => d.online).length
  const units = devices.flatMap((d) => d.units)
  const load = devices
    .filter((d) => d.online)
    .flatMap((d) => d.units)
    .reduce((n, v) => n + v.power_w, 0)
  const cap = sites.filter((s) => !site || site === s.id).reduce((n, v) => n + v.capacity_w, 0)
  const utilization = (100 * live.length) / (units.length || 1)
  const cards = [
    {
      title: 'Total stations',
      value: num(devices.length),
      hint: (site ? 1 : sites.length) + ' charging sites',
      icon: Server,
      color: '#4577ed',
      detail: num(units.length) + ' EVSEs',
    },
    {
      title: 'Online rate',
      value: num((100 * online) / (devices.length || 1), 1),
      unit: '%',
      hint: online + ' online',
      detail: devices.length - online + ' offline',
      icon: Activity,
      color: '#0aa87c',
    },
    {
      title: 'Live sessions',
      value: num(live.length),
      detail: num(utilization, 1) + '% in use',
      hint: live.filter((v) => v.online && v.status === 'Charging').length + ' charging',
      icon: PlugZap,
      color: '#8962e8',
    },
    {
      title: 'Power demand',
      value: num(load / (load > 1e6 ? 1e6 : 1e3), 2),
      unit: load > 1e6 ? ' MW' : ' kW',
      hint: num((100 * load) / (cap || 1), 1) + '% of capacity',
      detail: '',
      icon: Zap,
      color: '#e79a22',
    },
  ]
  return (
    <div className="stats">
      {cards.map((c) => (
        <Card key={c.title} className="panel">
          <div className="stathead">
            {c.title}
            <span style={{ color: c.color, background: c.color + '13' }}>
              <c.icon size={19} />
            </span>
          </div>
          <strong>
            {c.value}
            <small>{c.unit}</small>
          </strong>
          <div className="statbottom">
            {c.hint}
            {c.detail && (
              <>
                <i />
                {c.detail}
              </>
            )}
          </div>
        </Card>
      ))}
    </div>
  )
}
function SiteCapacity({sites,site,go}:UI){
 const rows=sites.filter(s=>!site||s.id===site).slice().sort((a,b)=>Number(b.watts||0)/Math.max(1,Number(b.capacity_w||0))-Number(a.watts||0)/Math.max(1,Number(a.capacity_w||0)))
 return <Card className="panel capacity-panel"><header><div><h2>Site capacity</h2><p>Current power draw against configured limits</p></div><Button variant="legacy" size="native" className="link" onClick={()=>go('sites')}>All sites <ArrowRight/></Button></header>
 <div className="capacity-list">{rows.length?rows.map(s=>{
 const ratio=s.capacity_w>0?100*Number(s.watts||0)/s.capacity_w:0
 const over=ratio>100
 return <div className="capacity-row" key={s.id}><div className="capacity-name"><b>{s.name}</b><small>{s.city} · {s.connected}/{s.stations} online</small></div><div className="capacity-track"><div className={'capacity-fill '+(over?'capacity-over':ratio>=80?'capacity-near':'')} style={{width:Math.min(100,Math.max(0,ratio))+'%'}}/></div><div className="capacity-values"><b>{kw(s.watts||0)} / {kw(s.capacity_w||0)}</b><small>{num(ratio,1)}% used {over?' · Over limit':''}</small></div></div>
 }):<p className="capacity-empty">No sites in this scope.</p>}</div></Card>
}
export function Overview(props: UI) {
  const { inc, live, go, site, open } = props
  const incidents = inc.filter((x) => x.status !== 'Resolved')
  return (
    <>
      <KPIs {...props} />
      <div className="split">
        <Energy site={site} />
        <Distribution {...props} />
      </div>
      <SiteCapacity {...props}/>
      <div className="split bottom">
        <Card className="panel">
          <header>
            <h2>
              Live sessions <span className="count">{live.length}</span>
            </h2>
            {props.user.role !== 'Finance' && (
              <Button variant="legacy" size="native" className="link" onClick={() => go('sessions')}>
                View all <ArrowRight />
              </Button>
            )}
          </header>
          <Table
            cols={['Station', 'Site', 'Power', 'Energy', 'Duration']}
            rows={live
              .slice(0, 5)
              .map((v) => [
                <b>{v.station}</b>,
                v.site_name,
                v.online ? kw(v.power_w) : <Badge v="Stale" />,
                num(v.energy_wh / 1000, 2) + ' kWh',
                elapsed(v.started),
              ])}
            onRow={(i) => go('station/' + live[i].station)}
            empty="No active sessions"
          />
        </Card>
        <Card className="panel">
          <header>
            <h2>Recent incidents</h2>
            {props.user.role !== 'Finance' && (
              <Button variant="legacy" size="native" className="link" onClick={() => go('incidents')}>
                View all <ArrowRight />
              </Button>
            )}
          </header>
          {incidents.slice(0, 4).map((v) => (
            <Button variant="legacy" size="native" key={v.id} className="issue" onClick={() => open('incident', v)}>
              <span>{v.kind === 'DEVICE_OFFLINE' ? <Unplug /> : <TriangleAlert />}</span>
              <div>
                <b>{label(v.kind)}</b>
                <small>
                  {v.station} · {clock(v.updated, false)}
                </small>
              </div>
              <ChevronRight />
            </Button>
          ))}
          {!incidents.length && (
            <div className="empty">
              <Siren />
              No open incidents
            </div>
          )}
        </Card>
      </div>
    </>
  )
}
