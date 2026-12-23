import type { ComponentProps } from "react";

interface FormFieldProps extends ComponentProps<"input"> {
  id: string;
  label: string;
  description?: string;
  error?: string;
}

export function FormField({
  id,
  label,
  description,
  error,
  className = "",
  ...props
}: FormFieldProps) {
  const describedBy = [
    description ? `${id}-description` : "",
    error ? `${id}-error` : "",
  ]
    .filter(Boolean)
    .join(" ");

  return (
    <div className="space-y-2">
      <label
        htmlFor={id}
        className="block text-sm font-medium text-foreground"
      >
        {label}
      </label>

      <input
        {...props}
        id={id}
        aria-invalid={Boolean(error)}
        aria-describedby={describedBy || undefined}
        className={`min-h-11 w-full rounded-md border bg-background px-3 py-2 text-base text-foreground placeholder:text-muted-foreground focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring focus-visible:ring-offset-2 disabled:cursor-not-allowed disabled:opacity-50 ${
          error ? "border-destructive" : "border-input"
        } ${className}`}
      />

      {description && (
        <p
          id={`${id}-description`}
          className="text-xs leading-relaxed text-muted-foreground"
        >
          {description}
        </p>
      )}

      {error && (
        <p
          id={`${id}-error`}
          className="text-sm text-destructive"
        >
          {error}
        </p>
      )}
    </div>
  );
}
