import { NavLink, useParams } from "react-router-dom";
import "./LoomTabs.css";

export default function LoomTabs() {
  const { loomNo } = useParams();

  return (
    <div className="loom-tabs">
      {[1, 2, 3, 4, 5, 6].map(no => (
        <NavLink
          key={no}
          to={`/loom/${no}`}
          className={loomNo === String(no) ? "active" : ""}
        >
          Loom {no}
        </NavLink>
      ))}
    </div>
  );
}
