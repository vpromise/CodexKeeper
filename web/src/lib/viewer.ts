declare global {
  interface Window {
    __KEEPER_VIEWER__?: boolean
  }
}

// Presentation hint from the dedicated viewer index. Authorization is enforced
// independently on the read-only listener, including for direct API calls.
export const isViewer = typeof window !== 'undefined' && window.__KEEPER_VIEWER__ === true
