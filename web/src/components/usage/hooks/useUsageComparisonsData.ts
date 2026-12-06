import { useCallback, useEffect, useMemo, useRef, useState } from 'react'
import { ApiError, fetchUsageOverviewComparisons, isUsageRangeBoundsConflict } from '@/lib/api'
import type { UsageCustomRangeUnit, UsageOverviewComparisons, UsageTimeRange } from '@/lib/types'
import { buildUsageStatsQueryKey } from '@/stores'
import { buildUsageRangeQuery } from '@/utils/usage/rangeQuery'

export interface UseUsageComparisonsDataOptions {
  onAuthRequired?: () => void
  onRangeBoundsConflict?: (error: unknown) => boolean
  enabled?: boolean
  keyViewer?: boolean
  apiKeyId?: string
  range?: UsageTimeRange
  customUnit?: UsageCustomRangeUnit
  customStart?: string
  customEnd?: string
}

interface LoadComparisonsOptions {
  skipIfInFlight?: boolean
}

export function useUsageComparisonsData(options: UseUsageComparisonsDataOptions = {}) {
  const { onAuthRequired, onRangeBoundsConflict, enabled = true, keyViewer = false, apiKeyId, range = 'today', customUnit, customStart, customEnd } = options
  const [loaded, setLoaded] = useState<{ scope: string; data: UsageOverviewComparisons } | null>(null)
  const [loading, setLoading] = useState(false)
  const [failure, setFailure] = useState<{ scope: string; message: string } | null>(null)
  const requestSequence = useRef(0)
  const activeController = useRef<AbortController | null>(null)
  const rangeQuery = useMemo(() => buildUsageRangeQuery({ range, customUnit, customStart, customEnd }), [customEnd, customStart, customUnit, range])

  const scope = enabled && rangeQuery.valid ? (keyViewer ? 'viewer/' : 'admin/') + buildUsageStatsQueryKey(rangeQuery, apiKeyId) : null

  const loadComparisons = useCallback(async (options: LoadComparisonsOptions = {}) => {
    if (!scope) return
    if (options.skipIfInFlight && activeController.current) return
    const sequence = ++requestSequence.current
    activeController.current?.abort()
    const controller = new AbortController()
    activeController.current = controller
    setLoading(true)
    setFailure(null)
    try {
      const nextComparisons = await fetchUsageOverviewComparisons(rangeQuery, { apiKeyId, keyViewer, signal: controller.signal })
      if (sequence === requestSequence.current) setLoaded({ scope, data: nextComparisons })
    } catch (nextError) {
      if (controller.signal.aborted || sequence !== requestSequence.current) return
      if (isUsageRangeBoundsConflict(nextError) && onRangeBoundsConflict?.(nextError)) return
      if (nextError instanceof ApiError && nextError.status === 401) {
        setLoaded(null)
        onAuthRequired?.()
      }
      setFailure({ scope, message: nextError instanceof Error ? nextError.message : 'USAGE_COMPARISONS_LOAD_FAILED' })
    } finally {
      if (sequence === requestSequence.current) setLoading(false)
      if (sequence === requestSequence.current) activeController.current = null
    }
  }, [apiKeyId, keyViewer, onAuthRequired, onRangeBoundsConflict, rangeQuery, scope])

  useEffect(() => {
    if (!enabled || !rangeQuery.valid) return
    void loadComparisons()
    return () => {
      requestSequence.current += 1
      activeController.current?.abort()
      activeController.current = null
    }
  }, [enabled, loadComparisons, rangeQuery.valid])

  return { comparisons: loaded && loaded.scope === scope ? loaded.data : null, loading, error: failure && failure.scope === scope ? failure.message : '', loadComparisons }
}
