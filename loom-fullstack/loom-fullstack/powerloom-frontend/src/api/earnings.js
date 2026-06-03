import api from "./axios";

export async function getMyEarnings() {
  const res = await api.get("/worker/earnings");
  return res.data;
}
