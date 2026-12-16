import { render, screen } from "@testing-library/react";
import { describe, expect, it } from "vitest";
import { StatusBadge } from "./StatusBadge";

describe("StatusBadge", () => {
  it("displays the connected label", () => {
    render(<StatusBadge status="connected" label="Backend connected" />);
    const badge = screen.getByText("Backend connected");
    expect(badge).toBeInTheDocument();
    expect(badge).toHaveClass("bg-green-100");
  });

  it("displays the disconnected label", () => {
    render(<StatusBadge status="disconnected" label="Backend disconnected" />);
    const badge = screen.getByText("Backend disconnected");
    expect(badge).toBeInTheDocument();
    expect(badge).toHaveClass("bg-red-100");
  });

  it("displays a custom label", () => {
    render(<StatusBadge status="connected" label="Database online" />);
    const badge = screen.getByText("Database online");
    expect(badge).toBeInTheDocument();
  });
});
