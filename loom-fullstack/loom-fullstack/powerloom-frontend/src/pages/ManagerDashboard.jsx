import { useCallback, useEffect, useMemo, useState } from "react";
import { Link } from "react-router-dom";
import { consumeManagerScroll, scrollToManagerSection } from "../utils/managerScroll";
import {
  getManagerDashboard,
  addWarp,
  scheduleUpcomingWarp,
  activateUpcomingWarp,
  updateWarpCapacity,
  getPendingWorkerRegistrations,
  admitWorker,
  rejectWorkerRegistration,
} from "../api/manager";
import {
  getPendingRequests,
  approveRequest,
  rejectRequest,
} from "../api/requests";
import "./ManagerDashboard.css";

export default function ManagerDashboard() {
  const [data, setData] = useState(null);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState("");
  const [msg, setMsg] = useState("");

  const [warpForm, setWarpForm] = useState({
    loom_no: "",
    warp_total: "",
    month_start: "",
    price: "",
  });
  const [editLoom, setEditLoom] = useState(null);
  const [editCapacity, setEditCapacity] = useState("");
  const [pendingRequests, setPendingRequests] = useState([]);
  const [pendingWorkers, setPendingWorkers] = useState([]);
  const [rejectId, setRejectId] = useState(null);
  const [rejectRemarks, setRejectRemarks] = useState("");

  const load = useCallback(() => {
    setLoading(true);
    setError("");
    getManagerDashboard()
      .then((dash) => {
        setData(dash);
        return getPendingRequests().catch(() => []);
      })
      .then((pending) => {
        setPendingRequests(Array.isArray(pending) ? pending : []);
        return getPendingWorkerRegistrations().catch(() => []);
      })
      .then((workers) => {
        setPendingWorkers(Array.isArray(workers) ? workers : []);
      })
      .catch((err) => {
        setError(err.response?.data?.error || err.message);
        setPendingRequests([]);
        setPendingWorkers([]);
      })
      .finally(() => setLoading(false));
  }, []);

  useEffect(() => {
    load();
  }, [load]);

  useEffect(() => {
    if (loading) return;
    const pending = consumeManagerScroll();
    const hashId =
      pending || (typeof window !== "undefined" ? window.location.hash.replace("#", "") : "");
    if (!hashId) return;
    const tryScroll = (attempts = 0) => {
      if (scrollToManagerSection(hashId) || attempts > 10) return;
      setTimeout(() => tryScroll(attempts + 1), 100);
    };
    setTimeout(() => tryScroll(), 150);
  }, [loading]);

  const looms = data?.looms ?? [];
  const selectedRenewLoom = useMemo(
    () => looms.find((l) => String(l.loom_no) === String(warpForm.loom_no)),
    [looms, warpForm.loom_no]
  );

  const warpPayload = () => ({
    loom_no: parseInt(warpForm.loom_no, 10),
    warp_total: parseInt(warpForm.warp_total, 10),
    month_start: warpForm.month_start || undefined,
    price: warpForm.price ? parseInt(warpForm.price, 10) : 1,
  });

  const handleStartFirstWarp = async (e) => {
    e.preventDefault();
    setMsg("");
    try {
      const res = await addWarp(warpPayload());
      setMsg(res.message || "Warp started.");
      setWarpForm({ loom_no: "", warp_total: "", month_start: "", price: "" });
      load();
    } catch (err) {
      setMsg(err.response?.data?.error || err.message);
    }
  };

  const handleScheduleUpcoming = async (e) => {
    e.preventDefault();
    setMsg("");
    if (!selectedRenewLoom?.has_active_warp) {
      setMsg("Select a loom with an active warp.");
      return;
    }
    try {
      const res = await scheduleUpcomingWarp(warpPayload());
      setMsg(res.message || "Upcoming warp scheduled.");
      load();
    } catch (err) {
      setMsg(err.response?.data?.error || err.message);
    }
  };

  const handleActivateUpcoming = async () => {
    setMsg("");
    const loomNo = parseInt(warpForm.loom_no, 10);
    if (!selectedRenewLoom?.can_activate_upcoming) return;
    if (
      !window.confirm(
        `Activate upcoming warp on Loom ${loomNo}?\n\n` +
          `Current warp is complete (${selectedRenewLoom.total_woven}/${selectedRenewLoom.warp_total}).\n` +
          `New warp capacity: ${selectedRenewLoom.upcoming_warp_total} sarees.`
      )
    ) {
      return;
    }
    try {
      const res = await activateUpcomingWarp(loomNo);
      setMsg(res.message || "Upcoming warp activated.");
      setWarpForm({ loom_no: "", warp_total: "", month_start: "", price: "" });
      load();
    } catch (err) {
      setMsg(err.response?.data?.error || err.message);
    }
  };

  const handleEditCapacity = async (loomNo) => {
    setMsg("");
    const cap = parseInt(editCapacity, 10);
    try {
      await updateWarpCapacity(loomNo, cap);
      setMsg(`Loom ${loomNo} capacity updated to ${cap}.`);
      setEditLoom(null);
      load();
    } catch (err) {
      setMsg(err.response?.data?.error || err.message);
    }
  };

  const handleApprove = async (id) => {
    setMsg("");
    try {
      await approveRequest(id);
      setMsg("Approved — added to production count.");
      load();
    } catch (err) {
      setMsg(err.response?.data?.error || err.message);
    }
  };

  const handleAdmitWorker = async (workerId) => {
    setMsg("");
    try {
      await admitWorker(workerId);
      setMsg("Worker admitted — they can submit weave counts.");
      load();
    } catch (err) {
      setMsg(err.response?.data?.error || err.message);
    }
  };

  const handleRejectWorker = async (workerId) => {
    setMsg("");
    try {
      await rejectWorkerRegistration(workerId);
      setMsg("Registration rejected.");
      load();
    } catch (err) {
      setMsg(err.response?.data?.error || err.message);
    }
  };

  const handleReject = async (e) => {
    e.preventDefault();
    if (!rejectRemarks.trim()) {
      setMsg("Remarks are required when rejecting.");
      return;
    }
    setMsg("");
    try {
      await rejectRequest(rejectId, rejectRemarks.trim());
      setMsg("Rejected — remarks sent to worker.");
      setRejectId(null);
      setRejectRemarks("");
      load();
    } catch (err) {
      setMsg(err.response?.data?.error || err.message);
    }
  };

  if (loading) return <div className="mgr-page">Loading...</div>;
  if (error) return <div className="mgr-page error">{error}</div>;
  if (!data) return <div className="mgr-page error">Failed to load dashboard.</div>;

  const workersToday = data.workers_today ?? [];
  const pending = pendingRequests ?? [];
  const workerRegs = pendingWorkers ?? [];

  return (
    <div className="mgr-page">
      <div className="mgr-header" id="overview">
        <h1>Manager</h1>
        <p>Loom warp counts · worker today weaving</p>
      </div>

      {msg && <div className="mgr-msg">{msg}</div>}

      <section id="looms" className="mgr-section mgr-anchor">
        <h2>Looms — current warp</h2>
        <div className="mgr-loom-grid">
          {looms.map((l) => (
            <div key={l.loom_id} className={`mgr-loom-card ${!l.has_active_warp ? "inactive" : ""}`}>
              <div className="mgr-loom-title">Loom {l.loom_no}</div>
              {!l.has_active_warp ? (
                <p className="mgr-muted">No active warp</p>
              ) : (
                <>
                  <div className="mgr-count-row">
                    <span>Woven</span>
                    <strong>{l.total_woven}</strong>
                  </div>
                  <div className="mgr-count-row">
                    <span>Capacity</span>
                    <strong>{l.warp_total}</strong>
                  </div>
                  {(l.pending_count ?? 0) > 0 && (
                    <div className="mgr-count-row">
                      <span>Awaiting approval</span>
                      <strong>{l.pending_count}</strong>
                    </div>
                  )}
                  <div className="mgr-count-row highlight">
                    <span>Remaining</span>
                    <strong>{l.remaining} left</strong>
                  </div>
                  {l.has_upcoming_warp && (
                    <div className="mgr-count-row upcoming">
                      <span>Upcoming warp</span>
                      <strong>{l.upcoming_warp_total} sarees</strong>
                    </div>
                  )}
                  <p className="mgr-hint">
                    Remaining drops when you approve weave requests.
                    {l.has_upcoming_warp && !l.can_activate_upcoming &&
                      " Upcoming warp activates when current is complete."}
                  </p>
                  {editLoom === l.loom_no ? (
                    <div className="mgr-edit-row">
                      <input
                        type="number"
                        min={l.min_editable_capacity}
                        value={editCapacity}
                        onChange={(e) => setEditCapacity(e.target.value)}
                        placeholder={`Min ${l.min_editable_capacity}`}
                      />
                      <button type="button" onClick={() => handleEditCapacity(l.loom_no)}>
                        Save
                      </button>
                      <button type="button" className="secondary" onClick={() => setEditLoom(null)}>
                        Cancel
                      </button>
                    </div>
                  ) : (
                    <button
                      type="button"
                      className="mgr-btn-small"
                      onClick={() => {
                        setEditLoom(l.loom_no);
                        setEditCapacity(String(l.warp_total));
                      }}
                    >
                      Edit capacity
                    </button>
                  )}
                  <p className="mgr-hint">
                    Min editable: {l.min_editable_capacity}
                    {l.total_woven > 0 && " (cannot go below woven)"}
                  </p>
                </>
              )}
            </div>
          ))}
        </div>
      </section>

      <section id="workers" className="mgr-section mgr-anchor">
        <h2>Workers — today&apos;s weave</h2>
        <p className="mgr-muted" style={{ marginBottom: "1rem" }}>
          Workers register on the site; admit them under &quot;Admit workers&quot; before they can submit counts.
        </p>
        <div className="mgr-table-wrap">
          <table className="mgr-table">
            <thead>
              <tr>
                <th>Worker</th>
                <th>Today total</th>
                <th>Loom(s)</th>
                <th></th>
              </tr>
            </thead>
            <tbody>
              {workersToday.length === 0 ? (
                <tr>
                  <td colSpan={4} className="empty">No workers</td>
                </tr>
              ) : (
                workersToday.map((w) => (
                  <tr key={w.id}>
                    <td>{w.name}</td>
                    <td>{w.today_total}</td>
                    <td>
                      {w.looms?.length
                        ? w.looms.map((l) => `Loom ${l.loom_no}: ${l.count}`).join(", ")
                        : "—"}
                    </td>
                    <td>
                      <Link
                        to={`/manager/worker-performance/${w.id}`}
                        className="mgr-link-btn"
                      >
                        Chart
                      </Link>
                    </td>
                  </tr>
                ))
              )}
            </tbody>
          </table>
        </div>
      </section>

      <section id="add-warp" className="mgr-section mgr-form-section mgr-anchor">
        <h2>Upcoming warp</h2>
        <p className="mgr-muted" style={{ marginBottom: "1rem" }}>
          Schedule the next warp while the current one is running (e.g. 30/40). When the current
          warp is fully woven (40/40), activate the upcoming warp (e.g. 50).
        </p>

        <label className="mgr-field-label">Loom</label>
        <select
          value={warpForm.loom_no}
          onChange={(e) => setWarpForm({ ...warpForm, loom_no: e.target.value })}
          className="mgr-select"
          style={{ marginBottom: "1rem", width: "100%" }}
        >
          <option value="">Select loom</option>
          {looms.map((l) => (
            <option key={l.loom_no} value={l.loom_no}>
              Loom {l.loom_no}
              {!l.has_active_warp
                ? " — no active warp"
                : ` — ${l.total_woven}/${l.warp_total} woven`}
              {l.has_upcoming_warp ? ` · upcoming ${l.upcoming_warp_total}` : ""}
            </option>
          ))}
        </select>

        {selectedRenewLoom?.has_active_warp && (
          <div
            className={`mgr-renew-summary ${selectedRenewLoom.can_activate_upcoming ? "ready" : "blocked"}`}
          >
            <strong>Current — Loom {selectedRenewLoom.loom_no}</strong>
            <span>
              {selectedRenewLoom.total_woven}/{selectedRenewLoom.warp_total} woven ·{" "}
              {selectedRenewLoom.remaining} remaining
            </span>
            {selectedRenewLoom.has_upcoming_warp ? (
              <span className="mgr-renew-status upcoming-line">
                <strong>Upcoming:</strong> {selectedRenewLoom.upcoming_warp_total} sarees
                {selectedRenewLoom.can_activate_upcoming
                  ? " — ready to activate"
                  : ` — activates when ${selectedRenewLoom.warp_total}/${selectedRenewLoom.warp_total} complete`}
              </span>
            ) : (
              <span className="mgr-renew-status">
                Schedule the next warp capacity below (available while current warp runs).
              </span>
            )}
          </div>
        )}

        <form className="mgr-form" onSubmit={handleScheduleUpcoming}>
          <input
            type="number"
            placeholder="Upcoming warp capacity (e.g. 50)"
            min={1}
            value={warpForm.warp_total}
            onChange={(e) => setWarpForm({ ...warpForm, warp_total: e.target.value })}
            required
            disabled={!selectedRenewLoom?.has_active_warp}
          />
          <input
            type="date"
            value={warpForm.month_start}
            onChange={(e) => setWarpForm({ ...warpForm, month_start: e.target.value })}
            disabled={!selectedRenewLoom?.has_active_warp}
          />
          <input
            type="number"
            placeholder="Price per saree"
            min={1}
            value={warpForm.price}
            onChange={(e) => setWarpForm({ ...warpForm, price: e.target.value })}
            disabled={!selectedRenewLoom?.has_active_warp}
          />
          <button type="submit" disabled={!selectedRenewLoom?.has_active_warp}>
            Save upcoming warp
          </button>
        </form>

        {selectedRenewLoom?.can_activate_upcoming && (
          <button
            type="button"
            className="mgr-activate-upcoming"
            onClick={handleActivateUpcoming}
          >
            Activate upcoming warp ({selectedRenewLoom.upcoming_warp_total} sarees)
          </button>
        )}

        {!selectedRenewLoom?.has_active_warp && warpForm.loom_no && (
          <form className="mgr-form" onSubmit={handleStartFirstWarp} style={{ marginTop: "1rem" }}>
            <p className="mgr-muted">This loom has no warp — start the first one:</p>
            <button type="submit">Start first warp</button>
          </form>
        )}
      </section>

      <section id="admit-workers" className="mgr-section mgr-anchor">
        <h2>Admit workers</h2>
        <p className="mgr-muted" style={{ marginBottom: "1rem" }}>
          New worker registrations appear here. Admit a worker so they can submit weave counts.
        </p>
        {workerRegs.length === 0 ? (
          <p className="mgr-empty">No pending worker registrations.</p>
        ) : (
          <div className="mgr-table-wrap">
            <table className="mgr-table">
              <thead>
                <tr>
                  <th>Name</th>
                  <th>Username</th>
                  <th>Registered</th>
                  <th>Actions</th>
                </tr>
              </thead>
              <tbody>
                {workerRegs.map((w) => (
                  <tr key={w.worker_id}>
                    <td>{w.name}</td>
                    <td>{w.username}</td>
                    <td>{w.created_at}</td>
                    <td className="mgr-actions">
                      <button
                        type="button"
                        className="mgr-link-btn"
                        onClick={() => handleAdmitWorker(w.worker_id)}
                      >
                        Admit
                      </button>
                      <button
                        type="button"
                        className="mgr-btn-small"
                        onClick={() => handleRejectWorker(w.worker_id)}
                      >
                        Reject
                      </button>
                    </td>
                  </tr>
                ))}
              </tbody>
            </table>
          </div>
        )}
      </section>

      <section id="approve-requests" className="mgr-section mgr-anchor">
        <h2>Approve weave requests</h2>
        <p className="mgr-muted" style={{ marginBottom: "1rem" }}>
          Workers submit counts here. Approve to add to production, or reject with remarks.
        </p>
        {pending.length === 0 ? (
          <p className="mgr-empty">No pending requests.</p>
        ) : (
          <div className="mgr-table-wrap">
            <table className="mgr-table">
              <thead>
                <tr>
                  <th>Worker</th>
                  <th>Date</th>
                  <th>Loom</th>
                  <th>Count</th>
                  <th>Actions</th>
                </tr>
              </thead>
              <tbody>
                {pending.map((r) => (
                  <tr key={r.id}>
                    <td>{r.worker_name}</td>
                    <td>{r.production_date}</td>
                    <td>{r.loom_no}</td>
                    <td>{r.saree_count}</td>
                    <td className="mgr-actions">
                      <button
                        type="button"
                        className="mgr-link-btn"
                        onClick={() => handleApprove(r.id)}
                      >
                        Approve
                      </button>
                      <button
                        type="button"
                        className="mgr-btn-small"
                        onClick={() => {
                          setRejectId(r.id);
                          setRejectRemarks("");
                        }}
                      >
                        Reject
                      </button>
                    </td>
                  </tr>
                ))}
              </tbody>
            </table>
          </div>
        )}
        {rejectId && (
          <form className="mgr-form reject-form" onSubmit={handleReject}>
            <label>Rejection remarks (sent to worker)</label>
            <textarea
              value={rejectRemarks}
              onChange={(e) => setRejectRemarks(e.target.value)}
              placeholder="Reason for rejection..."
              required
              rows={3}
            />
            <button type="submit">Confirm reject</button>
            <button
              type="button"
              className="mgr-btn-small secondary"
              onClick={() => setRejectId(null)}
            >
              Cancel
            </button>
          </form>
        )}
      </section>
    </div>
  );
}
