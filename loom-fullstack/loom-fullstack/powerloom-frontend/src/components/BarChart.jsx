import "./BarChart.css";

export default function BarChart({
  data,
  labelKey,
  valueKey,
  valueLabel = "",
  formatValue = (v) => v,
  color = "#6366f1",
}) {
  if (!data?.length) {
    return <p className="chart-empty">No data to display.</p>;
  }

  const max = Math.max(...data.map((d) => d[valueKey] || 0), 1);

  return (
    <div className="bar-chart">
      <div className="bar-chart-bars">
        {data.map((item, i) => {
          const val = item[valueKey] || 0;
          const height = Math.max((val / max) * 100, val > 0 ? 4 : 0);
          return (
            <div key={i} className="bar-chart-col" title={`${item[labelKey]}: ${formatValue(val)}`}>
              <span className="bar-chart-val">{formatValue(val)}</span>
              <div
                className="bar-chart-bar"
                style={{ height: `${height}%`, background: color }}
              />
              <span className="bar-chart-label">{item[labelKey]}</span>
            </div>
          );
        })}
      </div>
      {valueLabel && <p className="bar-chart-caption">{valueLabel}</p>}
    </div>
  );
}
