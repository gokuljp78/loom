import { useEffect, useState, useMemo } from "react";
import {
  getWorkerStatus,
  getLoomAvailability,
  submitProductionRequest,
  getMyProductionRequests,
} from "../api/requests";
import "./Production_count.css";

const statusLabel = {
  pending: "Pending approval",
  approved: "Approved",
  rejected: "Rejected",
};

const admissionMessages = {
  pending:
    "Your account is waiting for manager approval. You cannot submit weave counts until a manager admits you.",
  rejected:
    "Your registration was not approved. Contact your manager if you think this is a mistake.",
};

export default function Production_count() {
  const [loomNo, setLoomNo] = useState("");
  const [productionDate, setProductionDate] = useState("");
  const [sareeCount, setSareeCount] = useState("");
  const [message, setMessage] = useState("");
  const [requests, setRequests] = useState([]);
  const [looms, setLooms] = useState([]);
  const [loading, setLoading] = useState(true);
  const [canSubmit, setCanSubmit] = useState(false);
  const [admissionStatus, setAdmissionStatus] = useState("");

  const selectedLoom = useMemo(
    () => looms.find((l) => String(l.loom_no) === String(loomNo)),
    [looms, loomNo]
  );

  const availableToSubmit = selectedLoom
    ? Math.max(
        0,
        selectedLoom.warp_total -
          selectedLoom.total_woven -
          selectedLoom.pending_count
      )
    : 0;

  const loadRequests = () => {
    getMyProductionRequests()
      .then(setRequests)
      .catch(() => setRequests([]));
  };

  const loadLooms = () =>
    getLoomAvailability()
      .then((list) => {
        setLooms(Array.isArray(list) ? list : []);
        if (list?.length && !loomNo) {
          const first = list.find((l) => l.can_submit);
          if (first) setLoomNo(String(first.loom_no));
        }
      })
      .catch(() => setLooms([]));

  useEffect(() => {
    Promise.all([
      getWorkerStatus()
        .then((s) => {
          setCanSubmit(!!s.can_submit);
          setAdmissionStatus(s.admission_status || "");
          if (s.admission_status) {
            localStorage.setItem("admissionStatus", s.admission_status);
          }
        })
        .catch(() => {
          const stored = localStorage.getItem("admissionStatus");
          setAdmissionStatus(stored || "");
          setCanSubmit(stored === "admitted");
        }),
      loadLooms(),
    ]).finally(() => {
      setLoading(false);
      loadRequests();
    });
  }, []);

  const handleLoomChange = (e) => {
    setLoomNo(e.target.value);
    setSareeCount("");
    setMessage("");
  };

  const handleSubmit = async (e) => {
    e.preventDefault();
    setMessage("");
    if (!canSubmit) {
      setMessage(
        admissionMessages[admissionStatus] ||
          "You are not approved to submit counts yet."
      );
      return;
    }
    if (!loomNo) {
      setMessage("Please select a loom.");
      return;
    }
    const count = parseInt(sareeCount, 10);
    if (!selectedLoom?.can_submit) {
      setMessage("This loom has no remaining capacity or no active warp.");
      return;
    }
    if (count > availableToSubmit) {
      setMessage(
        `Only ${availableToSubmit} sarees can be submitted on Loom ${selectedLoom.loom_no} (capacity reduces when manager approves).`
      );
      return;
    }
    try {
      const res = await submitProductionRequest({
        loom_no: parseInt(loomNo, 10),
        saree_count: count,
        production_date: productionDate || undefined,
      });
      setMessage(res.message || "Submitted for approval.");
      setSareeCount("");
      loadRequests();
      loadLooms();
    } catch (err) {
      setMessage(err.response?.data?.error || err.message);
    }
  };

  const admissionBanner =
    admissionStatus && admissionStatus !== "admitted"
      ? admissionMessages[admissionStatus]
      : null;

  const submitLooms = looms.filter((l) => l.has_active_warp);

  return (
    <div className="production-card">
      <h2>Submit weave count</h2>
      {admissionBanner && (
        <p className="production-warning">{admissionBanner}</p>
      )}
      {canSubmit && (
        <p className="production-hint">
          Select a loom with remaining warp capacity. Your count is sent to the manager for approval.
        </p>
      )}

      <form onSubmit={handleSubmit}>
        <label className="production-label" htmlFor="loom-select">
          Loom
        </label>
        <select
          id="loom-select"
          value={loomNo}
          onChange={handleLoomChange}
          required
          disabled={!canSubmit || submitLooms.length === 0}
          className="production-select"
        >
          <option value="">
            {submitLooms.length === 0
              ? "No looms with active warp"
              : "Select loom"}
          </option>
          {looms.map((l) => (
            <option
              key={l.loom_no}
              value={l.loom_no}
              disabled={!l.can_submit}
            >
              Loom {l.loom_no}
              {l.has_active_warp
                ? ` — ${l.remaining} left after approval (cap ${l.warp_total}, woven ${l.total_woven}${l.pending_count > 0 ? `, ${l.pending_count} awaiting approval` : ""})`
                : " — no active warp"}
            </option>
          ))}
        </select>

        {selectedLoom && (
          <p className="production-loom-info">
            {selectedLoom.can_submit ? (
              <>
                <strong>{availableToSubmit}</strong> can be submitted now on Loom{" "}
                {selectedLoom.loom_no}. After approval,{" "}
                <strong>{selectedLoom.remaining}</strong> will remain (capacity{" "}
                {selectedLoom.warp_total}, woven {selectedLoom.total_woven}
                {selectedLoom.pending_count > 0
                  ? `, ${selectedLoom.pending_count} awaiting approval`
                  : ""}
                ).
              </>
            ) : (
              <>No remaining capacity on this loom.</>
            )}
          </p>
        )}

        <input
          type="date"
          value={productionDate}
          onChange={(e) => setProductionDate(e.target.value)}
          disabled={!canSubmit}
        />
        <input
          type="number"
          placeholder="Sarees woven"
          value={sareeCount}
          onChange={(e) => setSareeCount(e.target.value)}
          required
          min={1}
          max={availableToSubmit || undefined}
          disabled={!canSubmit || !selectedLoom?.can_submit}
        />
        <button
          type="submit"
          disabled={!canSubmit || !selectedLoom?.can_submit}
        >
          {canSubmit ? "Submit for approval" : "Waiting for manager approval"}
        </button>
      </form>

      {message && <p className="message">{message}</p>}

      <h3>My submissions</h3>
      {loading ? (
        <p>Loading...</p>
      ) : requests.length === 0 ? (
        <p className="production-hint">No submissions yet.</p>
      ) : (
        <table className="production-table">
          <thead>
            <tr>
              <th>Date</th>
              <th>Loom</th>
              <th>Count</th>
              <th>Status</th>
              <th>Manager remarks</th>
            </tr>
          </thead>
          <tbody>
            {requests.map((r) => (
              <tr key={r.id} className={`status-${r.status}`}>
                <td>{r.production_date}</td>
                <td>{r.loom_no}</td>
                <td>{r.saree_count}</td>
                <td>{statusLabel[r.status] || r.status}</td>
                <td>{r.manager_remarks || "—"}</td>
              </tr>
            ))}
          </tbody>
        </table>
      )}
    </div>
  );
}
