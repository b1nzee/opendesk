import { useEffect, useRef, type ReactNode } from "react";

interface AuthLayoutProps {
  title: string;
  description?: string;
  children: ReactNode;
  footer?: ReactNode;
}

export function AuthLayout({
  title,
  description,
  children,
  footer,
}: AuthLayoutProps) {
  const headingRef = useRef<HTMLHeadingElement>(null);

  useEffect(() => {
    headingRef.current?.focus();
  }, [title]);

  return (
    <main className="flex min-h-dvh items-center justify-center bg-background px-4 py-8 sm:py-12">
      <div className="w-full min-w-0 max-w-[420px] space-y-6">
        <div className="text-center">
          <span className="text-2xl font-bold tracking-tight text-foreground">
            Open<span className="text-primary">Desk</span>
          </span>
        </div>

        <section
          aria-labelledby="auth-title"
          className="min-w-0 space-y-6 rounded-xl border border-border bg-card p-5 text-card-foreground shadow-sm sm:p-8"
        >
          <header className="space-y-2">
            <h1
              ref={headingRef}
              id="auth-title"
              tabIndex={-1}
              className="text-2xl font-semibold tracking-tight focus:outline-none"
            >
              {title}
            </h1>

            {description && (
              <p className="text-sm leading-relaxed text-muted-foreground">
                {description}
              </p>
            )}
          </header>

          {children}

          {footer && (
            <footer className="border-t border-border pt-5 text-center text-sm text-muted-foreground">
              {footer}
            </footer>
          )}
        </section>
      </div>
    </main>
  );
}
