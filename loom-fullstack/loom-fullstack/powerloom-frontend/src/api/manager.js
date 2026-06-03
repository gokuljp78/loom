import api from "./axios";

export async function getManagerDashboard() {
  const res = await api.get("/manager/dashboard");
  return res.data;
}

export async function addWarp(data) {
  const res = await api.post("/manager/warp", data);
  return res.data;
}

export async function scheduleUpcomingWarp(data) {
  const res = await api.post("/manager/warp/schedule-upcoming", data);
  return res.data;
}

export async function activateUpcomingWarp(loomNo) {
  const res = await api.post("/manager/warp/activate-upcoming", { loom_no: loomNo });
  return res.data;
}

export async function updateWarpCapacity(loomNo, warpTotal) {
  const res = await api.put(`/manager/loom/${loomNo}/warp-capacity`, {
    warp_total: warpTotal,
  });
  return res.data;
}

export async function getPendingWorkerRegistrations() {
  const res = await api.get("/manager/worker-registrations/pending");
  return res.data?.workers ?? [];
}

export async function admitWorker(workerId) {
  const res = await api.post(`/manager/worker-registrations/${workerId}/admit`);
  return res.data;
}

export async function rejectWorkerRegistration(workerId) {
  const res = await api.post(`/manager/worker-registrations/${workerId}/reject`);
  return res.data;
}

export async function getWorkersPerformanceList() {
  const res = await api.get("/manager/workers/performance");
  return res.data?.workers ?? [];
}

export async function getWorkerPerformanceChart(workerId) {
  const res = await api.get(`/manager/workers/${workerId}/performance`);
  return res.data;
}

