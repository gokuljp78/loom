import { useEffect, useState } from "react";
import { Link, useNavigate, useParams } from "react-router-dom";
import BarChart from "../components/BarChart";
import { getWorkersPerformanceList, getWorkerPerformanceChart } from "../api/manager";
import "./WorkerPerformance.css";

export default function WorkerPerformance() {
  const { workerId } = useParams();
  const navigate = useNavigate();
  const [workers, setWorkers] = useState([]);
  const [chart, setChart] = useState(null);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState("");

  useEffect(() => {
    getWorkersPerformanceList()
      .then((list) => {
        setWorkers(list);
        if (!workerId && list.length > 0) {
          navigate(`/manager/worker-performance/${list[0].id}`, { replace: true });
        }
      })
      .catch(() => setWorkers([]));
  }, []);

  useEffect(() => {
    if (!workerId) return;
    setLoading(true);
    setError("");
    getWorkerPerformanceChart(workerId)
      .then(setChart)
      .catch((err) => setError(err.response?.data?.error || err.message))
      .finally(() => setLoading(false));
  }, [workerId]);

  const handleWorkerChange = (e) => {
    const id = e.target.value;
    if (id) navigate(`/manager/worker-performance/${id}`, { replace: true });
  };

  const dailyShort = (chart?.daily ?? []).map((d) => ({
    ...d,
    label: d.date?.slice(5) || d.date,
  }));

  const byLoomData = (chart?.by_loom ?? []).map((l) => ({
    ...l,
    label: `L${l.loom_no}`,
  }));

  if (loading && !chart) return <div className="perf-page">Loading...</div>;
  if (error) return <div className="perf-page error">{error}</div>;

  return (
    <div className="perf-page">
      <Link to="/manager/dashboard#workers" className="perf-back">
        ← Back to dashboard
      </Link>

      <div className="perf-header">
        <h1>Worker performance</h1>
        <select
          className="perf-worker-select"
          value={workerId || ""}
          onChange={handleWorkerChange}
        >
          <option value="">Select worker</option>
          {workers.map((w) => (
            <option key={w.id} value={w.id}>
              {w.name} ({w.total_sarees} sarees)
            </option>
          ))}
        </select>
      </div>

      {chart && (
        <>
          <h2 className="perf-worker-name">{chart.name}</h2>

          <div className="perf-summary">
            <div className="perf-card">
              <span className="perf-label">Total sarees</span>
              <span className="perf-value">{chart.summary.total_sarees}</span>
            </div>
            <div className="perf-card highlight">
              <span className="perf-label">Total earnings</span>
              <span className="perf-value">₹{chart.summary.total_earnings}</span>
            </div>
            <div className="perf-card">
              <span className="perf-label">Active days</span>
              <span className="perf-value">{chart.summary.active_days}</span>
            </div>
            <div className="perf-card">
              <span className="perf-label">Looms worked</span>
              <span className="perf-value">{chart.summary.looms_worked}</span>
            </div>
          </div>

          <section className="perf-chart-section">
            <h3>Daily production (sarees)</h3>
            <BarChart
              data={dailyShort}
              labelKey="label"
              valueKey="saree_count"
              valueLabel="Sarees per day"
              color="#6366f1"
            />
          </section>

          <section className="perf-chart-section">
            <h3>Daily earnings (₹)</h3>
            <BarChart
              data={dailyShort}
              labelKey="label"
              valueKey="earnings"
              valueLabel="Earnings per day"
              formatValue={(v) => `₹${v}`}
              color="#22c55e"
            />
          </section>

          <section className="perf-chart-section">
            <h3>Production by loom</h3>
            <div className="perf-charts-row">
              <div className="perf-chart-half">
                <h4>Sarees</h4>
                <BarChart
                  data={byLoomData}
                  labelKey="label"
                  valueKey="saree_count"
                  color="#8b5cf6"
                />
              </div>
              <div className="perf-chart-half">
                <h4>Earnings</h4>
                <BarChart
                  data={byLoomData}
                  labelKey="label"
                  valueKey="earnings"
                  formatValue={(v) => `₹${v}`}
                  color="#14b8a6"
                />
              </div>
            </div>
          </section>
        </>
      )}
    </div>
  );
}
