import type { LucideIcon } from 'lucide-react'
import { Card } from './ui/card'
import { num } from '../shared'

export function Metric({icon:Icon,label,value,detail}:{icon:LucideIcon;label:string;value:string;detail:string}){
 return <Card className="panel metric"><div className="stathead">{label}<span><Icon size={19}/></span></div><strong>{value}</strong><div className="statbottom">{detail}</div></Card>
}
export function UtilizationBar({value,max,label,compact=false}:{value:number;max:number;label:string;compact?:boolean}){
 const percentage=Number(max)>0?Math.max(0,Number(value||0)/Number(max)*100):0
 return <div className={'utilization '+(compact?'utilization-compact':'')}><div className="pair"><span>{label}</span><b>{num(percentage,1)}%{percentage>100?' · Over limit':''}</b></div><div className="capacity-track" role="meter" aria-label={label} aria-valuemin={0} aria-valuemax={Math.max(100,percentage)} aria-valuenow={percentage}><div className={'capacity-fill '+(percentage>100?'capacity-over':percentage>=80?'capacity-near':'')} style={{width:Math.min(100,percentage)+'%'}}/></div></div>
}
