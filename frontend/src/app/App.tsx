import { Button } from "@/components/ui/button";
import { BrowserRouter, Routes, Route, Link } from "react-router";

function HomePage() {
  return (
    <>
      <h1 className="text-3xl font-bold text-teal-700">Welcome to OpenDesk</h1>
      <Button asChild>
        <Link to={{ pathname: "/login" }}>Go to login</Link>
      </Button>
    </>
  )
}

function LoginPage() {
  return (
    <>
      <h1>Login</h1>
      <Link to={{ pathname: "/" }}>Go to home</Link>
    </>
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
