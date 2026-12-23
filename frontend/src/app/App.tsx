import { BrowserRouter, Routes, Route } from "react-router";
import { InstanceGuard } from "./InstanceGuard";
import { SetupPage } from "@/pages/SetupPage";
import { RegistrationPage } from "@/pages/RegistrationPage";
import { LoginPage } from "@/pages/LoginPage";

export default function App() {
  return (
    <BrowserRouter>
      <Routes>
        <Route element={<InstanceGuard />}>
          <Route index element={null} />
          <Route path="/setup" element={<SetupPage />} />
          <Route path="/register" element={<RegistrationPage />} />
          <Route path="/login" element={<LoginPage />} />
        </Route>
      </Routes>
    </BrowserRouter>
  )
}
