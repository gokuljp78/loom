import { useState } from "react";
import { startMonth } from "../api/loom";

export default function StartMonth({ onStarted }) {
  const [loomNo, setLoomNo] = useState("");
  const [monthStart, setMonthStart] = useState("");

  const handleSubmit = async () => {
    const res = await startMonth({ loom_no: Number(loomNo), month_start: monthStart });
    if (res.id) {
      alert("Loom month started");
      onStarted && onStarted(res.id);
    } else {
      alert(res.error || "Failed to start month");
    }
  };

  return (
    <div className="card">
      <input placeholder="Loom No" value={loomNo} onChange={e => setLoomNo(e.target.value)} />
      <input type="date" value={monthStart} onChange={e => setMonthStart(e.target.value)} />
      <button onClick={handleSubmit}>Start Month</button>
    </div>
  );
}
