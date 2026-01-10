import { useState, useEffect } from "react";
import "./Production_count.css";

export default function Production() {
  const [workerID, setWorkerID] = useState("");
  const [loomNo, setLoomNo] = useState(""); // changed from loomMonthID
  const [productionDate, setProductionDate] = useState("");
  const [sareeCount, setSareeCount] = useState("");
  const [message, setMessage] = useState("");
  const [paymentData, setPaymentData] = useState(null);

  // Load worker ID from localStorage on component mount
  useEffect(() => {
    const storedWorkerID = localStorage.getItem("workerId"); // from login
    if (storedWorkerID) setWorkerID(storedWorkerID);
  }, []);

  const handleAddProduction = async (e) => {
    e.preventDefault();
    if (!loomNo) {
      setMessage("Please select a loom number.");
      return;
    }
    try {
      const res = await fetch(" https://9663d8f076d4.ngrok-free.app/manager/production/add", {
        method: "POST",
        headers: { "Content-Type": "application/json" },
        body: JSON.stringify({
          worker_id: parseInt(workerID),
          loom_no: parseInt(loomNo), // send loom_no instead of loom_month_id
          saree_count: parseInt(sareeCount),
          production_date: productionDate,
        }),
      });

      const data = await res.json();
      setMessage(data.message || JSON.stringify(data));
      setSareeCount("");
    } catch (err) {
      setMessage("Error: " + err.message);
    }
  };

  const handleCalculatePayment = async () => {
    if (!workerID || !loomNo) {
      setMessage("Please provide worker ID and loom number.");
      return;
    }

    try {
      const res = await fetch(
        ` https://9663d8f076d4.ngrok-free.app/manager/production/payment/${workerID}?loom_no=${loomNo}`
      );
      const data = await res.json();
      setPaymentData(data);
    } catch (err) {
      setMessage("Error: " + err.message);
    }
  };

  return (
    <div className="production-card">
      <h2>Worker Production</h2>

      <form onSubmit={handleAddProduction}>
        <input
          type="number"
          placeholder="Worker ID"
          value={workerID}
          onChange={(e) => setWorkerID(e.target.value)}
          readOnly
        />
        <input
          type="number"
          placeholder="Loom Number (1-6)"
          value={loomNo}
          onChange={(e) => setLoomNo(e.target.value)}
          required
          min={1}
          max={6}
        />
        <input
          type="date"
          placeholder="Production Date"
          value={productionDate}
          onChange={(e) => setProductionDate(e.target.value)}
          required
        />
        <input
          type="number"
          placeholder="Saree Count"
          value={sareeCount}
          onChange={(e) => setSareeCount(e.target.value)}
          required
        />
        <button type="submit">Add Production</button>
      </form>

      {message && <p className="message">{message}</p>}

      {/* <div className="payment-section">
        <button onClick={handleCalculatePayment}>Calculate Payment</button>

        {paymentData && (
          <div className="payment-data">
            <p>Worker ID: {paymentData.worker_id}</p>
            <p>Total Sarees: {paymentData.total_saree}</p>
            <p>Price per Saree: {paymentData.price_per_saree}</p>
            <p>Total Payment: {paymentData.payment}</p>
            {paymentData.message && <p>{paymentData.message}</p>}
          </div>
        )}
      </div> */}
    </div>
  );
}
