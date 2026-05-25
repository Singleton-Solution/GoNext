/**
 * Next.js configuration for @gonext/admin.
 *
 * Decisions:
 *  - `output: 'standalone'` produces a self-contained `.next/standalone/server.js`
 *    that the Dockerfile (apps/admin/Dockerfile) detects and runs directly.
 *    Without this, the Dockerfile's CMD fallback chain falls through to the
 *    placeholder echo.
 *  - `experimental.typedRoutes: true` gives us compile-time-checked `<Link href>`
 *    values across the App Router — catches typos before they reach users.
 *  - `headers()` returns a small baseline of safe defaults. The canonical
 *    security-headers stack is applied server-side via the reverse proxy in
 *    production (see docs/13-security-baseline.md); these are belt-and-braces
 *    so a direct hit on the Next.js server is not naked.
 */
import type { NextConfig } from 'next';

const nextConfig: NextConfig = {
  output: 'standalone',
  reactStrictMode: true,
  // typedRoutes moved out of `experimental` in Next.js 15; opt in at the
  // top level so `<Link href>` values are checked at build time.
  typedRoutes: true,
  // Proxy /api/* to the API service so the browser sees same-origin and
  // sidesteps CORS entirely. Server-side fetches inside admin can still
  // use GONEXT_API_URL directly. In Docker compose this resolves to the
  // internal hostname `api:8080`; on a host-only deploy it stays at the
  // local default. Both env names are honored so a .env without
  // GONEXT_API_URL still works.
  async rewrites() {
    // `??` keeps empty strings (we deliberately set NEXT_PUBLIC_API_URL=""
    // so the api-client uses relative URLs), so use a small helper that
    // treats empty as missing.
    const pick = (v?: string) => (v && v.length > 0 ? v : undefined);
    const apiBase =
      pick(process.env.GONEXT_API_URL) ??
      pick(process.env.NEXT_PUBLIC_API_URL) ??
      'http://localhost:8080';
    // `beforeFiles` makes the rewrite fire BEFORE Next.js's own
    // file-system routing decides "no app route matches → 404". The
    // default (`afterFiles`) skips rewrites for paths Next handled,
    // which includes its own 404 fall-through. We need the proxy to
    // intercept /api/* before Next ever considers it.
    return {
      beforeFiles: [
        {
          source: '/api/:path*',
          destination: `${apiBase}/api/:path*`,
        },
      ],
      afterFiles: [],
      fallback: [],
    };
  },
  async headers() {
    return [
      {
        // Apply to every route. The proxy in front of admin overrides these
        // in production with the policy from docs/13-security-baseline.md.
        source: '/:path*',
        headers: [
          { key: 'X-Content-Type-Options', value: 'nosniff' },
          { key: 'X-Frame-Options', value: 'DENY' },
          { key: 'Referrer-Policy', value: 'strict-origin-when-cross-origin' },
          {
            key: 'Permissions-Policy',
            value: 'camera=(), microphone=(), geolocation=()',
          },
        ],
      },
    ];
  },
};

export default nextConfig;
