import { useEffect, useState } from "react";
import "./LoomPriceSplit.css";

export default function LoomPriceSplit() {
  const workerId = localStorage.getItem("workerId");

  const [data, setData] = useState([]);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState("");

  useEffect(() => {
    fetch(` https://9663d8f076d4.ngrok-free.app/worker/production/${workerId}/loom-price-split`)
      .then((res) => {
        if (!res.ok) throw new Error("Failed to fetch data");
        return res.json();
      })
      .then((result) => {
        setData(result);
        setLoading(false);
      })
      .catch((err) => {
        setError(err.message);
        setLoading(false);
      });
  }, []);

  if (loading) return <div className="dark-page">Loading...</div>;
  if (error) return <div className="dark-page error">{error}</div>;

  return (
    <div className="dark-page">
      <h2>Loom Production & Price Split</h2>

      {data.map((loom, index) => (
        <div key={index} className="loom-card">
          <div className="loom-header">
            <span>Loom No: <b>{loom.loom_id} </b></span>
            <span>Total Saree: <b>{loom.total_saree} </b></span>
            <span>Month: <b>{loom.month_start} to {loom.month_end || "Present"}</b></span>
          </div>

          <table className="dark-table">
            <thead>
              <tr>
                <th>Range</th>
                <th>Count</th>
                <th>Price / Saree</th>
                <th>Amount</th>
              </tr>
            </thead>
            <tbody>
              {loom.slab_breakup.map((slab, i) => (
                <tr key={i}>
                  <td>{slab.range}</td>
                  <td>{slab.count}</td>
                  <td>₹{slab.price}</td>
                  <td className="amount">₹{slab.amount}</td>
                </tr>
              ))}
            </tbody>
          </table>

          <div className="total-amount">
            Total Amount: ₹{loom.total_amount}
          </div>
        </div>
      ))}
    </div>
  );
}
