import { useEffect, useState } from "react";
import LoomMonthSelector from "../components/LoomMonthSelector";
import AddPriceSlab from "../components/AddPriceSlab";
import { getLoomMonthDetails, startMonth, getLoomMonths } from "../api/loom";

export default function PriceSlabPage() {
  const [loomMonthId, setLoomMonthId] = useState(null);
  const [details, setDetails] = useState(null);
  const [notFound, setNotFound] = useState(false);
  const [newMonthDate, setNewMonthDate] = useState("");
  const [allMonths, setAllMonths] = useState([]);

  const loadDetails = async (id) => {
    try {
      const data = await getLoomMonthDetails(id);
      if (!data) {
        setNotFound(true);
        setDetails(null);
        return;
      }
      setDetails(data);
      setNotFound(false);
    } catch (err) {
      console.error(err);
      setNotFound(true);
      setDetails(null);
    }
  };

  const loadAllMonths = async () => {
    try {
      const months = await getLoomMonths();
      setAllMonths(Array.isArray(months) ? months : []);
    } catch (err) {
      console.error(err);
    }
  };

  useEffect(() => {
    if (loomMonthId) loadDetails(loomMonthId);
  }, [loomMonthId]);

  useEffect(() => {
    loadAllMonths();
  }, []);

  const handleStartNewMonth = async () => {
    if (!details?.loom_month?.loom_no || !newMonthDate) {
      return alert("Select loom and date");
    }

    try {
      await startMonth({
        loom_no: details.loom_month.loom_no,
        start_date: newMonthDate,
      });

      alert("New month started. Previous month closed.");
      setNewMonthDate("");
      loadDetails(loomMonthId);
      loadAllMonths();
    } catch (err) {
      console.error(err);
      alert("Failed to start new month");
    }
  };

  return (
    <div>
      <h2>Select Loom Month</h2>
      <LoomMonthSelector onSelect={setLoomMonthId} />

      {notFound && (
        <div className="card error">
          <p>No active month found for this loom.</p>
        </div>
      )}

      {details && (
        <>
          <div className="card">
            <h3>Loom {details?.loom_month?.loom_no ?? "-"}</h3>
            <p>Month: {details?.loom_month?.month ?? "-"}</p>
            <p>
              Start Date:{" "}
              {details?.loom_month?.start_date
                ? new Date(details.loom_month.start_date).toLocaleDateString()
                : "-"}
            </p>
            <p>
              End Date:{" "}
              {details?.loom_month?.end_date
                ? new Date(details.loom_month.end_date).toLocaleDateString()
                : "Ongoing"}
            </p>
            <p>Total Sarees: {details?.loom_month?.total_sarees ?? 0}</p>
          </div>

          <div className="card">
            <h3>Price Slabs</h3>
            {(!details?.price_slabs || details.price_slabs.length === 0) ? (
              <p>No price slabs added</p>
            ) : (
              <table>
                <thead>
                  <tr>
                    <th>From</th>
                    <th>To</th>
                    <th>Price</th>
                  </tr>
                </thead>
                <tbody>
                  {details.price_slabs.map((s) => (
                    <tr key={s.id}>
                      <td>{s.from}</td>
                      <td>{s.to}</td>
                      <td>₹{s.price}</td>
                    </tr>
                  ))}
                </tbody>
              </table>
            )}
          </div>

          {!details?.loom_month?.end_date && (
            <AddPriceSlab
              loomMonthId={loomMonthId}
              onSuccess={() => loadDetails(loomMonthId)}
            />
          )}

          <div className="card">
            <h3>Start New Month</h3>
            <input
              type="date"
              value={newMonthDate}
              onChange={(e) => setNewMonthDate(e.target.value)}
            />
            <button onClick={handleStartNewMonth}>Start New Month</button>
          </div>
        </>
      )}

      {allMonths.length > 0 && (
        <div className="card">
          <h3>All Loom Months</h3>
          <table>
            <thead>
              <tr>
                <th>Loom No</th>
                <th>Month</th>
                <th>Start Date</th>
                <th>End Date</th>
                <th>Total Sarees</th>
              </tr>
            </thead>
            <tbody>
              {allMonths.map((m) => (
                <tr key={m.id}>
                  <td>{m.loom_no}</td>
                  <td>{m.month}</td>
                  <td>{m.start_date ? new Date(m.start_date).toLocaleDateString() : "-"}</td>
                  <td>{m.end_date ? new Date(m.end_date).toLocaleDateString() : "Ongoing"}</td>
                  <td>{m.total_sarees ?? 0}</td>
                </tr>
              ))}
            </tbody>
          </table>
        </div>
      )}
    </div>
  );
}
