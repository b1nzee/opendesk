import { useRef, useState, type FormEvent } from "react";
import { useQueryClient } from "@tanstack/react-query";

import {
  SetupForm,
  type SetupFormFields,
  type SetupFormErrors,
} from "@/components/auth/SetupForm";

import { useSetup } from "@/hooks/useSetup";
import { instanceStatusQueryKey } from "@/hooks/useInstanceStatus";
import { validateAccount } from "@/lib/validation/account";
import { APIError } from "@/lib/api/client";

const initialFields: SetupFormFields = {
  setup_token: "",
  username: "",
  display_name: "",
  email: "",
  password: "",
  confirm_password: "",
};

const fieldOrder: (keyof SetupFormFields)[] = [
  "setup_token",
  "username",
  "display_name",
  "email",
  "password",
  "confirm_password",
];

function getInstallationError(error: unknown): string {
  if (error instanceof APIError) {
    switch (error.code) {
      case "invalid_setup_token":
        return "The setup token is invalid or expired. Generate a new token if necessary and try again.";

      case "already_installed":
        return "OpenDesk has already been installed.";

      case "validation_failed":
        return "Some of the submitted account information is invalid. Check your details and try again.";

      case "rate_limit_exceeded":
        return "Too many installation attempts. Please wait before trying again.";

      case "invalid_origin":
        return "Installation is unavailable from this address. Contact your OpenDesk administrator.";

      case "request_too_large":
        return "The submitted information exceeds the permitted size.";

      default:
        return "An unexpected error occurred while completing installation.";
    }
  }

  return "Unable to complete installation. Check your connection and try again.";
}

export function SetupPage() {
  const [fields, setFields] =
    useState<SetupFormFields>(initialFields);

  const [errors, setErrors] =
    useState<SetupFormErrors>({});

  const [submissionError, setSubmissionError] =
    useState<string | null>(null);

  const submitting = useRef(false);

  const setup = useSetup();
  const queryClient = useQueryClient();

  function handleChange(
    field: keyof SetupFormFields,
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
    validationErrors: SetupFormErrors,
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
      setup_token: "",
      password: "",
      confirm_password: "",
    }));
  }

  async function handleSubmit(
    event: FormEvent<HTMLFormElement>,
  ) {
    event.preventDefault();

    if (submitting.current || setup.isPending) {
      return;
    }

    setSubmissionError(null);

    const validationErrors: SetupFormErrors =
      validateAccount(fields);

    if (fields.setup_token.trim() === "") {
      validationErrors.setup_token =
        "Enter your setup token.";
    }

    setErrors(validationErrors);

    if (Object.keys(validationErrors).length > 0) {
      focusFirstInvalidField(validationErrors);
      return;
    }

    submitting.current = true;

    try {
      const response = await setup.mutateAsync({
        setup_token: fields.setup_token,
        username: fields.username,
        display_name: fields.display_name,
        email: fields.email,
        password: fields.password,
      });

      if (!response.installed) {
        setSubmissionError(
          "Installation could not be confirmed. Please try again.",
        );

        return;
      }

      setFields({ ...initialFields });
      setErrors({});
    } catch (error) {
      setSubmissionError(getInstallationError(error));

      if (
        error instanceof APIError &&
        error.code === "already_installed"
      ) {
        await queryClient.invalidateQueries({
          queryKey: instanceStatusQueryKey,
        });
      }
    } finally {
      clearSensitiveFields();
      setup.reset();

      submitting.current = false;
    }
  }

  return (
    <SetupForm
      fields={fields}
      errors={errors}
      submissionError={submissionError}
      isPending={setup.isPending}
      onChange={handleChange}
      onSubmit={handleSubmit}
    />
  );
}
