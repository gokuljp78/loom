import { useEffect, useState } from "react";
import { getAllLoomMonths } from "../api/loom";
import "./Allmonthpage.css";

export default function LoomMonth() {
  const [data, setData] = useState([]);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState("");

  useEffect(() => {
    async function fetchData() {
      try {
        const res = await getAllLoomMonths();
        setData(res);
      } catch (err) {
        setError("Failed to load loom data");
      } finally {
        setLoading(false);
      }
    }
    fetchData();
  }, []);

  if (loading) return <p className="info">Loading...</p>;
  if (error) return <p className="error">{error}</p>;

  return (
    <div className="loom-container">
      <h2>Loom Monthly Production</h2>

      <table>
        <thead>
          <tr>
            <th>Loom No</th>
            <th>Month</th>
            <th>Start Date</th>
            <th>Total Sarees</th>
            <th>Status</th>
          </tr>
        </thead>
        <tbody>
          {data.map((item) => (
            <tr key={item.id}>
              <td>{item.loom_no}</td>
              <td>{item.month}</td>
              <td>
                {item.start_date !== "0001-01-01T00:00:00Z"
                  ? new Date(item.start_date).toLocaleDateString()
                  : "-"}
              </td>
              <td>{item.total_sarees}</td>
              <td>
                {item.end_date === null ? (
                  <span className="active">Active</span>
                ) : (
                  <span className="closed">Closed</span>
                )}
              </td>
            </tr>
          ))}
        </tbody>
      </table>
    </div>
  );
}
