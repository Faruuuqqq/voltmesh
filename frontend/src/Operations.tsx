import { Input } from './components/ui/input'
import { useState } from 'react'
import { Button } from './components/ui/button'
import { Card } from './components/ui/card'
import {
  ArrowLeft,
  ArrowUpRight,
  ChevronRight,
  MapPin,
  Power,
  RadioTower,
  RotateCcw,
  Send,
  Activity, Zap, PlugZap, AlertTriangle, List, LayoutGrid, X,
} from 'lucide-react'
import {
  UI,
  Row,
  Export,
  Select,
  Filter,
  Table,
  Badge,
  kw,
  num,
  elapsed,
  clock,
  status,
  useData,
  money,
} from './shared'
import { Energy, KPIs } from './Overview'
import { Metric, UtilizationBar } from './components/metrics'
export function Sites(p: UI) {
  const { sites, go, site } = p
  return (
    <div className="sitegrid">
      {sites
        .filter((s) => !site || s.id === site)
        .map((s) => (
          <Card className="panel site" key={s.id}>
            <MapPin />
            <h2>{s.name}</h2>
            <p>
              {s.city} · {s.id}
            </p>
            <div className="pair">
              <b>
                {s.connected}/{s.stations} online
              </b>
              <span>{money(s.tariff)}/kWh</span>
            </div>
            <progress value={s.watts} max={s.capacity_w} />
            <div className="pair">
              <span>{kw(s.watts)}</span>
              <b>{kw(s.capacity_w)} limit</b>
            </div>
            <Button variant="legacy" size="native" onClick={() => go('stations/' + s.id)}>
              Explore stations <ArrowUpRight />
            </Button>
          </Card>
        ))}
    </div>
  )
}
export function Stations(p: UI) {
  const [q, search] = useState(''), [state, filter] = useState('All statuses'), [vendor, setVendor] = useState('All vendors')
  const [view,setView]=useState<'table'|'cards'>('table')
  const [order,setOrder]=useState('Station ID')
  const [page,setPage]=useState(0)
  const online=p.devices.filter(d=>d.online).length
  const charging=p.devices.filter(d=>status(d)==='Charging').length
  const ds = p.devices.filter(d=>
      (state==='All statuses'||state===status(d)) &&
      (vendor==='All vendors'||vendor===d.vendor) &&
      [d.id,d.site_name,d.city,d.model,d.serial].join(' ').toLowerCase().includes(q.toLowerCase())
    ).slice().sort((a,b)=>order==='Power demand'?
      (b.online?b.units.reduce((s,u)=>s+u.power_w,0):0)-(a.online?a.units.reduce((s,u)=>s+u.power_w,0):0):
      order==='Last seen'?Date.parse(b.last_seen||'1970-01-01')-Date.parse(a.last_seen||'1970-01-01'):a.id.localeCompare(b.id))
  const offset=Math.min(page*12,Math.max(0,Math.floor((ds.length-1)/12)*12))
  function clear(){search('');filter('All statuses');setVendor('All vendors');setOrder('Station ID');setPage(0)}
  return <>
    <div className="stats">
      <Metric icon={RadioTower} label="Registered stations" value={num(p.devices.length)} detail="In selected scope"/>
      <Metric icon={Activity} label="Online" value={num(online)} detail={num(100*online/Math.max(1,p.devices.length),1)+'% connected'}/>
      <Metric icon={PlugZap} label="Charging" value={num(charging)} detail="Stations in charging status"/>
      <Metric icon={AlertTriangle} label="Offline" value={num(p.devices.length-online)} detail="Connection unavailable"/>
    </div>
    <Card className="panel inventory">
      <header className="inventory-heading"><div><h2>Station inventory</h2><p>{ds.length} of {p.devices.length} stations · {view==='table'?'Table':'Card'} view</p></div>
        <div className="row"><div className="view-toggle" role="group" aria-label="Inventory view">
          <Button aria-label="Table view" aria-pressed={view==='table'} onClick={()=>setView('table')}><List size={16}/></Button>
          <Button aria-label="Card view" aria-pressed={view==='cards'} onClick={()=>setView('cards')}><LayoutGrid size={16}/></Button>
        </div><Export name="stations" rows={ds}/></div>
      </header>
      <div className="inventory-filters toolbar">
        <Filter q={q} set={v=>{search(v);setPage(0)}} placeholder="Search stations or sites"/>
        <Select label="Station status" value={state} set={v=>{filter(v);setPage(0)}} items={['All statuses','Charging','Available','Offline','Reserved','Faulted','Unavailable']}/>
        <Select label="Station vendor" value={vendor} set={v=>{setVendor(v);setPage(0)}} items={['All vendors',...new Set(p.devices.map(d=>d.vendor))]}/>
        <Select label="Sort stations" value={order} set={v=>{setOrder(v);setPage(0)}} items={['Station ID','Power demand','Last seen']}/>
        {(q||state!=='All statuses'||vendor!=='All vendors'||order!=='Station ID')&&<Button onClick={clear}><X size={14}/> Clear filters</Button>}
      </div>
      {view==='table'?<Table key={[q,state,vendor,order].join('|')} cols={['Station','Location','Vendor','Connection','Status','Live power','Last seen','']}
        rows={ds.map(d=>[<div className="station-cell"><b>{d.id}</b><small>{d.model} · {d.units.length} EVSEs</small></div>,d.site_name,d.vendor,<Badge v={d.online?'Online':'Offline'}/>,<Badge v={status(d)}/>,d.online?kw(d.units.reduce((a,u)=>a+u.power_w,0)):'—',clock(d.last_seen,false),<ChevronRight/>])}
        onRow={i=>p.go('station/'+ds[i].id)} empty="No stations match these filters"/>:
      <><div className="inventory-cards">{ds.slice(offset,offset+12).map(d=><div className="station-tile" key={d.id}>
        <div className="pair"><RadioTower size={20}/><Badge v={status(d)}/></div><h3>{d.id}</h3><p>{d.site_name} · {d.model}</p>
        <div className="pair"><span>Live power</span><b>{d.online?kw(d.units.reduce((a,u)=>a+u.power_w,0)):'Stale'}</b></div>
        <div className="pair"><span>Ports</span><b>{d.units.length} EVSEs</b></div>
        <Button onClick={()=>p.go('station/'+d.id)}>Station details <ArrowUpRight/></Button>
      </div>)}</div>{!ds.length&&<div className="empty">No stations match these filters</div>}
      {ds.length>12&&<div className="pager"><span>{offset+1}–{Math.min(offset+12,ds.length)} of {ds.length}</span><Button disabled={!offset} onClick={()=>setPage(offset/12-1)}>Previous</Button><Button disabled={offset+12>=ds.length} onClick={()=>setPage(offset/12+1)}>Next</Button></div>}</>}
    </Card>
  </>
}
export function Station(p: UI & { id: string }) {
  const d = p.devices.find((s) => s.id === p.id)
  const allow = ['Admin', 'Manager', 'Operator'].includes(p.user.role)
  const { data: log = [] } = useData('commands?station=' + p.id, allow)
  const { data: hist = [] } = useData('stations/' + p.id + '/telemetry', p.user.role !== 'Driver')
  if (!d)
    return (
      <Button variant="legacy" size="native" onClick={() => p.go('stations')}>
        <ArrowLeft /> Station explorer
      </Button>
    )
  const stationPower=d.units.reduce((a,u)=>a+Number(u.power_w||0),0)
  const command = (evse: number, action: string) =>
    p.act('stations/' + d.id + '/commands', { evse, action })
  return (
    <>
      <Card className="panel detail">
        <div>
          <div className="row">
            <RadioTower />
            <h2>{d.site_name}</h2>
            <Badge v={d.online ? 'Online' : 'Offline'} />
          </div>
          <p>
            {d.vendor} {d.model} · S/N {d.serial} · Firmware {d.firmware} · Last seen{' '}
            {clock(d.last_seen)}
          </p>
        </div>
        <div className="row">
        {p.user.role==='Admin' && <Button onClick={async()=>{if(!window.confirm('Rotate credential? The station must be reconfigured to reconnect.'))return;const result=await p.act('stations/'+d.id+'/rotate-credential',{});if(result?.credential)p.open('json',result)}}>Rotate credential</Button>}
        {allow && (
          <Button variant="legacy" size="native" disabled={!d.online} onClick={() => command(1, 'Reset')}>
            <RotateCcw />
            Reset station
          </Button>
        )}
        </div>
      </Card>
      {!d.online && (
        <div className="warn">
          Offline · Samples are stale. Active transactions remain open until the station reconnects.
        </div>
      )}
      <div className="stats station-summary"><Metric icon={PlugZap} label="EVSEs" value={num(d.units.length)} detail="Configured ports"/><Metric icon={Activity} label="Active sessions" value={num(d.units.filter(u=>u.session).length)} detail="Reported sessions"/><Metric icon={Zap} label="Live power" value={d.online?kw(stationPower):"Stale"} detail="Combined EVSE demand"/><Metric icon={RadioTower} label="Connection" value={d.online?"Online":"Offline"} detail={clock(d.last_seen,false)}/></div>
      <div className="units">
        {d.units.map((u) => (
          <Card className="panel unit" key={u.evse}>
            <header>
              <h2>
                EVSE {u.evse} · {u.kind}
              </h2>
              <Badge v={u.status} />
            </header>
            <div className="numbers">
              <div>
                <small>{d.online?"Live power":"Last reported power"}</small>
                <b>{kw(u.power_w)}</b>
              </div>
              <div>
                <small>Meter</small>
                <b>{num(u.meter_wh / 1000, 3)} kWh</b>
              </div>
              <div>
                <small>Power limit</small>
                <b>{kw(u.applied_w ?? u.max_w)}</b>
              </div>
            </div>
            <div className="unit-load"><UtilizationBar value={u.power_w} max={u.applied_w??u.max_w} label={d.online?"Power vs applied limit":"Last reported vs applied limit"}/></div>
            <div className="row actions">
              {allow && (
                <>
                  <Button variant="legacy" size="native"
                    disabled={!d.online || (!u.session && u.status !== 'Available')}
                    className={u.session ? 'danger' : 'primary'}
                    onClick={() =>
                      command(u.evse, u.session ? 'RequestStopTransaction' : 'RequestStartTransaction')
                    }
                  >
                    <Power />
                    {u.session ? 'Stop session' : 'Start session'}
                  </Button>
                  <Button variant="legacy" size="native" disabled={!d.online} onClick={() => command(u.evse, 'GetCompositeSchedule')}>
                    Schedule
                  </Button>
                  {u.applied_w !== null && (
                    <Button variant="legacy" size="native" disabled={!d.online} onClick={() => command(u.evse, 'ClearChargingProfile')}>
                      Clear limit
                    </Button>
                  )}
                </>
              )}
              {(allow || p.user.role === 'Driver') && u.status === 'Available' && (
                <Button variant="legacy" size="native" onClick={() => p.book(d.id, u.evse)}>Reserve</Button>
              )}
            </div>
          </Card>
        ))}
      </div>
      {allow && (
        <Card className="panel">
          <header>
            <h2>Remote commands</h2>
          </header>
          <Table
            size={5}
            cols={['Created', 'Command', 'EVSE', 'Status', '']}
            rows={log.map((v) => [
              clock(v.created),
              v.action,
              v.evse,
              <Badge v={v.status} />,
              'Details →',
            ])}
            onRow={(i) => p.open('json', log[i])}
            empty="No commands for this station"
          />
        </Card>
      )}
      {p.user.role !== 'Driver' && (
        <Card className="panel">
          <header>
            <h2>Telemetry</h2>
          </header>
          <Table
            size={6}
            cols={['Received', 'Transaction', 'Sequence', 'Source', 'Reading']}
            rows={hist.map((v) => [
              clock(v.at, false),
              v.payload.transactionInfo?.transactionId || v.action,
              v.payload.seqNo ?? '—',
              v.payload.offline ? 'Offline replay' : 'Live',
              num(v.payload.meterValue?.[0]?.sampledValue?.[0]?.value) + ' Wh',
            ])}
            onRow={(i) => p.open('json', hist[i])}
          />
        </Card>
      )}
    </>
  )
}
export function Sessions(p: UI & { billing?: boolean }) {
  const [q, set] = useState('')
  const bill = p.billing
  const adjustments = useData('billing-adjustments?site=' + p.site, !!bill)
  const [reason,setReason] = useState('')
  const discrepancies = useData('billing-discrepancies?site=' + p.site, !!bill)
  const { data = [] } = useData('billing?site=' + p.site, !!bill)
  const rows = (bill ? data : p.live).filter((v) =>
    (v.station + ' ' + v.id + ' ' + v.site_name).toLowerCase().includes(q.toLowerCase()),
  )
  return (
    <>
    {bill&&<div className="stats"><Metric icon={Zap} label="Original bills" value={money(data.reduce((a,v)=>a+Number(v.cost||0),0))} detail="Loaded billing records"/><Metric icon={PlugZap} label="Billed energy" value={num(data.filter(v=>v.cost!=null).reduce((a,v)=>a+Number(v.energy_wh||0),0)/1000,1)+" kWh"} detail="Records with original cost"/><Metric icon={AlertTriangle} label="Discrepancies" value={discrepancies.isLoading||discrepancies.isError?"—":num(discrepancies.data?.length||0)} detail="Up to 500 records"/><Metric icon={Activity} label="Ledger adjustments" value={adjustments.isLoading||adjustments.isError?"—":num(adjustments.data?.length||0)} detail="Up to 500 entries"/></div>}
    <Card className="panel">
      <header>
        <Filter q={q} set={set} placeholder="Station, site or transaction" />
        <Export name={bill ? 'bills' : 'sessions'} rows={rows} />
      </header>
      {bill && (
        <div className="hint">
          Simulated IDR · Last {data.length} sessions ·{' '}
          {money(data.reduce((a, v) => a + (v.cost ?? 0), 0))} billed. Incomplete readings are held for
          review.
        </div>
      )}
      {bill && <div className="block reconciliation-panel">
        <div className="section-intro"><small>RECONCILIATION</small><h2>Billing reconciliation · adjustment ledger</h2></div>
        {discrepancies.isError ? <p>Reconciliation unavailable.</p> : discrepancies.isLoading ? <p>Checking ledger…</p> :
          <><p>{discrepancies.data?.length || 0} discrepancies shown (max 500). Original bills remain unchanged. Corrections are separate ledger entries.</p>
          {(discrepancies.data?.length||0)>0&&<Input aria-label="Correction reason" placeholder="Correction reason (minimum 8 characters)" value={reason} onChange={e=>setReason(e.target.value)}/>}
          <Table empty="No discrepancies to reconcile" cols={['Station','Transaction','Effective','Expected','Action']} rows={(discrepancies.data || []).map(v=>[v.station,v.id,money(v.effective_cost),money(v.expected_cost),['Admin','Finance'].includes(p.user.role)?<Button variant="legacy" size="native" disabled={reason.trim().length<8} onClick={async()=>{if(!window.confirm("Record an append-only billing correction for "+v.id+"?"))return;const result=await p.act('billing-corrections',{station:v.station,id:v.id,reason:reason.trim()});if(result){setReason("");await discrepancies.refetch();await adjustments.refetch()}}}>Record correction</Button>:'Review'])}/>
          <h3>Adjustment history</h3><Table empty="No recorded adjustments" cols={['Station','Transaction','Delta','Reason','Actor']} rows={(adjustments.data||[]).map(v=>[v.station,v.id,money(v.delta),v.reason,v.actor])}/></>}
        </div>}
      <Table
        cols={[
          'Station',
          'EVSE',
          'Site',
          bill ? 'Ended' : 'Duration',
          'Energy',
          bill ? 'Cost' : 'Power',
          'Status',
          '',
        ]}
        rows={rows.map((v) => [
          <b>{v.station}</b>,
          v.evse,
          v.site_name,
          bill ? clock(v.ended) : elapsed(v.started),
          num(v.energy_wh / 1000, 3) + ' kWh',
          bill ? (v.cost == null ? 'Review' : money(v.cost)) : v.online ? kw(v.power_w) : 'Stale',
          <Badge v={v.status} />,
          p.user.role === 'Driver' ? (
            <Button variant="legacy" size="native"
              onClick={(e) => {
                e.stopPropagation()
                p.act('stations/' + v.station + '/commands', {
                  evse: v.evse,
                  action: 'RequestStopTransaction',
                })
              }}
            >
              Stop
            </Button>
          ) : (
            <ChevronRight />
          ),
        ])}
        onRow={(i) => (bill ? p.open('json', rows[i]) : p.go('station/' + rows[i].station))}
      />
    </Card>
    </>
  )
}
export function Reservations(p: UI) {
  const { data = [] } = useData('reservations?site=' + p.site)
  const [day, set] = useState('')
  const rows = data.filter(
    (v) => !day || new Date(Date.parse(v.starts) + 7 * 3600000).toISOString().startsWith(day),
  )
  return (
    <Card className="panel">
      <header className="toolbar">
        <h2>Booking calendar</h2>
        <div className="row">
          <Input type="date" value={day} onChange={(e) => set(e.target.value)} />
          <Button variant="legacy" size="native" onClick={() => set('')}>All dates</Button>
        </div>
      </header>
      <Table
        cols={['Booking', 'Station', 'EVSE', 'Start · WIB', 'End · WIB', 'Status', '']}
        rows={rows.map((v) => [
          '#' + v.id,
          <b>{v.station}</b>,
          v.evse,
          clock(v.starts),
          clock(v.ends),
          <Badge v={v.status} />,
          <div className="row">
            {v.status === 'Confirmed' && v.owner_email === p.user.email && (
              <Button variant="legacy" size="native"
                className="primary"
                onClick={() =>
                  p.act('stations/' + v.station + '/commands', {
                    evse: v.evse,
                    action: 'RequestStartTransaction',
                    reservation: v.id,
                  })
                }
              >
                Start session
              </Button>
            )}
            {['Scheduled', 'Confirmed'].includes(v.status) && (
              <Button variant="legacy" size="native" onClick={() => p.act('reservations/' + v.id, {}, 'DELETE')}>Cancel</Button>
            )}
          </div>,
        ])}
        empty="No reservations for this period"
      />
    </Card>
  )
}
function allocate(requests: number[], available: number) {
  const plan: number[] = []
  const order = requests.map((v, i) => i).sort((i, j) => requests[i] - requests[j])
  order.forEach((i, n) => {
    plan[i] = Math.min(requests[i], Math.floor(available / (order.length - n)))
    available -= plan[i]
  })
  return plan
}
export function Smart(p: UI) {
  const [id, choose] = useState(p.site || p.sites[0]?.id || '')
  const site = p.sites.find((v) => v.id === id)
  const [cap, setCap] = useState(site?.capacity_w / 1000 || 100)
  const [strategy, setStrategy] = useState('fair')
  const [targetSession,setTargetSession]=useState('')
  const [automatic,setAutomatic]=useState(false)
  const [targetKWh,setTargetKWh]=useState(20)
  const [targetDeadline,setTargetDeadline]=useState('')
  const targets=useData('energy-targets?site='+id,!!id && ['Admin','Operator','Manager'].includes(p.user.role))
  const [peak, setPeak] = useState(0)
  const [hints, setHints] = useState<Record<string, { priority?: number; deadline?: string }>>({})
  const { data: cmd = [] } = useData('commands?action=SetChargingProfile&site=' + id)
  const policy = useData<Row>('sites/' + id + '/charging-policy', !!id && ['Admin','Operator','Manager'].includes(p.user.role))
  const units = p.devices
    .filter((d) => d.site === id)
    .flatMap((d) => d.units.map((v) => ({ ...v, station: d.id, online: d.online }) as Row))
    .sort((a, b) => (a.station < b.station ? -1 : a.station > b.station ? 1 : a.evse - b.evse))
  const hintKey = (v: Row) => `${v.station}/${v.evse}`
  const preference = (v: Row): { priority?: number; deadline?: string } => hints[hintKey(v)] || {}
  const rank = (v: Row) => strategy === 'priority' ? -(preference(v).priority || 0)
    : strategy === 'deadline' ? (preference(v).deadline ? new Date(preference(v).deadline!).getTime() : Infinity) : 0
  const order = units.map((_, i) => i).sort((a, b) => rank(units[a]) - rank(units[b]))
  const plan = units.map(() => 0)
  const capW = Math.round(cap * 1000), peakW = Math.round(peak * 1000)
  const valid = Number.isFinite(capW) && capW >= 1000 && capW <= 100000000 && peakW >= 0 && peakW <= capW
  let remaining = valid ? Math.min(capW, peakW || capW) : 0
  for (let start = 0; start < order.length;) {
    let end = start + 1
    while (end < order.length && rank(units[order[start]]) === rank(units[order[end]])) end++
    const group = order.slice(start, end)
    const watts = allocate(group.map((i) => units[i].max_w), remaining)
    group.forEach((i, n) => { plan[i] = watts[n]; remaining -= watts[n] })
    start = end
  }
  const preferences = units.filter((v) => hints[hintKey(v)]).map((v) => ({
    station: v.station, evse: v.evse, priority: preference(v).priority || 0,
    ...(preference(v).deadline ? { deadline: new Date(preference(v).deadline!).toISOString() } : {}),
  }))
  const total = plan.reduce((a, b) => a + b, 0)
  const manual=strategy!=="energy"
  const effectiveCap=valid?Math.min(capW,peakW||capW):0
  const loadSavedPolicy=()=>{
    const saved=policy.data
    if(!saved)return
    setStrategy(saved.strategy||"fair");setPeak(Number(saved.peakW||0)/1000)
    setAutomatic(!!saved.autoDispatch&&p.user.role==="Admin")
    setHints(Object.fromEntries((saved.preferences||[]).map((v:Row)=>[v.station+"/"+v.evse,{priority:v.priority||0,deadline:v.deadline?new Date(Date.parse(v.deadline)-new Date(v.deadline).getTimezoneOffset()*60000).toISOString().slice(0,16):undefined}])))
  }
  return (
    <>
      <Card className="panel block planning-panel">
        <div className="section-intro"><small>01 / MANUAL PLANNING</small><h2>Configure power allocation</h2><p>Preview allocation before sending profiles to virtual devices.</p></div>
        <div className="row spread">
          <Select
            label="Charging site"
            value={id}
            set={(v) => {
              choose(v)
              setAutomatic(false)
              setTargetSession('')
              setCap(p.sites.find((s) => s.id === v)!.capacity_w / 1000)
              setPeak(0)
            }}
            items={p.sites.filter((v) => !p.site || v.id === p.site).map((v) => [v.id, v.name])}
          />
          <Button variant="legacy" size="native"
            className="primary"
            disabled={!units.length || !valid || strategy==='energy'}
            onClick={() => p.act('sites/' + id + '/charging-plan', { capacityW: capW, peakW, strategy, preferences })}
          >
            <Send /> Send profiles
          </Button>
        </div>
        <p>
          Choose an allocation policy. All configured EVSEs, including idle ports, are included.
          Higher priority or earlier deadlines receive capacity first. Only accepted profiles change applied limits.
        </p>
        <div className="row">
          <Input
            aria-label="Proposed site limit slider"
            type="range"
            min={1}
            max={Math.max(
              300,
              Math.ceil(units.reduce((a, v) => a + v.max_w, 0) / 1000),
              site?.capacity_w / 1000 || 0,
            )}
            value={cap}
            onChange={(e) => setCap(+e.target.value)}
          />
          <Input
            aria-label="Proposed site limit in kW"
            type="number"
            className="narrow"
            value={cap}
            min={1}
            max={100000}
            onChange={(e) => setCap(+e.target.value)}
          />
          kW
        </div>
        <div className="row" style={{ flexWrap: 'wrap', marginTop: 12 }}>
          <Select label="Allocation strategy" value={strategy} set={setStrategy} items={[["fair", "Max-min fairness"], ["priority", "Priority first"], ["deadline", "Earliest deadline first"], ["energy", "Energy target (shadow)"]]} />
          <label>Peak cap (kW, 0 = off) <Input type="number" className="narrow" min={0} max={cap} value={peak} onChange={(e) => setPeak(+e.target.value)} /></label>
        </div>
        {(strategy === "priority" || strategy === "deadline") && <p>Set hints in the table. Equal ranks share capacity fairly. Lower ranks can receive zero; deadlines are scheduling hints, not energy guarantees.</p>}
        {!valid && <p>Enter a valid site limit and a peak cap no greater than the site limit.</p>}
        <div className="numbers">
          <div>
            <small>Configured limit</small>
            <b>{kw(site?.capacity_w)}</b>
          </div>
          <div>
            <small>Proposed allocation</small>
            <b>{manual?kw(total):"Shadow plan"}</b>
          </div>
          <div>
            <small>Remaining</small>
            <b>{manual?kw(effectiveCap-total):"—"}</b>
          </div>
        </div>
        {manual&&<UtilizationBar value={total} max={effectiveCap} label="Proposed allocation vs effective cap"/>}
      </Card>
      {['Admin','Operator','Manager'].includes(p.user.role) && <Card className="panel block policy-panel">
        <div className="section-intro"><small>02 / PERSISTENT POLICY</small><h2>Automatic charging · policy engine</h2></div>
        <p>Recalculates proposals every 10 seconds. Shadow mode never sends profiles. Simulator-only automatic dispatch requires explicit admin opt-in.</p>
        {policy.isError ? <p>Policy unavailable.</p> : <p>{policy.data?.enabled ? 'Enabled' : 'Disabled'} · Saved strategy: {policy.data?.strategy || 'fair'} · {policy.data?.dispatchState || 'Shadow'} · Last plan: {clock(policy.data?.plannedAt)}</p>}
        <div className="row">
          <Button variant="legacy" size="native" disabled={!policy.data||policy.isError} onClick={loadSavedPolicy}>Load saved policy</Button>
          {policy.data?.simulationEnabled && p.user.role==='Admin' && <label><Input type="checkbox" checked={automatic} onChange={e=>setAutomatic(e.target.checked)}/> Enable simulator-only automatic dispatch</label>}
          <Button variant="legacy" size="native" disabled={!id || !valid || peakW > (site?.capacity_w || 0)} onClick={async()=>{await p.act('sites/'+id+'/charging-policy',{enabled:true,strategy,peakW,preferences,autoDispatch:automatic && !!policy.data?.simulationEnabled});await policy.refetch()}}>Save and enable policy</Button>
          <Button variant="legacy" size="native" disabled={!policy.data?.enabled} onClick={async()=>{await p.act('sites/'+id+'/charging-policy',{enabled:false,strategy:'fair',peakW:0,preferences:[]});await policy.refetch()}}>Disable</Button>
        </div>
        <Table empty="No policy plan generated yet" cols={['Station','EVSE','Proposed power','On track']} rows={(policy.data?.plan || []).map((v:Row)=>[v.station,v.evse,kw(v.watts),v.onTrack==null?'—':v.onTrack?'Yes':'No'])}/>
        <h3>Session energy targets</h3>
        <div className="energy-target-fields"><label>Active session<select aria-label="Active session for energy target" value={targetSession} onChange={e=>setTargetSession(e.target.value)}><option value="">Select active session</option>{p.live.filter(v=>v.site===id&&!v.ended&&['Charging','Suspended'].includes(v.status)).map(v=><option key={v.station+'/'+v.id} value={JSON.stringify([v.station,v.id])}>{v.station} · {v.id}</option>)}</select></label>
        <label>Target total kWh <Input type="number" min={0.001} value={targetKWh} onChange={e=>setTargetKWh(+e.target.value)}/></label>
        <label>Deadline <Input type="datetime-local" value={targetDeadline} onChange={e=>setTargetDeadline(e.target.value)}/></label></div>
        <Button variant="default" disabled={!targetSession||!targetDeadline||targetKWh<=0} onClick={async()=>{const [station,session]=JSON.parse(targetSession);await p.act('energy-targets',{station,id:session,targetWh:Math.round(targetKWh*1000),deadline:new Date(targetDeadline).toISOString()});await targets.refetch()}}>Save energy target</Button>
        <Table empty="No session energy targets" cols={['Station','Transaction','Remaining kWh','Deadline']} rows={(targets.data||[]).map(v=>[v.station,v.id,num(v.remaining_wh/1000,3),clock(v.deadline)])}/>
      </Card>}
      <Card className="panel">
        <header>
          <h2>Power allocation</h2>
          <span>{units.length} EVSEs</span>
        </header>
        <Table
          cols={['Station', 'EVSE', 'Rated', ...((strategy === 'priority' || strategy === 'deadline') ? [strategy === 'priority' ? 'Priority (0–100)' : 'Deadline (local time)'] : []), 'Proposed', 'Applied', 'Command', 'Live']}
          rows={units.map((v, i) => [
            <b>{v.station}</b>,
            v.evse,
            kw(v.max_w),
            ...(strategy === 'priority' ? [<Input aria-label={`Priority ${hintKey(v)}`} type="number" className="narrow" min={0} max={100} value={preference(v).priority || 0} onChange={(e) => setHints((old) => ({ ...old, [hintKey(v)]: { ...old[hintKey(v)], priority: Math.max(0, Math.min(100, Math.round(+e.target.value))) } }))} />]
              : strategy === 'deadline' ? [<Input aria-label={`Deadline ${hintKey(v)}`} type="datetime-local" value={preference(v).deadline || ''} onChange={(e) => setHints((old) => ({ ...old, [hintKey(v)]: { ...old[hintKey(v)], deadline: e.target.value } }))} />] : []),
            <b>{manual?kw(plan[i]):"—"}</b>,
            v.applied_w == null ? 'Default' : kw(v.applied_w),
            <Badge
              v={cmd.find((c) => c.station === v.station && v.evse === c.evse)?.status || 'Default'}
            />,
            v.online ? kw(v.power_w) : 'Stale',
          ])}
        />
      </Card>
    </>
  )
}
export function Analytics(p: UI) {
  return (
    <>
      <KPIs {...p} />
      <Energy analytics site={p.site} />
      <Card className="panel">
        <header>
          <h2>Site utilization</h2>
        </header>
        <Table
          cols={['Site', 'Stations', 'Online', 'Power demand', 'Capacity', 'Utilization']}
          rows={p.sites
            .filter((s) => !p.site || s.id === p.site)
            .map((s) => [
              s.name,
              s.stations,
              s.connected,
              kw(s.watts),
              kw(s.capacity_w),
              <UtilizationBar value={s.watts} max={s.capacity_w} label="Capacity" compact/>,
            ])}
        />
      </Card>
    </>
  )
}
