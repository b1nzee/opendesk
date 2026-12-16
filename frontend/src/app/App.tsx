import { Button } from "@/components/ui/button";
import { BrowserRouter, Routes, Route, Link } from "react-router";
import { useQuery } from "@tanstack/react-query";

type HealthResponse = {
  status: string
}

async function fetchHealth(): Promise<HealthResponse> {
  const response = await fetch("/api/v1/health");

  if (!response.ok) {
    throw new Error("Couldn't connect to the API");
  }

  return response.json();
}

function HomePage() {
  const q = useQuery<HealthResponse>({
    queryKey: ["health"],
    queryFn: fetchHealth
  });

  return (
    <main>
      <h1 className="text-3xl font-bold text-teal-700">Welcome to OpenDesk</h1>
      <Button asChild>
        <Link to={{ pathname: "/login" }}>Go to login</Link>
      </Button>

      {q.isPending && (<p>Checking backend connection...</p>)}

      {q.isError && (<p>Unable to connect to backend</p>)}

      {q.isSuccess && (<p>Backend connected: {q.data.status}</p>)}
    </main>
  )
}

function LoginPage() {
  return (
    <main>
      <h1>Login</h1>
      <Link to={{ pathname: "/" }}>Go to home</Link>
    </main>
  )
}

export default function App() {
  return (
    <BrowserRouter>
      <Routes>
        <Route path="/" element={<HomePage />} />
        <Route path="/login" element={<LoginPage />} />
      </Routes>
    </BrowserRouter>
  )
}
