import * as React from 'react'
import { cn } from '../../lib/utils'
export const Input = React.forwardRef<HTMLInputElement, React.InputHTMLAttributes<HTMLInputElement>>(({className,type,...props},ref)=>
  <input ref={ref} type={type} className={cn(type==='checkbox'||type==='radio'?'accent-emerald-700':'min-w-0 focus-visible:ring-2 focus-visible:ring-emerald-400 disabled:opacity-50',className)} {...props}/>
)
Input.displayName='Input'
