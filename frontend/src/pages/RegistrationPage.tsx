import { useRef, useState, type FormEvent } from "react";
import { useQueryClient } from "@tanstack/react-query";
import { Link } from "react-router";

import { RegistrationForm } from "@/components/auth/RegistrationForm";
import { AuthLayout } from "@/components/auth/AuthLayout";

import { useRegistration } from "@/hooks/useRegistration";
import { instanceStatusQueryKey } from "@/hooks/useInstanceStatus";
import { APIError } from "@/lib/api/client";

import {
  validateAccount,
  type AccountFields,
  type AccountValidationErrors,
} from "@/lib/validation/account";

const initialFields: AccountFields = {
  username: "",
  display_name: "",
  email: "",
  password: "",
  confirm_password: "",
};

const fieldOrder: (keyof AccountFields)[] = [
  "username",
  "display_name",
  "email",
  "password",
  "confirm_password",
];

function getRegistrationError(error: unknown): string {
  if (error instanceof APIError) {
    switch (error.code) {
      case "validation_failed":
        return "Some of the submitted account information is invalid. Check your details and try again.";

      case "registration_disabled":
        return "Public registration is currently disabled.";

      case "installation_incomplete":
        return "OpenDesk has not been installed.";

      case "account_conflict":
        return "An account with the submitted information already exists.";

      case "rate_limit_exceeded":
        return "Too many registration attempts. Please wait before trying again.";

      case "invalid_origin":
        return "Registration is unavailable from this address. Contact your OpenDesk administrator.";

      case "request_too_large":
        return "The submitted information exceeds the permitted size.";

      default:
        return "An unexpected error occurred while creating your account.";
    }
  }

  return "Unable to create your account. Check your connection and try again.";
}

export function RegistrationPage() {
  const [fields, setFields] =
    useState<AccountFields>(initialFields);

  const [errors, setErrors] =
    useState<AccountValidationErrors>({});

  const [submissionError, setSubmissionError] =
    useState<string | null>(null);

  const [registered, setRegistered] = useState(false);

  const submitting = useRef(false);

  const registration = useRegistration();
  const queryClient = useQueryClient();

  function handleChange(
    field: keyof AccountFields,
    value: string,
  ) {
    setFields((previous) => ({
      ...previous,
      [field]: value,
    }));

    setErrors((previous) => {
      const updated = { ...previous };

      delete updated[field];

      return updated;
    });

    setSubmissionError(null);
  }

  function focusFirstInvalidField(
    validationErrors: AccountValidationErrors,
  ) {
    const firstInvalidField = fieldOrder.find(
      (field) => validationErrors[field] !== undefined,
    );

    if (firstInvalidField) {
      requestAnimationFrame(() => {
        document.getElementById(firstInvalidField)?.focus();
      });
    }
  }

  function clearSensitiveFields() {
    setFields((previous) => ({
      ...previous,
      password: "",
      confirm_password: "",
    }));
  }

  async function handleSubmit(
    event: FormEvent<HTMLFormElement>,
  ) {
    event.preventDefault();

    if (submitting.current || registration.isPending) {
      return;
    }

    setSubmissionError(null);

    const validationErrors = validateAccount(fields);

    setErrors(validationErrors);

    if (Object.keys(validationErrors).length > 0) {
      focusFirstInvalidField(validationErrors);
      return;
    }

    submitting.current = true;

    try {
      const response = await registration.mutateAsync({
        username: fields.username,
        display_name: fields.display_name,
        email: fields.email,
        password: fields.password,
      });

      if (!response.registered) {
        setSubmissionError(
          "Account registration could not be confirmed. Please try again.",
        );

        return;
      }

      setFields({ ...initialFields });
      setErrors({});
      setRegistered(true);
    } catch (error) {
      setSubmissionError(getRegistrationError(error));

      if (
        error instanceof APIError &&
        (
          error.code === "registration_disabled" ||
          error.code === "installation_incomplete"
        )
      ) {
        await queryClient.invalidateQueries({
          queryKey: instanceStatusQueryKey,
        });
      }
    } finally {
      clearSensitiveFields();
      registration.reset();

      submitting.current = false;
    }
  }

  if (registered) {
    return (
      <AuthLayout
        title="Account created"
      >
        <div
          role="status"
          className="rounded-md border border-primary/30 bg-primary/5 p-4 text-sm leading-relaxed text-foreground"
        >
          Your registration is complete.
        </div>

        <Link
          to="/login"
          className="flex min-h-11 w-full items-center justify-center rounded-md bg-primary px-4 py-2 text-sm font-medium text-primary-foreground transition-colors hover:bg-primary/90 focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring focus-visible:ring-offset-2"
        >
          Continue to sign in
        </Link>
      </AuthLayout>
    );
  }

  return (
    <RegistrationForm
      fields={fields}
      errors={errors}
      submissionError={submissionError}
      isPending={registration.isPending}
      onChange={handleChange}
      onSubmit={handleSubmit}
    />
  );
}
