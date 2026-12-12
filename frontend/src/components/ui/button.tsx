import * as React from 'react'
import { Slot } from '@radix-ui/react-slot'
import { cva, type VariantProps } from 'class-variance-authority'
import { cn } from '../../lib/utils'

const buttonVariants = cva('inline-flex items-center justify-center gap-2 rounded-md font-medium transition-colors focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-emerald-400 disabled:pointer-events-none disabled:opacity-50', {
  variants: {
    variant: {
      legacy: '',
      default: 'primary bg-primary text-white',
      outline: 'border border-solid border-border bg-white text-foreground',
      ghost: 'border-0 bg-transparent text-foreground',
      destructive: 'border-0 bg-red-700 text-white',
    },
    size: { native: '', default: 'h-9 px-3 text-sm', sm: 'h-8 px-2 text-xs', icon: 'h-9 w-9 p-0' },
  },
  defaultVariants: { variant: 'outline', size: 'default' },
})
export interface ButtonProps extends React.ButtonHTMLAttributes<HTMLButtonElement>, VariantProps<typeof buttonVariants> { asChild?: boolean }
export const Button = React.forwardRef<HTMLButtonElement, ButtonProps>(({className,variant,size,asChild=false,...props},ref)=>{
  const Comp=asChild?Slot:'button'
  return <Comp ref={ref} className={cn(buttonVariants({variant,size,className}))} {...props}/>
})
Button.displayName='Button'
