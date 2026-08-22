import { QueryClient } from '@tanstack/react-query'

let queryClientInstance: QueryClient | null = null

export function setQueryClient(client: QueryClient) {
  queryClientInstance = client
}

export function getQueryClient(): QueryClient | null {
  return queryClientInstance
}
