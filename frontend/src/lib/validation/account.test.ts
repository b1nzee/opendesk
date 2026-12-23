import { describe, expect, it } from "vitest";

import {
  isValidUsername,
  isValidEmail,
  isValidDisplayName,
  isValidPassword,
  validateAccount,
  type AccountFields,
} from "./account";

describe("isValidUsername", () => {
  it.each([
    ["abc", true],
    ["testcustomer", true],
    ["TestCustomer123", true],
    ["test_customer", true],
    ["123", true],
    ["a".repeat(32), true],
    ["", false],
    ["ab", false],
    ["a".repeat(33), false],
    ["   ", false],
    ["test customer", false],
    ["test-customer", false],
    ["test.customer", false],
    ["test@customer", false],
    ["téstcustomer", false],
    ["testcustomer\n", false],
    [" testcustomer", false],
    ["testcustomer ", false],
  ])("validates %j as %s", (username, expected) => {
    expect(isValidUsername(username)).toBe(expected);
  });
});

describe("isValidEmail", () => {
  it.each([
    ["customer@example.com", true],
    ["CUSTOMER@EXAMPLE.COM", true],
    ["customer+support@example.com", true],
    ["first.last@example.com", true],
    ["customer@mail.example.com", true],
    ["customer@example.co.uk", true],
    ["customer@my-domain.com", true],
    ["", false],
    ["   ", false],
    ["customer", false],
    ["customer@example", false],
    ["@example.com", false],
    ["customer@", false],
    ["customer@@example.com", false],
    ["customer @example.com", false],
    ["customer@-example.com", false],
    ["customer@example-.com", false],
    ["customer@example..com", false],
    ["customer@example.com\n", false],
    [" customer@example.com", false],
    ["customer@example.com ", false],
  ])("validates %j as %s", (email, expected) => {
    expect(isValidEmail(email)).toBe(expected);
  });
});

describe("isValidDisplayName", () => {
  it.each([
    ["Bob", true],
    ["Test Customer", true],
    ["José", true],
    ["张伟", true],
    ["😀", true],
    ["a".repeat(49), true],
    ["a".repeat(50), true],
    ["é".repeat(25), true],
    ["", false],
    ["ab", false],
    ["   ", false],
    ["\t\n ", false],
    ["\u00A0\u00A0", false],
    ["a".repeat(51), false],
    ["é", false],
    ["é".repeat(26), false],
  ])("validates %j as %s", (displayName, expected) => {
    expect(isValidDisplayName(displayName)).toBe(expected);
  });
});

describe("isValidPassword", () => {
  it.each([
    ["SecurePassword123", true],
    ["Apples123", true],
    ["App!es123", true],
    ["Aa1" + "a".repeat(5), true],
    ["Aa1" + "a".repeat(6), true],
    ["Aa1" + "a".repeat(124), true],
    ["Aa1" + "a".repeat(125), true],
    ["Aa1ééééé", true],
    ["Aa1" + "😀".repeat(5), true],
    ["Aa1" + "😀".repeat(125), true],
    ["Éé123456", true],
    ["Aa١aaaaa", true],
    [" Aa12345 ", true],
    ["", false],
    ["Aa1" + "a".repeat(4), false],
    ["Aa1" + "a".repeat(126), false],
    ["Aa1" + "😀".repeat(126), false],
    ["Aa1ééé", false],
    ["securepassword123", false],
    ["SECUREPASSWORD123", false],
    ["SecurePassword", false],
    ["123456789", false],
    ["AAAAAAAA", false],
    ["aaaaaaaa", false],
    ["!@#$%^&*", false],
    ["Aa²aaaaa", false],
    ["        ", false],
  ])("validates %j as %s", (password, expected) => {
    expect(isValidPassword(password)).toBe(expected);
  });
});

describe("validateAccount", () => {
  const validFields: AccountFields = {
    username: "testcustomer",
    email: "customer@example.com",
    display_name: "Test Customer",
    password: "SecurePassword123",
    confirm_password: "SecurePassword123",
  };

  it("returns no errors for valid account fields", () => {
    expect(validateAccount(validFields)).toEqual({});
  });

  it("returns an error for an invalid username", () => {
    const errors = validateAccount({
      ...validFields,
      username: "ab",
    });

    expect(errors).toEqual({
      username:
        "Enter a username containing 3–32 letters, numbers or underscores.",
    });
  });

  it("returns an error for an invalid email", () => {
    const errors = validateAccount({
      ...validFields,
      email: "customer@example",
    });

    expect(errors).toEqual({
      email: "Enter a valid email address.",
    });
  });

  it("returns an error for an invalid display name", () => {
    const errors = validateAccount({
      ...validFields,
      display_name: "",
    });

    expect(errors).toEqual({
      display_name:
        "Enter a non-blank display name between 3 and 50 UTF-8 bytes.",
    });
  });

  it("returns an error for an invalid password", () => {
    const errors = validateAccount({
      ...validFields,
      password: "weak",
      confirm_password: "weak",
    });

    expect(errors).toEqual({
      password:
        "Enter a password containing 8–128 characters, including an uppercase letter, a lowercase letter and a number.",
    });
  });

  it("returns an error when passwords do not match", () => {
    const errors = validateAccount({
      ...validFields,
      confirm_password: "DifferentPassword123",
    });

    expect(errors).toEqual({
      confirm_password: "Passwords do not match.",
    });
  });

  it("returns an error for empty password confirmation", () => {
    const errors = validateAccount({
      ...validFields,
      confirm_password: "",
    });

    expect(errors).toEqual({
      confirm_password: "Confirm your password.",
    });
  });

  it("validates all fields rather than stopping at the first error", () => {
    const errors = validateAccount({
      username: "",
      email: "",
      display_name: "",
      password: "",
      confirm_password: "",
    });

    expect(Object.keys(errors)).toHaveLength(5);

    expect(errors.username).toBeDefined();
    expect(errors.email).toBeDefined();
    expect(errors.display_name).toBeDefined();
    expect(errors.password).toBeDefined();
    expect(errors.confirm_password).toBeDefined();
  });

  it("compares passwords case-sensitively", () => {
    const errors = validateAccount({
      ...validFields,
      confirm_password: "securePassword123",
    });

    expect(errors.confirm_password).toBe(
      "Passwords do not match.",
    );
  });

  it("does not modify the supplied account fields", () => {
    const fields = { ...validFields };

    validateAccount(fields);

    expect(fields).toEqual(validFields);
  });

  it("does not silently trim passwords", () => {
    const errors = validateAccount({
      ...validFields,
      password: " SecurePassword123 ",
      confirm_password: "SecurePassword123",
    });

    expect(errors.confirm_password).toBe(
      "Passwords do not match.",
    );
  });
});
