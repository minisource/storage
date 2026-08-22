'use client'

import { useEffect, useState } from 'react'
import { QueryClient, QueryClientProvider } from '@tanstack/react-query'
import { ReactQueryDevtools } from '@tanstack/react-query-devtools'
import { Toaster } from 'sonner'
import { LanguageProvider, useLanguage } from '@/shared/i18n/LanguageProvider'
import { setQueryClient } from '@/lib/query-client'
import {
  setTokenGetter,
  setTenantIdGetter,
  setLanguageGetter,
} from '@/lib/api-client'
import { useAuthStore } from '@/stores/auth.store'
import { useTenantStore } from '@/stores/tenant.store'
import { useFetchUserProfile } from '@/hooks/use-fetch-user-profile'

function ApiClientBootstrap({ children }: { children: React.ReactNode }) {
  const { lang } = useLanguage()

  useEffect(() => {
    setTokenGetter(() => useAuthStore.getState().accessToken)
    setTenantIdGetter(() => useTenantStore.getState().activeTenantId)
  }, [])

  useEffect(() => {
    setLanguageGetter(() => lang)
  }, [lang])

  useFetchUserProfile()

  return <>{children}</>
}

export function Providers({ children }: { children: React.ReactNode }) {
  const [queryClient] = useState(
    () =>
      new QueryClient({
        defaultOptions: {
          queries: {
            staleTime: 1000 * 60,
            gcTime: 1000 * 60 * 5,
            retry: 1,
            refetchOnWindowFocus: false,
          },
          mutations: {
            retry: 0,
          },
        },
      })
  )

  useEffect(() => {
    setQueryClient(queryClient)
  }, [queryClient])

  return (
    <QueryClientProvider client={queryClient}>
      <LanguageProvider>
        <ApiClientBootstrap>
          {children}
          <Toaster position="top-right" richColors />
        </ApiClientBootstrap>
        {process.env.NODE_ENV === 'development' && (
          <ReactQueryDevtools initialIsOpen={false} />
        )}
      </LanguageProvider>
    </QueryClientProvider>
  )
}
