'use client';

/**
 * /login — sign-in form for GoNext admin.
 *
 * Live: POSTs to /api/v1/auth/login through the Next.js rewrite proxy
 * (so the browser sees same-origin and avoids CORS). On 200 the API
 * mints a session cookie via Set-Cookie and we router.push() to either
 * the `next` query param (when the auth-gate middleware kicked the
 * visitor here) or `/` as the default landing.
 *
 * Visual treatment follows docs/design/ui_kits/onboarding/index.html:
 * cream paper background with soft off-canvas emerald + lavender
 * radial glows, a centered paper-2 card holding the form, an Archivo
 * display headline with the brand's italic-accent rule (`Sign <em>in</em>`),
 * Geist body copy, shadcn primitives for the form controls.
 */
import { Suspense, useState, type FormEvent, type ReactElement } from 'react';
import { useRouter, useSearchParams } from 'next/navigation';

import { Button } from '@/components/ui/button';
import { Card, CardContent } from '@/components/ui/card';
import { Headline } from '@/components/ui/headline';
import { Input } from '@/components/ui/input';
import { Label } from '@/components/ui/label';

export default function LoginPage(): ReactElement {
  // Wrap the inner client tree in Suspense so Next.js can prerender
  // the shell while useSearchParams resolves on the client.
  return (
    <Suspense fallback={null}>
      <LoginPageInner />
    </Suspense>
  );
}

function LoginPageInner(): ReactElement {
  const router = useRouter();
  const search = useSearchParams();
  const next = search.get('next') || '/';

  const [email, setEmail] = useState('');
  const [password, setPassword] = useState('');
  const [error, setError] = useState<string | null>(null);
  const [submitting, setSubmitting] = useState(false);

  async function onSubmit(event: FormEvent<HTMLFormElement>) {
    event.preventDefault();
    setError(null);
    setSubmitting(true);
    try {
      const res = await fetch('/api/v1/auth/login', {
        method: 'POST',
        credentials: 'include',
        headers: { 'Content-Type': 'application/json', Accept: 'application/json' },
        body: JSON.stringify({ email, password }),
      });
      if (res.ok) {
        router.push(next);
        router.refresh();
        return;
      }
      if (res.status === 401) {
        setError('Email or password is incorrect.');
      } else if (res.status === 423 || res.status === 429) {
        setError('Too many attempts. Please wait a moment and try again.');
      } else {
        const body = (await res.json().catch(() => ({}))) as { error?: string };
        setError(body.error ?? `Sign-in failed (${res.status}).`);
      }
    } catch {
      setError('Could not reach the server. Check your connection and try again.');
    } finally {
      setSubmitting(false);
    }
  }

  return (
    <section
      className="login-card relative mx-auto w-full max-w-[420px]"
    >
      <div
        aria-hidden="true"
        className="pointer-events-none fixed -top-[20%] -right-[15%] -z-10 h-[600px] w-[600px] rounded-pill"
        style={{
          background:
            'radial-gradient(circle, rgba(16, 185, 129, 0.10) 0%, transparent 60%)',
        }}
      />
      <div
        aria-hidden="true"
        className="pointer-events-none fixed -bottom-[20%] -left-[15%] -z-10 h-[600px] w-[600px] rounded-pill"
        style={{
          background:
            'radial-gradient(circle, rgba(167, 139, 250, 0.08) 0%, transparent 60%)',
        }}
      />

      <Card className="overflow-hidden bg-paper-2 shadow-md rounded-xl border-border">
        <CardContent className="px-7 py-8">
          <div className="mb-6 flex flex-col gap-3 text-left">
            <span
              className="font-sans text-xs font-medium uppercase tracking-[0.12em] text-emerald-deep"
            >
              GoNext admin
            </span>
            <Headline as="h1" size="sub">
              Sign <em>in</em>.
            </Headline>
            <p className="font-sans text-sm text-fg-muted">
              Use your GoNext admin credentials to continue.
            </p>
          </div>

          {error && (
            <div
              role="alert"
              className="mb-4 rounded-md border border-danger/30 bg-danger/10 px-3 py-2 font-sans text-sm text-danger"
            >
              {error}
            </div>
          )}

          <form onSubmit={onSubmit} noValidate className="flex flex-col gap-4">
            <div className="flex flex-col gap-[6px]">
              <Label htmlFor="email">Email</Label>
              <Input
                id="email"
                name="email"
                type="email"
                autoComplete="username"
                placeholder="you@example.com"
                value={email}
                onChange={(e) => setEmail(e.target.value)}
                required
                disabled={submitting}
              />
            </div>
            <div className="flex flex-col gap-[6px]">
              <Label htmlFor="password">Password</Label>
              <Input
                id="password"
                name="password"
                type="password"
                autoComplete="current-password"
                placeholder="••••••••"
                value={password}
                onChange={(e) => setPassword(e.target.value)}
                required
                disabled={submitting}
              />
            </div>
            <Button
              type="submit"
              variant="emerald"
              size="lg"
              className="mt-2"
              disabled={submitting}
            >
              {submitting ? 'Signing in…' : 'Sign in'}
            </Button>
          </form>

          <div className="mt-6 border-t border-border pt-4 text-center font-sans text-xs text-fg-subtle">
            Trouble signing in?{' '}
            <a className="text-emerald-deep" href="/forgot-password">
              Reset your password
            </a>
            .
          </div>
        </CardContent>
      </Card>
    </section>
  );
}
