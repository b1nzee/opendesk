import { render, screen } from "@testing-library/react";
import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { describe, expect, it, vi } from "vitest";
import App from "./App";

describe("App", () => {
  it("displays the backend connection status when the API succeeds", async () => {
    const queryClient = new QueryClient({
      defaultOptions: {
        queries: {
          retry: false
        }
      }
    });

    const fetchMock = vi.fn().mockResolvedValue({
      ok: true,
      json: async () => ({ status: "ok" })
    });

    vi.stubGlobal("fetch", fetchMock);

    render(
      <QueryClientProvider client={queryClient}>
        <App />
      </QueryClientProvider>
    );

    expect(fetchMock).toHaveBeenCalledWith("/api/v1/health");

    const status = await screen.findByText("Backend connected: ok");
    expect(status).toBeInTheDocument();
  });

  it("displays an error when the backend is unavailable", async () => {
    const queryClient = new QueryClient({
      defaultOptions: {
        queries: {
          retry: false
        }
      }
    });

    const fetchMock = vi.fn().mockResolvedValue({
      ok: false,
      status: 503
    });

    vi.stubGlobal("fetch", fetchMock);

    render(
      <QueryClientProvider client={queryClient}>
        <App />
      </QueryClientProvider>
    );

    expect(fetchMock).toHaveBeenCalledWith("/api/v1/health");

    const status = await screen.findByText("Unable to connect to backend");
    expect(status).toBeInTheDocument();
  });

  it("displays a loading message while the API request is pending", () => {
    const fetchMock = vi.fn().mockImplementation(
      () => new Promise(() => { })
    );

    vi.stubGlobal("fetch", fetchMock);

    const queryClient = new QueryClient({
      defaultOptions: {
        queries: {
          retry: false
        }
      }
    });

    render(
      <QueryClientProvider client={queryClient}>
        <App />
      </QueryClientProvider>
    );

    expect(fetchMock).toHaveBeenCalledWith("/api/v1/health");

    const status = screen.getByText("Checking backend connection...");
    expect(status).toBeInTheDocument();
    expect(screen.queryByText("Backend connected: ok")).not.toBeInTheDocument();
  })
});
