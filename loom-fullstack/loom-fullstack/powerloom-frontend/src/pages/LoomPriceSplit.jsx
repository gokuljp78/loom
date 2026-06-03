import { useEffect, useState } from "react";
import { getMyEarnings } from "../api/earnings";
import "./LoomPriceSplit.css";

export default function LoomPriceSplit() {
  const [entries, setEntries] = useState([]);
  const [summary, setSummary] = useState(null);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState("");
  const [expandedId, setExpandedId] = useState(null);

  useEffect(() => {
    getMyEarnings()
      .then((data) => {
        setEntries(data.entries ?? []);
        setSummary(data.summary ?? null);
      })
      .catch((err) => {
        setError(err.response?.data?.error || err.message);
        setEntries([]);
      })
      .finally(() => setLoading(false));
  }, []);

  if (loading) return <div className="dark-page">Loading...</div>;
  if (error) return <div className="dark-page error">{error}</div>;

  return (
    <div className="dark-page">
      <h2>My earnings</h2>
      <p className="earnings-hint">
        Each row is a manager-approved weave count. Earnings use the loom price slab for that warp.
      </p>

      {summary && (
        <div className="earnings-summary">
          <span>
            <strong>{summary.entry_count}</strong> approved entries
          </span>
          <span>
            <strong>{summary.total_sarees}</strong> sarees
          </span>
          <span className="earnings-total">
            Total: <strong>₹{summary.total_earnings}</strong>
          </span>
        </div>
      )}

      {entries.length === 0 ? (
        <p className="earnings-empty">
          No earnings yet. Submit weave counts on the production page; after your manager approves
          them, they will appear here with the calculated payment.
        </p>
      ) : (
        <div className="earnings-list">
          {entries.map((e) => (
            <div key={e.production_id} className="earnings-card">
              <div className="earnings-card-header">
                <div>
                  <span className="earnings-loom">Loom {e.loom_no}</span>
                  <span className="earnings-date">{e.production_date}</span>
                </div>
                <div className="earnings-card-right">
                  <span className="earnings-count">{e.saree_count} sarees</span>
                  <span className="earnings-amount">₹{e.amount}</span>
                </div>
              </div>
              <p className="earnings-approved">Approved {e.approved_at}</p>
              {e.slab_breakup?.length > 0 && (
                <>
                  <button
                    type="button"
                    className="earnings-toggle"
                    onClick={() =>
                      setExpandedId(expandedId === e.production_id ? null : e.production_id)
                    }
                  >
                    {expandedId === e.production_id ? "Hide" : "Show"} price breakdown
                  </button>
                  {expandedId === e.production_id && (
                    <table className="dark-table earnings-table">
                      <thead>
                        <tr>
                          <th>Slab range</th>
                          <th>Count</th>
                          <th>₹/saree</th>
                          <th>Amount</th>
                        </tr>
                      </thead>
                      <tbody>
                        {e.slab_breakup.map((slab, i) => (
                          <tr key={i}>
                            <td>{slab.range}</td>
                            <td>{slab.count}</td>
                            <td>₹{slab.price}</td>
                            <td className="amount">₹{slab.amount}</td>
                          </tr>
                        ))}
                      </tbody>
                    </table>
                  )}
                </>
              )}
            </div>
          ))}
        </div>
      )}
    </div>
  );
}
