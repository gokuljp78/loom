import { useNavigate, useLocation } from "react-router-dom";
import {
  scrollToManagerSection,
  queueManagerScroll,
} from "../utils/managerScroll";

const managerMenu = [
  { sectionId: "", label: "Overview" },
  { sectionId: "looms", label: "Looms & warp count" },
  { sectionId: "workers", label: "Workers today" },
  { path: "/manager/worker-performance", label: "Worker performance" },
  { sectionId: "add-warp", label: "Upcoming warp" },
  { sectionId: "admit-workers", label: "Admit workers" },
  { sectionId: "approve-requests", label: "Approve requests" },
];

const workerMenu = [
  { path: "/fro/production_count", label: "Submit weave count" },
  { path: "/fro/loom/price-split", label: "My earnings" },
];

export default function Sidebar({ open, onClose, role }) {
  const navigate = useNavigate();
  const location = useLocation();
  const isManager = role === "manager";

  const handleLogout = () => {
    localStorage.removeItem("token");
    localStorage.removeItem("role");
    localStorage.removeItem("userId");
    localStorage.removeItem("workerId");
    localStorage.removeItem("username");
    localStorage.removeItem("admissionStatus");
    onClose();
    navigate("/login", { replace: true });
  };

  const handleManagerNav = (sectionId) => {
    onClose();
    const hash = sectionId ? `#${sectionId}` : "";

    if (location.pathname !== "/manager/dashboard") {
      queueManagerScroll(sectionId);
      navigate(`/manager/dashboard${hash}`);
      return;
    }

    navigate(`/manager/dashboard${hash}`, { replace: true });
    setTimeout(() => scrollToManagerSection(sectionId), 80);
  };

  const isManagerActive = (sectionId) => {
    if (location.pathname !== "/manager/dashboard") return false;
    const hash = (location.hash || "").replace("#", "");
    return hash === sectionId;
  };

  return (
    <>
      <div className={`sidebar ${open ? "open" : ""}`}>
        <h3>{isManager ? "Manager" : "Worker"}</h3>

        {isManager
          ? managerMenu.map((item) =>
              item.path ? (
                <button
                  key={item.label}
                  type="button"
                  className={`sidebar-link ${
                    location.pathname.startsWith("/manager/worker-performance") ||
                    location.pathname.includes("/workers/") && location.pathname.includes("/performance")
                      ? "active"
                      : ""
                  }`}
                  onClick={() => {
                    onClose();
                    navigate(item.path);
                  }}
                >
                  {item.label}
                </button>
              ) : (
                <button
                  key={item.label}
                  type="button"
                  className={`sidebar-link ${isManagerActive(item.sectionId) ? "active" : ""}`}
                  onClick={() => handleManagerNav(item.sectionId)}
                >
                  {item.label}
                </button>
              )
            )
          : workerMenu.map((item) => (
              <button
                key={item.path}
                type="button"
                className={`sidebar-link ${
                  location.pathname === item.path ? "active" : ""
                }`}
                onClick={() => {
                  onClose();
                  navigate(item.path);
                }}
              >
                {item.label}
              </button>
            ))}

        <button type="button" className="sidebar-logout" onClick={handleLogout}>
          Logout
        </button>
      </div>
      {open && <div className="overlay" onClick={onClose}></div>}
    </>
  );
}
