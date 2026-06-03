import { useState } from "react";
import { Link, useNavigate } from "react-router-dom";
import api from "../api/axios";
import "./Login.css";

export default function Login({ setRole }) {
  const [username, setUsername] = useState("");
  const [password, setPassword] = useState("");
  const [error, setError] = useState("");
  const navigate = useNavigate();

  const handleLogin = async (e) => {
    e.preventDefault();
    try {
      const res = await api.post("/login", { username, password });

      // Assuming API returns { token, role, user: { id, worker_id, username } }
      const { token, role, user } = res.data;

      // Store in localStorage
      localStorage.setItem("token", token);
      localStorage.setItem("role", role);
      localStorage.setItem("userId", user.id);          // User ID
      if (user.worker_id != null && user.worker_id !== undefined) {
        localStorage.setItem("workerId", String(user.worker_id));
      } else {
        localStorage.removeItem("workerId");
      }
      localStorage.setItem("username", user.username);
      if (user.admission_status) {
        localStorage.setItem("admissionStatus", user.admission_status);
      } else {
        localStorage.removeItem("admissionStatus");
      }
      if (setRole) setRole(role);

      if (role === "worker") {
        navigate("/fro/production_count", { replace: true });
      } else {
        navigate("/manager/dashboard", { replace: true });
      }
    } catch (err) {
      setError(err.response?.data?.error || "Login failed");
    }
  };

  return (
    <div className="login-page">
      <div className="login-card">
        <div className="login-header">
          <h2>PowerLoom</h2>
          <p>Login to access your dashboard</p>
        </div>

        {error && <div className="error-message">{error}</div>}

        <form className="login-form" onSubmit={handleLogin}>
          <div className="form-group">
            <label htmlFor="username">Username</label>
            <input
              id="username"
              type="text"
              placeholder="Enter your username"
              value={username}
              onChange={(e) => setUsername(e.target.value)}
            />
          </div>

          <div className="form-group">
            <label htmlFor="password">Password</label>
            <input
              id="password"
              type="password"
              placeholder="Enter your password"
              value={password}
              onChange={(e) => setPassword(e.target.value)}
            />
          </div>

          <button type="submit" className="login-btn">Sign In</button>
        </form>

        <p className="auth-footer">
          Don&apos;t have an account? <Link to="/register">Register</Link>
        </p>
      </div>
    </div>
  );
}
