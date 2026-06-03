import { useEffect, useState } from "react";
import { getCurrentLoomMonth, getPriceSlabs } from "../api/loom";
import AddPriceSlab from "./AddPriceSlab";

export default function PriceSlabManager({ loomNo }) {
  const [loomMonth, setLoomMonth] = useState(null);
  const [slabs, setSlabs] = useState([]);

  useEffect(() => {
    if (!loomNo) return;

    getCurrentLoomMonth(loomNo).then(setLoomMonth);
  }, [loomNo]);

  useEffect(() => {
    if (!loomMonth?.id) return;

    getPriceSlabs(loomMonth.id).then(setSlabs);
  }, [loomMonth]);

  if (!loomNo) return <p>Select a loom</p>;
  if (!loomMonth) return <p>No active month for Loom {loomNo}</p>;

  return (
    <div className="slab-container">
      <h3>
        Loom {loomNo} – {loomMonth.month} {loomMonth.year}
      </h3>

      {slabs.length > 0 && (
        <table>
          <thead>
            <tr>
              <th>From</th>
              <th>To</th>
              <th>Price</th>
            </tr>
          </thead>
          <tbody>
            {slabs.map((s, i) => (
              <tr key={i}>
                <td>{s.from}</td>
                <td>{s.to}</td>
                <td>₹{s.price}</td>
              </tr>
            ))}
          </tbody>
        </table>
      )}

      <AddPriceSlab
  loomMonthId={loomMonth.id}
  onSuccess={() =>
    getPriceSlabs(loomMonth.id).then(setSlabs)
  }
/>
    </div>
  );
}
