import axios from "axios";

const api = axios.create({
  // baseURL: " https://9663d8f076d4.ngrok-free.app",
  baseURL: " https://9663d8f076d4.ngrok-free.app",
});

api.interceptors.request.use((config) => {
  if (!config.url.includes("/login")) {
    const token = localStorage.getItem("token");
    if (token) {
      config.headers.Authorization = `Bearer ${token}`;
    }
  }
  return config;
});

export default api;
