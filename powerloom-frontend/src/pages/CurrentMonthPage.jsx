import CurrentMonth from "../components/CurrentMonth";
import { useState } from "react";

export default function CurrentMonthPage() {
  const [loomNo, setLoomNo] = useState("");

  return (
    <div>
      <h1>Current Month Details</h1>
      <input placeholder="Loom No" value={loomNo} onChange={e => setLoomNo(e.target.value)} />
      <CurrentMonth loomNo={loomNo} />
    </div>
  );
}
