export interface AccountFields {
  username: string;
  email: string;
  display_name: string;
  password: string;
  confirm_password: string;
}

export type AccountValidationErrors = Partial<
  Record<keyof AccountFields, string>
>;

export const MIN_PASSWORD_LENGTH = 8;
export const MAX_PASSWORD_LENGTH = 128;

const usernameRegex = /^[a-zA-Z0-9_]{3,32}$/;

const emailRegex =
  /^[a-zA-Z0-9.!#$%&'*+/=?^_`{|}~-]+@[a-zA-Z0-9](?:[a-zA-Z0-9-]{0,61}[a-zA-Z0-9])?(?:\.[a-zA-Z0-9](?:[a-zA-Z0-9-]{0,61}[a-zA-Z0-9])?)+$/;

export function isValidUsername(username: string): boolean {
  return usernameRegex.test(username);
}

export function isValidEmail(email: string): boolean {
  return emailRegex.test(email);
}

export function isValidDisplayName(displayName: string): boolean {
  const length = new TextEncoder().encode(displayName).length;

  return (
    length >= 3 &&
    length <= 50 &&
    !/^\p{White_Space}*$/u.test(displayName)
  );
}

export function isValidPassword(password: string): boolean {
  const length = Array.from(password).length;

  if (
    length < MIN_PASSWORD_LENGTH ||
    length > MAX_PASSWORD_LENGTH
  ) {
    return false;
  }

  return (
    /\p{Ll}/u.test(password) &&
    /\p{Lu}/u.test(password) &&
    /\p{Nd}/u.test(password)
  );
}

export function validateAccount(
  fields: AccountFields,
): AccountValidationErrors {
  const errors: AccountValidationErrors = {};

  if (!isValidUsername(fields.username)) {
    errors.username =
      "Enter a username containing 3–32 letters, numbers or underscores.";
  }

  if (!isValidEmail(fields.email)) {
    errors.email = "Enter a valid email address.";
  }

  if (!isValidDisplayName(fields.display_name)) {
    errors.display_name =
      "Enter a non-blank display name between 3 and 50 UTF-8 bytes.";
  }

  if (!isValidPassword(fields.password)) {
    errors.password =
      "Enter a password containing 8–128 characters, including an uppercase letter, a lowercase letter and a number.";
  }

  if (fields.confirm_password === "") {
    errors.confirm_password = "Confirm your password.";
  } else if (fields.password !== fields.confirm_password) {
    errors.confirm_password = "Passwords do not match.";
  }

  return errors;
}
