import { useState } from "react";
import { addPriceSlab } from "../api/loom";
import "./AddPriceSlab.css";

export default function AddPriceSlab({ loomMonthId, onSuccess }) {
  const [form, setForm] = useState({
    from: "",
    to: "",
    price: "",
  });

  const handleSubmit = async () => {
    if (!loomMonthId) {
      alert("Select or start a loom month first");
      return;
    }

    if (
      !form.from ||
      !form.to ||
      !form.price ||
      Number(form.from) > Number(form.to)
    ) {
      alert("Invalid slab range");
      return;
    }

    const res = await addPriceSlab({
      loom_month_id: Number(loomMonthId),
      saree_from: Number(form.from), // ✅ FIX
      saree_to: Number(form.to),     // ✅ FIX
      price: Number(form.price),
    });

    if (!res.error) {
      alert("Price slab added");
      setForm({ from: "", to: "", price: "" });
      onSuccess && onSuccess(); // reload slabs
    } else {
      alert(res.error);
    }
  };

  return (
    <div className="card">
      <input
        type="number"
        placeholder="From"
        value={form.from}
        onChange={e => setForm({ ...form, from: e.target.value })}
      />
      <input
        type="number"
        placeholder="To"
        value={form.to}
        onChange={e => setForm({ ...form, to: e.target.value })}
      />
      <input
        type="number"
        placeholder="Price"
        value={form.price}
        onChange={e => setForm({ ...form, price: e.target.value })}
      />
      <button onClick={handleSubmit}>Add Price Slab</button>
    </div>
  );
}







// import { useState } from "react";
// import { addPriceSlab } from "../api/loom";
// import "./AddPriceSlab.css"; // import the CSS

// export default function AddPriceSlab({ loomMonthId }) {
//   const [form, setForm] = useState({ from: "", to: "", price: "" });

//   const handleSubmit = async () => {
//     if (!loomMonthId) return alert("Select or start a loom month first");
//     const res = await addPriceSlab({
//       loom_month_id: Number(loomMonthId),
//       from: Number(form.from),
//       to: Number(form.to),
//       price: Number(form.price),
//     });
//     if (!res.error) {
//       alert("Price slab added");
//       setForm({ from: "", to: "", price: "" });
//     } else alert(res.error);
//   };

//   return (
//     <div className="card">
//       <input
//         placeholder="From"
//         value={form.from}
//         onChange={e => setForm({ ...form, from: e.target.value })}
//       />
//       <input
//         placeholder="To"
//         value={form.to}
//         onChange={e => setForm({ ...form, to: e.target.value })}
//       />
//       <input
//         placeholder="Price"
//         value={form.price}
//         onChange={e => setForm({ ...form, price: e.target.value })}
//       />
//       <button onClick={handleSubmit}>Add Price Slab</button>
//     </div>
//   );
// }
