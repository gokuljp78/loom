import { useState } from "react";
import api from "../api/axios";
import Navbar from "../components/Navbar";

export default function CreateUser() {
  const [form, setForm] = useState({
    username: "",
    password: "",
    role: "worker",
    worker_id: "",
  });

  const handleSubmit = async (e) => {
    e.preventDefault();
    await api.post("/users", {
      ...form,
      worker_id: form.worker_id ? Number(form.worker_id) : null,
    });
    alert("User created");
  };

  return (
    <div>
      <Navbar />
      <h2>Create User</h2>

      <form onSubmit={handleSubmit}>
        <input placeholder="Username" onChange={(e) => setForm({ ...form, username: e.target.value })} />
        <br />
        <input type="password" placeholder="Password" onChange={(e) => setForm({ ...form, password: e.target.value })} />
        <br />
        <input placeholder="Role" onChange={(e) => setForm({ ...form, role: e.target.value })} />
        <br />
        <input placeholder="Worker ID (optional)" onChange={(e) => setForm({ ...form, worker_id: e.target.value })} />
        <br />
        <button>Create</button>
      </form>
    </div>
  );
}
