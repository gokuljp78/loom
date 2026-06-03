import { API_BASE, authHeaders } from "../config/api";

async function parseJson(res) {
  const data = await res.json();
  if (!res.ok) {
    throw new Error(data.error || "Request failed");
  }
  return data;
}

export async function getLooms() {
  const res = await fetch(`${API_BASE}/looms`, { headers: authHeaders() });
  return parseJson(res);
}

export async function startMonth(data) {
  const res = await fetch(`${API_BASE}/manager/loom/start-month`, {
    method: "POST",
    headers: authHeaders(),
    body: JSON.stringify(data),
  });
  return parseJson(res);
}

export async function getCurrentMonth(loomNo) {
  const res = await fetch(`${API_BASE}/manager/loom/current/${loomNo}`, {
    headers: authHeaders(),
  });
  const json = await parseJson(res);
  const first = json.data?.[0];
  if (!first) return null;
  const start = new Date(first.month_start);
  return {
    id: first.month_id,
    month: start.getMonth() + 1,
    year: start.getFullYear(),
  };
}

export const getCurrentLoomMonth = getCurrentMonth;

export async function getPriceSlabs(loomMonthId) {
  const res = await fetch(`${API_BASE}/manager/loom/price-slab/${loomMonthId}`, {
    headers: authHeaders(),
  });
  return parseJson(res);
}

export async function addPriceSlab(data) {
  const res = await fetch(`${API_BASE}/manager/loom/price-slab`, {
    method: "POST",
    headers: authHeaders(),
    body: JSON.stringify(data),
  });
  return parseJson(res);
}

export async function getLoomMonths() {
  const res = await fetch(`${API_BASE}/manager/loom/months`, {
    headers: authHeaders(),
  });
  return parseJson(res);
}

export async function getLoomMonthDetails(id) {
  const res = await fetch(`${API_BASE}/manager/loom/month/${id}/details`, {
    headers: authHeaders(),
  });
  if (res.status === 404) return null;
  return parseJson(res);
}

export async function getAllLoomMonths() {
  return getLoomMonths();
}
