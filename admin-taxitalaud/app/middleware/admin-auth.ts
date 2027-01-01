/**
 * Middleware `admin-auth`: hanya mengizinkan admin yang sudah login.
 * Pengguna lain dialihkan ke halaman login.
 */
export default defineNuxtRouteMiddleware(() => {
  const auth = useAuth()

  const redirect = resolveGuardRedirect({
    isAuthenticated: auth.isAuthenticated.value,
    isAdmin: auth.isAdmin.value
  })

  if (redirect) {
    return navigateTo(redirect)
  }
})
