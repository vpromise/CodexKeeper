declare global {
  interface Window {
    __KEEPER_VIEWER__?: string[]
  }
}

// Presentation hint from the dedicated viewer index. Authorization is enforced
// independently on the read-only listener, including for direct API calls.
export const isViewer = typeof window !== 'undefined' && Array.isArray(window.__KEEPER_VIEWER__)
export const viewerSites = isViewer ? window.__KEEPER_VIEWER__ ?? [] : []
