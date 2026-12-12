import * as React from 'react'
import { cn } from '../../lib/utils'
export const Card = React.forwardRef<HTMLElement,React.HTMLAttributes<HTMLElement>>(({className,...props},ref)=>
  <section ref={ref} className={cn('rounded-lg border border-solid border-border bg-card text-foreground shadow-sm',className)} {...props}/>
)
Card.displayName='Card'
