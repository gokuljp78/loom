import { Link } from "react-router-dom";

export default function Sidebar({ open, onClose, role }) {

  const managerMenu = [
    { path: "/fro/loom", label: "Dashboard" },
    { path: "/fro/loom/start-month", label: "Start Month" },
    { path: "/fro/loom/add-slab", label: "Add Price Slab" },
    { path: "/fro/loom/current", label: "Current Month" },
    { path: "/fro/loom/price-split", label: "Total Earnings" },
    { path: "/fro/production_count", label: "Count Add" },
    { path: "/fro/loom/all-months", label: "All Months" },
  ];

  const workerMenu = [
    { path: "/fro/loom/current", label: "Current Month" },
    { path: "/fro/loom/price-split", label: "My Earnings" },
    { path: "/fro/production_count", label: "Add Count" },
  ];

  const menu = role === "manager" ? managerMenu : workerMenu;

  return (
    <>
      <div className={`sidebar ${open ? "open" : ""}`}>
        <h3>Loom Menu</h3>

        {menu.map((item) => (
          <Link
            key={item.path}
            to={item.path}
            onClick={onClose}
          >
            {item.label}
          </Link>
        ))}

        <Link to="/" onClick={onClose}>Logout</Link>
      </div>

      {open && <div className="overlay" onClick={onClose}></div>}
    </>
  );
}
// import { Link } from "react-router-dom";

// export default function Sidebar({ open, onClose }) {
//   return (
//     <>
//       <div className={`sidebar ${open ? "open" : ""}`}>
//         <h3>Loom Menu</h3>

//         <Link to="/loom" onClick={onClose}>Dashboard</Link>
//         <Link to="/loom/start-month" onClick={onClose}>Start Month</Link>
//         <Link to="/loom/add-slab" onClick={onClose}>Add Price Slab</Link>
//         <Link to="/loom/current" onClick={onClose}>Current Month</Link>
//         <Link to="/loom/price-split" onClick={onClose}>Total Earnings</Link>
//         <Link to="/production_count" onClick={onClose}>Count Add</Link>
//         <Link to="/loom/all-months" onClick={onClose}>All Months</Link>
//         <Link to="/" onClick={onClose}>Logout</Link>
//       </div>

//       {open && <div className="overlay" onClick={onClose}></div>}
//     </>
//   );
// }
