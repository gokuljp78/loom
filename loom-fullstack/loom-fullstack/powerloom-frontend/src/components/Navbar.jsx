import { Link, useNavigate } from "react-router-dom";

export default function Navbar() {
  const navigate = useNavigate();

  const logout = () => {
    localStorage.removeItem("token");
    navigate("/login");
  };

  return (
    <nav style={{ padding: 10 }}>
      <Link to="/users">Users</Link> |{" "}
      <Link to="/create-user">Create User</Link> |{" "}
      <button onClick={logout}>Logout</button>
    </nav>
  );
}
