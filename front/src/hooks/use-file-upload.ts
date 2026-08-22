'use client'

import { useMutation, useQueryClient } from '@tanstack/react-query'
import { useState } from 'react'
import { filesApi } from '@/api/services/files'
import { QUERY_KEYS } from '@/config/constants'
import type { UploadFileRequest } from '@/types/storage'

export function useFileUpload() {
  const queryClient = useQueryClient()
  const [uploadProgress, setUploadProgress] = useState(0)

  const mutation = useMutation({
    mutationFn: (input: UploadFileRequest) =>
      filesApi.upload(input, (percent) => setUploadProgress(percent)),
    onSuccess: () => {
      setUploadProgress(0)
      // Invalidate file list queries to show the new file
      queryClient.invalidateQueries({ queryKey: QUERY_KEYS.storage.files.all })
    },
    onError: () => {
      setUploadProgress(0)
    },
  })

  return { ...mutation, uploadProgress }
}
