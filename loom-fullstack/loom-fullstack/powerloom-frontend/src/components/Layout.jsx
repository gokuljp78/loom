import { useState } from "react";
import Sidebar from "./Sidebar";

export default function Layout() {
  const [open, setOpen] = useState(false);
  const role = localStorage.getItem("role");
  console.log(role); 
  // manager / worker

  return (
    <>
      <Sidebar
        open={open}
        onClose={() => setOpen(false)}
        role={role}
      />
    </>
  );
}
