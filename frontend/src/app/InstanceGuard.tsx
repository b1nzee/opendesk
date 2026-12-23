import {
  Navigate,
  Outlet,
  useLocation,
  Link,
  matchPath,
} from "react-router";

import { useInstanceStatus } from "@/hooks/useInstanceStatus";
import { Button } from "@/components/ui/button";
import { AuthLayout } from "@/components/auth/AuthLayout";

export function InstanceGuard() {
  const location = useLocation();

  const {
    data,
    isPending,
    isError,
    isFetching,
    refetch,
  } = useInstanceStatus();

  const isSetupPage = Boolean(
    matchPath("/setup", location.pathname),
  );

  const isRegistrationPage = Boolean(
    matchPath("/register", location.pathname),
  );

  const isHomePage = location.pathname === "/";

  if (isPending) {
    return (
      <main className="flex min-h-dvh items-center justify-center bg-background px-4 py-8">
        <div
          role="status"
          className="w-full max-w-[420px] space-y-4 text-center"
        >
          <div
            aria-hidden="true"
            className="mx-auto size-8 animate-spin rounded-full border-2 border-muted border-t-primary motion-reduce:animate-none"
          />

          <p className="text-sm text-muted-foreground">
            Checking OpenDesk instance status...
          </p>
        </div>
      </main>
    );
  }

  if (isError || !data) {
    return (
      <AuthLayout title="Unable to connect">
        <p
          role="alert"
          className="text-sm leading-relaxed text-muted-foreground"
        >
          OpenDesk could not retrieve the instance status.
          Check your connection and try again.
        </p>

        <Button
          type="button"
          className="min-h-11 w-full"
          disabled={isFetching}
          onClick={() => void refetch()}
        >
          {isFetching ? "Trying again..." : "Try again"}
        </Button>
      </AuthLayout>
    );
  }

  if (!data.installed) {
    if (!isSetupPage) {
      return <Navigate to="/setup" replace />;
    }

    return <Outlet />;
  }

  if (isSetupPage) {
    return (
      <Navigate
        to="/login"
        replace
        state={{ installationConfirmed: true }}
      />
    );
  }

  if (isHomePage) {
    return <Navigate to="/login" replace />;
  }

  if (isRegistrationPage && !data.registration_enabled) {
    return (
      <AuthLayout
        title="Registration unavailable"
        description="Public registration is currently disabled. Contact your OpenDesk administrator if you require an account."
      >
        <Link
          to="/login"
          className="flex min-h-11 w-full items-center justify-center rounded-md bg-primary px-4 py-2 text-sm font-medium text-primary-foreground transition-colors hover:bg-primary/90 focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring focus-visible:ring-offset-2"
        >
          Return to sign in
        </Link>
      </AuthLayout>
    );
  }

  return <Outlet />;
}
