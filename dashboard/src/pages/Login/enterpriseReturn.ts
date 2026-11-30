/** The Enterprise authorization endpoint is served by moss-server outside the SPA. */
export function enterpriseReturn(path: string | null): string | null {
  return path?.startsWith("/enterprise-oauth/authorize?") ? path : null;
}
