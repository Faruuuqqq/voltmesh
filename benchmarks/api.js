import http from 'k6/http'
import {check, sleep} from 'k6'
export const options={vus:Number(__ENV.VUS||10),duration:__ENV.DURATION||'5m',thresholds:{http_req_failed:['rate<0.01'],http_req_duration:['p(95)<300']}}
const base=(__ENV.BASE_URL||'http://127.0.0.1:8080')+'/api/v1'
export function setup(){
 const res=http.post(base+'/auth/login',JSON.stringify({email:'operator@chargegrid.local',password:__ENV.DEMO_PASSWORD||'ChargeGrid-Demo!'}),{headers:{'Content-Type':'application/json'}})
 if(res.status!==200) throw new Error('Login failed')
 return res.json('token')
}
export default function(token){
 const paths=['sites','stations/CS-JKT-001','sessions?live=1','analytics','incidents']
 const p=paths[__ITER%paths.length]
 const r=http.get(base+'/'+p,{headers:{Authorization:'Bearer '+token},tags:{name:p}})
 check(r,{'HTTP 200':x=>x.status===200})
 sleep(0.8)
}
