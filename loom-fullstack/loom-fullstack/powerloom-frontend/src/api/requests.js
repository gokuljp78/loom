import api from "./axios";

export async function getWorkerStatus() {
  const res = await api.get("/worker/status");
  return res.data;
}

export async function getLoomAvailability() {
  const res = await api.get("/worker/looms/availability");
  return res.data?.looms ?? [];
}

export async function submitProductionRequest(data) {
  const res = await api.post("/worker/production/request", data);
  return res.data;
}

export async function getMyProductionRequests() {
  const res = await api.get("/worker/production/requests");
  return res.data?.requests ?? [];
}

export async function getPendingRequests() {
  const res = await api.get("/manager/production/requests");
  return res.data?.requests ?? [];
}

export async function approveRequest(id) {
  const res = await api.post(`/manager/production/requests/${id}/approve`);
  return res.data;
}

export async function rejectRequest(id, remarks) {
  const res = await api.post(`/manager/production/requests/${id}/reject`, { remarks });
  return res.data;
}
