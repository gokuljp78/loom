import { useState } from "react";
import { getCurrentMonth } from "../api/loom";
import "./CurrentMonth.css"; // import dark theme CSS

export default function CurrentMonth({ loomNo }) {
  const [data, setData] = useState([]);

  const loadData = async () => {
    if (!loomNo) return;
    const res = await getCurrentMonth(loomNo);
    setData(res.data || []);
  };

  return (
    <div className="card">
      <button onClick={loadData}>Load Current Month</button>
      <table>
        <thead>
          <tr>
            <th>From</th>
            <th>To</th>
            <th>Price</th>
          </tr>
        </thead>
        <tbody>
          {data.map((r, i) => (
            <tr key={i}>
              <td>{r.saree_from}</td>
              <td>{r.saree_to}</td>
              <td>{r.price}</td>
            </tr>
          ))}
        </tbody>
      </table>
    </div>
  );
}
