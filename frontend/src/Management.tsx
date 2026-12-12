import { Input } from './components/ui/input'
import { Card } from './components/ui/card'
import { Button } from './components/ui/button'
import { useState, FormEvent } from 'react'
import { Plus, ChevronRight, Play } from 'lucide-react'
import { UI, Row, Modal, clock, label, Select, useData, Table, Badge, Filter, Export } from './shared'
export function Incidents(p: UI) {
  const [f, set] = useState('Active')
  const data = p.inc.filter(
    (v) => f === 'All' || (f === 'Active' ? v.status !== 'Resolved' : v.status === f),
  )
  return (
    <Card className="panel">
      <header>
        <Select
          value={f}
          set={set}
          items={['Active', 'Open', 'Acknowledged', 'Investigating', 'Resolved', 'All']}
        />
        <Export rows={data} name="incidents" />
      </header>
      <Table
        cols={['Incident', 'Station', 'EVSE', 'Updated', 'Count', 'Status', '']}
        rows={data.map((v) => [
          <b>{label(v.kind)}</b>,
          v.station,
          v.evse || '—',
          clock(v.updated),
          v.hits,
          <Badge v={v.status} />,
          <ChevronRight />,
        ])}
        onRow={(i) => p.open('incident', data[i])}
      />
    </Card>
  )
}
export function Explorer(p: UI & { mode: string }) {
  const [q, set] = useState(''),
    [type, setType] = useState('events'),
    [action, filter] = useState('')
  const k = p.mode === 'events' ? type : p.mode
  const { data = [] } = useData(k + '?site=' + p.site + '&action=' + action)
  const rows = data.filter((v) => JSON.stringify(v).toLowerCase().includes(q.toLowerCase()))
  if (k === 'members')
    return (
      <Card className="panel">
        <header>
          <h2>Organization members</h2>
          <Button variant="legacy" size="native" onClick={() => p.open('member')}>
            <Plus /> Add member
          </Button>
        </header>
        <Table
          cols={['Name', 'Email', 'Role', 'Scope']}
          rows={data.map((v) => [<b>{v.name}</b>, v.email, v.role, v.site || 'All sites'])}
        />
      </Card>
    )
  const audit = k === 'audit-logs'
  const commands = k === 'commands'
  return (
    <Card className="panel">
      <header className="toolbar">
        <Filter q={q} set={set} placeholder={audit ? 'Search actions' : 'Search latest messages'} />
        {!audit && (
          <>
            <Select
              value={type}
              set={(v) => {
                setType(v)
                filter('')
              }}
              items={[
                ['events', 'OCPP inbound'],
                ['commands', 'Remote commands'],
              ]}
            />
            {!commands && (
              <Select
                value={action}
                set={filter}
                items={[
                  ['', 'All actions'],
                  'BootNotification',
                  'Heartbeat',
                  'StatusNotification',
                  'TransactionEvent',
                  'MeterValues',
                  'Authorize',
                  'NotifyEvent',
                ]}
              />
            )}
          </>
        )}
        <Export name={k} rows={rows} />
      </header>
      <Table
        cols={
          audit
            ? ['Time', 'Operator', 'Action', 'Target', 'Site']
            : ['Time', 'Station', 'Action', commands ? 'Status' : 'Correlation ID', '']
        }
        rows={rows.map((v) =>
          audit
            ? [clock(v.at), v.actor, <b>{v.action}</b>, v.target, v.site || '—']
            : [
                clock(v.at || v.created, false),
                v.station,
                <b>{v.action}</b>,
                commands ? <Badge v={v.status} /> : <code>{v.correlation.slice(0, 16)}…</code>,
                <ChevronRight />,
              ],
        )}
        onRow={(i) => p.open('json', rows[i])}
      />
    </Card>
  )
}
const scenarios = [
  ['disconnect', 'Network outage', 'Disconnect for 30 seconds while local meters keep running.'],
  ['reconnect', 'Reconnect', 'Reconnect early and replay unacknowledged events.'],
  [
    'duplicate',
    'Duplicate event',
    'Replay the latest transaction with a fresh call ID. Requires prior activity.',
  ],
  ['delay', 'Out-of-order delivery', 'Send two updates in reversed sequence on an active port.'],
  ['meter-reset', 'Meter reset', 'Reset an active meter to zero. This transaction will need review.'],
  [
    'fault',
    'Toggle connector fault',
    'Switch the first active connector or port 1 between normal and faulted.',
  ],
  ['reject-profile', 'Reject next profile', 'Reject the next limit sent from Smart charging.'],
  ['peak', 'Peak demand', 'Start a session on each available EVSE.'],
]
export function Lab(p: UI) {
  const [target,set]=useState(''),[a,setA]=useState('disconnect'),[percent,change]=useState(30)
  const [busy,setBusy]=useState(false)
  const [log,setLog]=useState<{time:string;scenario:string;queued:number}[]>([])
  const online=p.devices.filter(d=>d.online).length
  const selected=scenarios.find(s=>s[0]===a)
  const run=async()=>{
    if(busy||!p.devices.length)return
    setBusy(true)
    try{
      const result=await p.act('simulation',{station:target,action:a,percent})
      if(result)setLog(old=>[{time:new Date().toISOString(),scenario:selected?.[1]||a,queued:result.queued},...old].slice(0,20))
    }finally{setBusy(false)}
  }
  return <>
    <Card className="lab panel"><div><small>VOLTMESH SIMULATION LAB</small><h2>Virtual charging network</h2><p>{online} of {p.devices.length} stations online · OCPP 2.0.1 subset</p><Button onClick={()=>p.go('events')}>Inspect events <ChevronRight/></Button></div></Card>
    <Card className="panel block"><div className="section-intro"><small>01 / SELECT SCENARIO</small><h2>Run a scenario</h2><p>Inject a controlled fault or workload into virtual devices.</p></div>
      <div className="scenario-grid">{scenarios.map(s=><button type="button" className="scenario-option" key={s[0]} aria-pressed={a===s[0]} onClick={()=>setA(s[0])}><b>{s[1]}</b><span>{s[2]}</span></button>)}</div>
      <div className="section-intro"><small>02 / TARGET & EXECUTE</small><h2>Choose target</h2></div>
      <label>Target<Select value={target} set={set} items={[['','Fleet percentage'],...p.devices.map(d=>[d.id,d.id+' · '+d.site_name])]}/></label>
      {!target&&<label className="scenario-range">First {percent}% of fleet, ordered by station ID<Input aria-label="Fleet percentage" type="range" min="1" max="100" value={percent} onChange={e=>change(+e.target.value)}/></label>}
      <div className="scenario-summary"><b>{selected?.[1]}</b><p>{selected?.[2]}</p><small>{target?'Target station: '+target:'Target: '+percent+'% of fleet'} · Virtual devices only</small></div>
      <Button variant="default" disabled={busy||!p.devices.length} onClick={run}><Play/>{busy?'Submitting…':'Run scenario'}</Button>
    </Card>
    <Card className="panel"><header><div><h2>Scenario history</h2><p>Requests acknowledged by the simulator API in this browser session.</p></div><Button disabled={!log.length} onClick={()=>setLog([])}>Clear history</Button></header><Table cols={['Time · WIB','Scenario','Queued devices']} rows={log.map(v=>[clock(v.time,false),v.scenario,v.queued])} empty="No scenarios submitted in this session"/></Card>
  </>
}
export function Dialog(p: UI & { kind: string; data: Row; close: () => void }) {
  const { kind, data: v, close } = p
  const [id, select] = useState(
    v.id || p.devices.find((d) => d.units.some((u) => u.status === 'Available'))?.id || '',
  )
  const [q, search] = useState('')
  const [busy, set] = useState(false)
  const { data: actions = [] } = useData('incidents/' + v.id + '/actions', kind === 'incident')
  const station = p.devices.find((d) => d.id === id)
  const title: Row = {
    json: 'Record details',
    incident: label(v.kind),
    reserve: 'New reservation',
    site: 'Add charging site',
    station: 'Provision station',
    member: 'Add member',
    find: 'Find a station',
    credential: 'Station credential',
  }
  async function submit(e: FormEvent<HTMLFormElement>) {
    e.preventDefault()
    set(true)
    const body: Row = Object.fromEntries(new FormData(e.currentTarget))
    for (const k of ['evse', 'minutes', 'tariff', 'capacityW', 'maxW'])
      if (k in body) body[k] = Number(body[k])
    if (body.starts) body.starts = new Date(body.starts + ':00+07:00').toISOString()
    else delete body.starts
    const path: Row = {
      reserve: 'reservations',
      incident: 'incidents/' + v.id,
      site: 'sites',
      station: 'stations',
      member: 'members',
    }
    const res = await p.act(path[kind], body, kind === 'incident' ? 'PATCH' : 'POST')
    set(false)
    if (res) {
      if (res.credential) p.open('credential', res)
      else close()
    }
  }
  const field = (name: string, label: string, type = 'text', def?: string | number) => (
    <label>
      {label}
      <Input
        required
        name={name}
        type={type}
        min={1}
        minLength={type === 'password' ? 10 : undefined}
        defaultValue={def}
      />
    </label>
  )
  const site = (
    <label>
      Site
      <select name="site">
        {kind === 'member' && <option value="">All sites</option>}
        {p.sites.map((x) => (
          <option key={x.id} value={x.id}>
            {x.name}
          </option>
        ))}
      </select>
    </label>
  )
  return (
    <Modal title={title[kind]} close={close}>
      {kind === 'json' || kind === 'credential' ? (
        <>
          {kind === 'credential' && (
            <p>Copy this password now. The station ID is the Basic Auth username.</p>
          )}
          <pre>{JSON.stringify(v, null, 2)}</pre>
        </>
      ) : kind === 'find' ? (
        <>
          <Input
            autoFocus
            placeholder="Search by station ID, site or city"
            value={q}
            onChange={(e) => search(e.target.value)}
          />
          {p.devices
            .filter((d) =>
              (d.id + ' ' + d.site_name + ' ' + d.city).toLowerCase().includes(q.toLowerCase()),
            )
            .slice(0, 10)
            .map((d) => (
              <Button variant="legacy" size="native"
                key={d.id}
                className="lookup"
                onClick={() => {
                  close()
                  p.go('station/' + d.id)
                }}
              >
                <b>{d.id}</b> {d.site_name}
                <ChevronRight />
              </Button>
            ))}
        </>
      ) : (
        <form onSubmit={submit}>
          {kind === 'reserve' && (
            <>
              <label>
                Station
                <select name="station" value={id} onChange={(e) => select(e.target.value)}>
                  {p.devices.map((d) => (
                    <option key={d.id} value={d.id}>
                      {d.id} · {d.site_name}
                    </option>
                  ))}
                </select>
              </label>
              <label>
                Charging port
                <select
                  key={id}
                  name="evse"
                  defaultValue={v.ev || station?.units.find((x) => x.status === 'Available')?.evse}
                >
                  {station?.units.map((x) => (
                    <option key={x.evse} value={x.evse}>
                      EVSE {x.evse} · {x.kind} · {x.status}
                    </option>
                  ))}
                </select>
              </label>
              <label>
                Start time (WIB) · leave blank for now
                <Input type="datetime-local" name="starts" />
              </label>
              {field('minutes', 'Duration in minutes', 'number', 30)}
              <small>Scheduled bookings are sent to the station at the start time.</small>
            </>
          )}
          {kind === 'incident' && (
            <>
              <p>
                {v.station} · {v.detail}
              </p>
              {actions.map((a) => (
                <div className="hint" key={a.id}>
                  <b>{a.status}</b> · {a.actor} · {clock(a.at)}
                  <br />
                  {a.note}
                </div>
              ))}
              <label>
                Next status
                <select name="status">
                  <option>Acknowledged</option>
                  <option>Investigating</option>
                  <option>Resolved</option>
                </select>
              </label>
              {field('note', 'Investigation note')}
            </>
          )}
          {kind === 'site' && (
            <>
              {field('site', 'Site ID · uppercase')}
              {field('name', 'Site name')}
              {field('city', 'City')}
              {field('capacityW', 'Capacity (W)', 'number', 100000)}
              {field('tariff', 'Simulated tariff (Rp/kWh)', 'number', 2500)}
            </>
          )}
          {kind === 'station' && (
            <>
              {site}
              {field('station', 'Station ID · uppercase')}
              {field('serial', 'Serial number')}
              {field('vendor', 'Vendor')}
              {field('model', 'Model')}
              {field('maxW', 'EVSE 1 · CCS2 rating (W)', 'number', 60000)}
              <small>
                Register an external virtual device. Connect it with the one-time credential after
                provisioning.
              </small>
            </>
          )}
          {kind === 'member' && (
            <>
              {field('name', 'Full name')}
              {field('email', 'Email', 'email')}
              {field('password', 'Password · at least 10 characters', 'password')}
              <label>
                Role
                <select name="role">
                  {['Operator', 'Manager', 'Technician', 'Finance', 'Driver'].map((s) => (
                    <option key={s}>{s}</option>
                  ))}
                </select>
              </label>
              {site}
              <small>Managers require a site.</small>
            </>
          )}
          <Button variant="legacy" size="native" disabled={busy} className="primary">
            {busy ? 'Submitting…' : kind === 'reserve' ? 'Request reservation' : 'Save changes'}
          </Button>
        </form>
      )}
    </Modal>
  )
}
