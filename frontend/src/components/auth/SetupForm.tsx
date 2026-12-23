import type { FormEventHandler } from "react";

import { Button } from "@/components/ui/button";
import { AuthLayout } from "./AuthLayout";
import { FormField } from "./FormField";
import { AccountFormFields } from "./AccountFormFields";

import type {
  AccountFields,
  AccountValidationErrors,
} from "@/lib/validation/account";

export interface SetupFormFields extends AccountFields {
  setup_token: string;
}

export type SetupFormErrors = AccountValidationErrors & {
  setup_token?: string;
};

interface SetupFormProps {
  fields: SetupFormFields;
  errors: SetupFormErrors;
  submissionError: string | null;
  isPending: boolean;
  onChange: (
    field: keyof SetupFormFields,
    value: string,
  ) => void;
  onSubmit: FormEventHandler<HTMLFormElement>;
}

export function SetupForm({
  fields,
  errors,
  submissionError,
  isPending,
  onChange,
  onSubmit,
}: SetupFormProps) {
  return (
    <AuthLayout
      title="Set up OpenDesk"
      description="Complete the initial installation by creating your administrator account."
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
          className="min-w-0 space-y-5"
        >
          <FormField
            id="setup_token"
            name="setup_token"
            label="Setup token"
            type="password"
            autoComplete="off"
            spellCheck={false}
            required
            value={fields.setup_token}
            error={errors.setup_token}
            description="Enter the setup token generated using the OpenDesk command-line interface."
            onChange={(event) =>
              onChange("setup_token", event.target.value)
            }
          />

          <div className="rounded-md border border-border bg-muted/50 p-3">
            <p className="mb-2 text-xs text-muted-foreground">
              Generate a setup token on your server:
            </p>

            <code className="block break-all font-mono text-xs text-foreground">
              opendesk setup-token
            </code>
          </div>
        </fieldset>

        <fieldset
          disabled={isPending}
          className="min-w-0 space-y-4 border-t border-border pt-5"
        >
          <legend className="pr-3 text-xs font-semibold text-muted-foreground">
            Administrator account
          </legend>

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
            {isPending
              ? "Completing installation..."
              : "Complete installation"}
          </Button>

          <p
            role="status"
            className="sr-only"
          >
            {isPending ? "Installation in progress." : ""}
          </p>
        </div>
      </form>
    </AuthLayout>
  );
}
