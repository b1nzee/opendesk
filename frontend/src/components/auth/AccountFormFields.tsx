import { FormField } from "./FormField";

import type {
  AccountFields,
  AccountValidationErrors,
} from "@/lib/validation/account";

interface AccountFormFieldsProps {
  fields: AccountFields;
  errors: AccountValidationErrors;
  onChange: (
    field: keyof AccountFields,
    value: string,
  ) => void;
}

export function AccountFormFields({
  fields,
  errors,
  onChange,
}: AccountFormFieldsProps) {
  return (
    <div className="space-y-5">
      <FormField
        id="username"
        name="username"
        label="Username"
        type="text"
        autoComplete="username"
        autoCapitalize="none"
        spellCheck={false}
        required
        value={fields.username}
        error={errors.username}
        description="3–32 letters, numbers or underscores."
        onChange={(event) =>
          onChange("username", event.target.value)
        }
      />

      <FormField
        id="display_name"
        name="display_name"
        label="Display name"
        type="text"
        autoComplete="name"
        required
        value={fields.display_name}
        error={errors.display_name}
        onChange={(event) =>
          onChange("display_name", event.target.value)
        }
      />

      <FormField
        id="email"
        name="email"
        label="Email address"
        type="email"
        autoComplete="email"
        autoCapitalize="none"
        spellCheck={false}
        required
        value={fields.email}
        error={errors.email}
        onChange={(event) =>
          onChange("email", event.target.value)
        }
      />

      <FormField
        id="password"
        name="password"
        label="Password"
        type="password"
        autoComplete="new-password"
        required
        value={fields.password}
        error={errors.password}
        description="8–128 characters, including an uppercase letter, a lowercase letter and a number."
        onChange={(event) =>
          onChange("password", event.target.value)
        }
      />

      <FormField
        id="confirm_password"
        name="confirm_password"
        label="Confirm password"
        type="password"
        autoComplete="new-password"
        required
        value={fields.confirm_password}
        error={errors.confirm_password}
        onChange={(event) =>
          onChange("confirm_password", event.target.value)
        }
      />
    </div>
  );
}
