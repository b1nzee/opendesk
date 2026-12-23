import type { FormEventHandler } from "react";
import { Link } from "react-router";

import { AuthLayout } from "./AuthLayout";
import { AccountFormFields } from "./AccountFormFields";
import { Button } from "@/components/ui/button";

import type {
  AccountFields,
  AccountValidationErrors,
} from "@/lib/validation/account";

interface RegistrationFormProps {
  fields: AccountFields;
  errors: AccountValidationErrors;
  submissionError: string | null;
  isPending: boolean;
  onChange: (
    field: keyof AccountFields,
    value: string,
  ) => void;
  onSubmit: FormEventHandler<HTMLFormElement>;
}

export function RegistrationForm({
  fields,
  errors,
  submissionError,
  isPending,
  onChange,
  onSubmit,
}: RegistrationFormProps) {
  return (
    <AuthLayout
      title="Create an account"
      description="Register for an OpenDesk account to create and manage your support requests."
      footer={
        <p>
          Already have an account?{" "}
          <Link
            to="/login"
            className="rounded-sm font-medium text-primary underline-offset-4 hover:underline focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring"
          >
            Sign in
          </Link>
        </p>
      }
    >
      <form
        noValidate
        aria-busy={isPending}
        onSubmit={onSubmit}
        className="space-y-6"
      >
        {submissionError && (
          <div
            role="alert"
            className="rounded-md border border-destructive/30 bg-destructive/5 p-4 text-sm leading-relaxed text-destructive"
          >
            {submissionError}
          </div>
        )}

        <fieldset
          disabled={isPending}
          className="min-w-0"
        >
          <AccountFormFields
            fields={fields}
            errors={errors}
            onChange={onChange}
          />
        </fieldset>

        <div>
          <Button
            type="submit"
            disabled={isPending}
            className="min-h-11 w-full"
          >
            {isPending ? "Creating account..." : "Create account"}
          </Button>

          <p role="status" className="sr-only">
            {isPending ? "Account registration in progress." : ""}
          </p>
        </div>
      </form>
    </AuthLayout>
  );
}
