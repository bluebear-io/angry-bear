const TOKEN_PARAM = 'token'
const STORAGE_KEY = 'angry-bear-token'

// Reads the per-launch token from the URL and removes it from the visible
// address so it is not copied, bookmarked or leaked through the Referer header.
// The token is kept in sessionStorage so a reload, whose URL no longer has it,
// still authenticates; a token in the URL always wins.
export const consumeLaunchToken = (): string | null => {
  const url = new URL(window.location.href)
  const token = url.searchParams.get(TOKEN_PARAM)
  if (token === null) return window.sessionStorage.getItem(STORAGE_KEY)
  window.sessionStorage.setItem(STORAGE_KEY, token)
  url.searchParams.delete(TOKEN_PARAM)
  window.history.replaceState(window.history.state, '', url)
  return token
}
