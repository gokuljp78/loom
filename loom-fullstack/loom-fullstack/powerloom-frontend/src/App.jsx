import { BrowserRouter, Routes, Route, Navigate } from "react-router-dom";
import { useState, useEffect } from "react";

import Sidebar from "./components/Sidebar";
import Header from "./components/Header";

import Login from "./pages/login.jsx";
import Register from "./pages/register.jsx";
import ManagerDashboard from "./pages/ManagerDashboard.jsx";
import Production_count from "./pages/Production_count.jsx";
import LoomPriceSplit from "./pages/LoomPriceSplit";
import WorkerPerformance from "./pages/WorkerPerformance";

import "./components/layout.css";

export default function App() {
  const [sidebarOpen, setSidebarOpen] = useState(false);
  const [role, setRole] = useState(null);

  useEffect(() => {
    setRole(localStorage.getItem("role"));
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
          <Route path="/register" element={<Register />} />

          {role === "manager" && (
            <>
              <Route path="/manager/dashboard" element={<ManagerDashboard />} />
              <Route path="/manager/worker-performance" element={<WorkerPerformance />} />
              <Route path="/manager/worker-performance/:workerId" element={<WorkerPerformance />} />
              <Route path="/manager/workers/:workerId/performance" element={<WorkerPerformance />} />
              <Route path="/fro/*" element={<Navigate to="/manager/dashboard" replace />} />
            </>
          )}

          {role === "worker" && (
            <>
              <Route path="/fro/production_count" element={<Production_count />} />
              <Route path="/fro/loom/price-split" element={<LoomPriceSplit />} />
              <Route path="/fro/*" element={<Navigate to="/fro/production_count" replace />} />
            </>
          )}
        </Routes>
      </div>
    </BrowserRouter>
  );
}
