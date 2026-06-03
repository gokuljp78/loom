import { useEffect, useState } from "react";
import API from "../api/axios";

export default function Dashboard() {
  // Users
  const [users, setUsers] = useState([]);
  const [username, setUsername] = useState("");
  const [password, setPassword] = useState("");
  const [role, setRole] = useState("");
  const [workerID, setWorkerID] = useState("");
  const [editingUser, setEditingUser] = useState(null);

  // Workers
  const [workers, setWorkers] = useState([]);
  const [workerName, setWorkerName] = useState("");

  // Looms
  const [looms, setLooms] = useState([]);
  const [loomNo, setLoomNo] = useState("");
  const [assignWorkerID, setAssignWorkerID] = useState("");
  const [assignLoomID, setAssignLoomID] = useState("");

  // Fetch all data
  const fetchUsers = async () => {
    const res = await API.get("/users");
    setUsers(res.data.users);
  };

  const fetchWorkers = async () => {
    const res = await API.get("/workers"); // you need GET /workers endpoint
    setWorkers(res.data.workers);
  };

  const fetchLooms = async () => {
    const res = await API.get("/looms");
    setLooms(res.data.looms);
  };

  useEffect(() => {
    fetchUsers();
    fetchWorkers();
    fetchLooms();
  }, []);

  // ====== User Handlers ======
  const handleCreateUser = async () => {
    await API.post("/users", {
      username,
      password,
      role,
      worker_id: workerID ? parseInt(workerID) : null,
    });
    setUsername(""); setPassword(""); setRole(""); setWorkerID("");
    fetchUsers();
  };

  const handleEditUser = (u) => {
    setEditingUser(u);
    setUsername(u.username);
    setRole(u.role);
    setWorkerID(u.worker_id ?? "");
  };

  const handleUpdateUser = async () => {
    if (!editingUser) return;
    await API.put(`/users/${editingUser.id}`, {
      username,
      role,
      worker_id: workerID ? parseInt(workerID) : null,
    });
    setEditingUser(null);
    setUsername(""); setRole(""); setWorkerID("");
    fetchUsers();
  };

  const handleDeleteUser = async (id) => {
    if (!window.confirm("Delete user?")) return;
    await API.delete(`/users/${id}`);
    fetchUsers();
  };

  // ====== Worker Handlers ======
  const handleCreateWorker = async () => {
    await API.post("/workers", { name: workerName });
    setWorkerName("");
    fetchWorkers();
  };

  // ====== Loom Handlers ======
  const handleCreateLoom = async () => {
    await API.post("/looms", { loom_no: parseInt(loomNo) });
    setLoomNo("");
    fetchLooms();
  };

  const handleEditLoom = async (id, newNo) => {
    await API.put(`/looms/${id}`, { loom_no: parseInt(newNo) });
    fetchLooms();
  };

  const handleAssignLoom = async () => {
    await API.post("/looms/assign", {
      worker_id: parseInt(assignWorkerID),
      loom_id: parseInt(assignLoomID),
    });
    setAssignWorkerID(""); setAssignLoomID("");
    fetchLooms();
  };

  const handleUnassignLoom = async (worker_id, loom_id) => {
    await API.delete(`/looms/unassign?worker_id=${worker_id}&loom_id=${loom_id}`);
    fetchLooms();
  };

  return (
    <div className="dashboard-container">
      {/* ===== Users Section ===== */}
      <div className="section">
        <h2>{editingUser ? "Edit User" : "Create User"}</h2>
        <input placeholder="Username" value={username} onChange={e => setUsername(e.target.value)} />
        {!editingUser && <input placeholder="Password" type="password" value={password} onChange={e => setPassword(e.target.value)} />}
        <input placeholder="Role" value={role} onChange={e => setRole(e.target.value)} />
        <input placeholder="Worker ID (optional)" value={workerID} onChange={e => setWorkerID(e.target.value)} />
        {editingUser ? <button onClick={handleUpdateUser}>Update User</button> : <button onClick={handleCreateUser}>Create User</button>}

        <h3>User List</h3>
        <ul>
          {users.map(u => (
            <li key={u.id}>
              {u.username} ({u.role}) - Worker: {u.worker_id ?? "None"}
              <button onClick={() => handleEditUser(u)}>Edit</button>
              <button onClick={() => handleDeleteUser(u.id)}>Delete</button>
            </li>
          ))}
        </ul>
      </div>

      {/* ===== Workers Section ===== */}
      <div className="section">
        <h2>Create Worker</h2>
        <input placeholder="Worker Name" value={workerName} onChange={e => setWorkerName(e.target.value)} />
        <button onClick={handleCreateWorker}>Create Worker</button>

        <h3>Worker List</h3>
        <ul>
          {workers.map(w => <li key={w.id}>{w.name}</li>)}
        </ul>
      </div>

      {/* ===== Loom Section ===== */}
      <div className="section">
        <h2>Create Loom</h2>
        <input placeholder="Loom No (1-6)" value={loomNo} onChange={e => setLoomNo(e.target.value)} />
        <button onClick={handleCreateLoom}>Add Loom</button>

        <h3>Loom List</h3>
        <ul>
          {looms.map(l => (
            <li key={l.id}>
              Loom {l.loom_no} - Worker: {l.worker_id ?? "None"}
              <button onClick={() => {
                const newNo = prompt("New Loom No (1-6):", l.loom_no);
                if (newNo) handleEditLoom(l.id, newNo);
              }}>Edit</button>
              {l.worker_id && <button onClick={() => handleUnassignLoom(l.worker_id, l.id)}>Unassign</button>}
            </li>
          ))}
        </ul>

        <h3>Assign Loom to Worker</h3>
        <select value={assignWorkerID} onChange={e => setAssignWorkerID(e.target.value)}>
          <option value="">Select Worker</option>
          {workers.map(w => <option key={w.id} value={w.id}>{w.name}</option>)}
        </select>
        <select value={assignLoomID} onChange={e => setAssignLoomID(e.target.value)}>
          <option value="">Select Loom</option>
          {looms.map(l => <option key={l.id} value={l.id}>Loom {l.loom_no}</option>)}
        </select>
        <button onClick={handleAssignLoom}>Assign Loom</button>
      </div>
    </div>
  );
}
