import { BrowserRouter, Routes, Route, Navigate } from "react-router-dom";
import { useState, useEffect } from "react";

import Sidebar from "./components/Sidebar";
import Header from "./components/Header";

import Login from "./pages/login.jsx";
import Users from "./pages/Users.jsx";
import CreateUser from "./pages/CreateUser.jsx";
import Production from "./pages/Production.jsx";
import Production_count from "./pages/Production_count.jsx";
import LoomPriceSplit from "./pages/LoomPriceSplit";

import LoomDashboard from "./pages/LoomDashboard.jsx";
import StartMonthPage from "./pages/StartMonthPage.jsx";
import PriceSlabPage from "./pages/PriceSlabPage.jsx";
import CurrentMonthPage from "./pages/CurrentMonthPage.jsx";
import Allmonthpage from "./pages/Allmonthpage.jsx";

import "./components/layout.css";

export default function App() {

  const [sidebarOpen, setSidebarOpen] = useState(false);
  const [role, setRole] = useState(null);

  // ✅ READ ROLE REACTIVELY
  useEffect(() => {
    const storedRole = localStorage.getItem("role");
    setRole(storedRole);
  }, []);

  return (
    <BrowserRouter>
      <Header onMenuClick={() => setSidebarOpen(!sidebarOpen)} />

      <Sidebar
        open={sidebarOpen}
        onClose={() => setSidebarOpen(false)}
        role={role}
      />

      <div className="main-content">
        <Routes>
          <Route path="/" element={<Navigate to="/login" replace />} />
          <Route path="/login" element={<Login setRole={setRole} />} />

          {/* 🔐 MANAGER ROUTES */}
          {role === "manager" && (
            <>
              <Route path="/fro/users" element={<Users />} />
              <Route path="/fro/create-user" element={<CreateUser />} />
              <Route path="/fro/loom/start-month" element={<StartMonthPage />} />
              <Route path="/fro/loom/add-slab" element={<PriceSlabPage />} />
              <Route path="/fro/loom/all-months" element={<Allmonthpage />} />
            </>
          )}

          {/* 🔐 COMMON ROUTES */}
          <Route path="/fro/production" element={<Production />} />
          <Route path="/fro/production_count" element={<Production_count />} />
          <Route path="/fro/loom" element={<LoomDashboard />} />
          <Route path="/fro/loom/current" element={<CurrentMonthPage />} />
          <Route path="/fro/loom/price-split" element={<LoomPriceSplit />} />
        </Routes>
      </div>
    </BrowserRouter>
  );
}
