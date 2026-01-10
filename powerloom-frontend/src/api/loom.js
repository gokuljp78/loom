const BASE_URL = " https://9663d8f076d4.ngrok-free.app";

function authHeader() {
  return {
    "Content-Type": "application/json",
    "Authorization": `Bearer ${localStorage.getItem("token")}`,
  };
}

/* ---------------- Looms ---------------- */

export async function getLooms() {
  const res = await fetch(`${BASE_URL}/looms`, {
    headers: authHeader(),
  });
  return res.json(); // { looms: [...] }
}

/* ---------------- Loom Month ---------------- */

export async function startMonth(data) {
  const res = await fetch(`${BASE_URL}/manager/loom/start-month`, {
    method: "POST",
    headers: authHeader(),
    body: JSON.stringify(data),
  });
  return res.json();
}

export async function getCurrentMonth(loomNo) {
  const res = await fetch(`${BASE_URL}/manager/loom/current/${loomNo}`, {
    headers: authHeader(),
  });
  return res.json(); // { id, month, year, loom_no }
}

/* ---------------- Price Slabs ---------------- */

export async function getPriceSlabs(loomMonthId) {
  const res = await fetch(
    `${BASE_URL}/manager/loom/price-slab/${loomMonthId}`,
    {
      headers: authHeader(),
    }
  );
  return res.json(); // [{ from, to, price }]
}

export async function addPriceSlab(data) {
  const res = await fetch(`${BASE_URL}/manager/loom/price-slab`, {
    method: "POST",
    headers: authHeader(),
    body: JSON.stringify(data),
  });
  return res.json();
}
export async function getLoomMonths() {
  const res = await fetch(`${BASE_URL}/manager/loom/months`, {
    headers: authHeader(),
  });
  return res.json();
}
export async function getLoomMonthDetails(id) {
  const res = await fetch(
    `${BASE_URL}/manager/loom/month/${id}/details`,
    {
      headers: authHeader(),
    }
  );

  if (res.status === 404) {
    return null; // loom month not found
  }

  if (!res.ok) {
    throw new Error("Failed to fetch loom month details");
  }

  return res.json();
}
export async function getAllLoomMonths() {
  const res = await fetch(`${BASE_URL}/manager/loom/months`, {
    headers: authHeader(),
  });
  return res.json();
}
