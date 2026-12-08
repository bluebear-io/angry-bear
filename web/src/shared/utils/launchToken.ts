const TOKEN_PARAM = 'token'

// Reads the per-launch token from the URL and removes it from the visible
// address so it is not copied, bookmarked or leaked through the Referer header.
export const consumeLaunchToken = (): string | null => {
  const url = new URL(window.location.href)
  const token = url.searchParams.get(TOKEN_PARAM)
  if (token === null) return null
  url.searchParams.delete(TOKEN_PARAM)
  window.history.replaceState(window.history.state, '', url)
  return token
}
