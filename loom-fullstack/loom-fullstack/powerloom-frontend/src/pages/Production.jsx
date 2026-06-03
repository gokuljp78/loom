import { useState } from "react";
import api from "../api/axios";
import "./Production.css";

export default function Production() {
    const [date, setDate] = useState(new Date().toISOString().split("T")[0]);
    const [count, setCount] = useState("");
    const [message, setMessage] = useState("");
    const [error, setError] = useState("");


    const handleSubmit = async (e) => {
        e.preventDefault();
        setMessage("");
        setError("");

        try {
            await api.post("/worker/production", {
                date,
                count: parseInt(count, 10),
                token: localStorage.getItem("token"),
            });
            setMessage("Production logged successfully!");
            setCount("");
        } catch (err) {
            setError(err.response?.data?.error || "Failed to log production");
        }
    };

    return (
        <div className="production-page">
            <div className="production-card">
                <div className="production-header">
                    <h2>Daily Production Log</h2>
                </div>

                {message && <div className="success-message">{message}</div>}
                {error && <div className="error-message" style={{ color: '#fca5a5', background: 'rgba(239, 68, 68, 0.1)', padding: '0.75rem', borderRadius: '8px', border: '1px solid rgba(239, 68, 68, 0.2)' }}>{error}</div>}

                <form className="production-form" onSubmit={handleSubmit}>
                    <div className="form-group">
                        <label>Date</label>
                        <input
                            type="date"
                            value={date}
                            onChange={(e) => setDate(e.target.value)}
                            required
                        />
                    </div>

                    <div className="form-group">
                        <label>Saree Count</label>
                        <input
                            type="number"
                            placeholder="Number of sarees woven"
                            value={count}
                            onChange={(e) => setCount(e.target.value)}
                            min="1"
                            required
                        />
                    </div>

                    <button type="submit" className="submit-btn">Submit Production</button>
                </form>
            </div>
        </div>
    );
}
