declare global {
  interface Window {
    __KEEPER_VIEWER__?: boolean
    __KEEPER_UNIFIED__?: boolean
  }
}

// Presentation hints only. The server authorizes each API request.
export const isViewer = typeof window !== 'undefined' && window.__KEEPER_VIEWER__ === true

export const isUnified = typeof window !== 'undefined' && window.__KEEPER_UNIFIED__ === true
