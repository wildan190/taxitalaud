/**
 * Middleware `guest`: halaman tamu (mis. `/login`).
 * Admin yang sudah login dialihkan ke dashboard.
 */
export default defineNuxtRouteMiddleware(() => {
  const auth = useAuth()

  const redirect = resolveGuardRedirect({
    isAuthenticated: auth.isAuthenticated.value,
    isAdmin: auth.isAdmin.value,
    guestOnly: true
  })

  if (redirect) {
    return navigateTo(redirect)
  }
})
