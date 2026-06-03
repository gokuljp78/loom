import StartMonth from "../components/StartMonth";
import AddPriceSlab from "../components/AddPriceSlab";
import CurrentMonth from "../components/CurrentMonth";
import { useState } from "react";

export default function LoomDashboard() {
  const [currentMonthId, setCurrentMonthId] = useState(null);
  const [loomNo, setLoomNo] = useState("");

  return (
    <div>
      <h1>Loom Dashboard</h1>
      <StartMonth onStarted={id => setCurrentMonthId(id)} />
      <input placeholder="Loom No" value={loomNo} onChange={e => setLoomNo(e.target.value)} />
      <AddPriceSlab loomMonthId={currentMonthId} />
      <CurrentMonth loomNo={loomNo} />
    </div>
  );
}
