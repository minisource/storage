'use client'

import { useTenantStore } from '@/stores/tenant.store'
import { Button } from '@/components/ui/button'
import {
  DropdownMenu,
  DropdownMenuContent,
  DropdownMenuItem,
  DropdownMenuLabel,
  DropdownMenuSeparator,
  DropdownMenuTrigger,
} from '@/components/ui/dropdown-menu'
import { Building2, ChevronDown } from 'lucide-react'

export function TenantSelector() {
  const { activeTenantId, activeTenantName, tenants, setActiveTenant } = useTenantStore()

  if (tenants.length === 0) {
    return (
      <div className="flex items-center gap-2 text-sm text-muted-foreground">
        <Building2 className="h-4 w-4" />
        <span>No tenant selected</span>
      </div>
    )
  }

  return (
    <DropdownMenu>
      <DropdownMenuTrigger asChild>
        <Button variant="ghost" className="gap-2 h-9">
          <Building2 className="h-4 w-4 shrink-0" />
          <span className="max-w-[140px] truncate text-sm">
            {activeTenantName ?? 'Select Tenant'}
          </span>
          <ChevronDown className="h-4 w-4 shrink-0 opacity-50" />
        </Button>
      </DropdownMenuTrigger>
      <DropdownMenuContent align="start" className="w-56">
        <DropdownMenuLabel>Tenants</DropdownMenuLabel>
        <DropdownMenuSeparator />
        {tenants.map((tenant) => (
          <DropdownMenuItem
            key={tenant.id}
            onSelect={() => setActiveTenant(tenant.id, tenant.name)}
            className={activeTenantId === tenant.id ? 'bg-accent' : ''}
          >
            <Building2 className="mr-2 h-4 w-4" />
            {tenant.name}
          </DropdownMenuItem>
        ))}
      </DropdownMenuContent>
    </DropdownMenu>
  )
}
