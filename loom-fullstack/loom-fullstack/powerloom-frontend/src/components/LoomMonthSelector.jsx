import { useEffect, useState } from "react";
import { getLoomMonths } from "../api/loom";
import "./LoomMonthSelector.css";

export default function LoomMonthSelector({ onSelect }) {
  const [months, setMonths] = useState([]);
  const [selectedId, setSelectedId] = useState(null);

  useEffect(() => {
    loadMonths();
  }, []);

  const loadMonths = async () => {
    try {
      const res = await getLoomMonths();
      if (!res.error && Array.isArray(res)) {
        setMonths(res);
        // Optionally auto-select first month
        if (res.length > 0) {
          setSelectedId(res[0].id);
          onSelect(res[0].id);
        }
      }
    } catch (err) {
      console.error("Failed to load loom months:", err);
    }
  };

  return (
    <div className="loom-month-grid">
      {months.map((m) => (
        <div
          key={m.id}
          className={`loom-month-card ${selectedId === m.id ? "active" : ""}`}
          onClick={() => {
            setSelectedId(m.id);
            onSelect(m.id);
          }}
        >
          <h3>Loom {m.loom_no}</h3>
          <p>Month: {m.month}</p>
          <p>Total Sarees: {m.total_sarees ?? 0}</p>
          <small>ID: {m.id}</small>
        </div>
      ))}
    </div>
  );
}
