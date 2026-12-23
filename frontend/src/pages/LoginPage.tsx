import { Link, useLocation } from "react-router";

import { AuthLayout } from "@/components/auth/AuthLayout";
import { useInstanceStatus } from "@/hooks/useInstanceStatus";

interface LoginNavigationState {
  installationConfirmed?: boolean;
}

export function LoginPage() {
  const location = useLocation();
  const { data } = useInstanceStatus();

  const state = location.state as LoginNavigationState | null;

  const installationConfirmed =
    state?.installationConfirmed === true;

  return (
    <AuthLayout
      title={
        installationConfirmed
          ? "Installation complete"
          : "Sign in"
      }
      description={
        installationConfirmed
          ? undefined
          : "Access your OpenDesk account."
      }
      footer={
        data?.registration_enabled ? (
          <p>
            Don't have an account?{" "}
            <Link
              to="/register"
              className="rounded-sm font-medium text-primary underline-offset-4 hover:underline focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring"
            >
              Create an account
            </Link>
          </p>
        ) : undefined
      }
    >
      {installationConfirmed && (
        <div
          role="status"
          className="rounded-md border border-primary/30 bg-primary/5 p-4 text-sm leading-relaxed text-foreground"
        >
          OpenDesk is installed. Initial setup is complete.
        </div>
      )}

      <p className="text-sm leading-relaxed text-muted-foreground">
        Sign-in functionality is not yet available.
      </p>
    </AuthLayout>
  );
}
