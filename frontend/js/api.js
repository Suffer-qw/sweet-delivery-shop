const API = "";

async function api(path, options = {}) {
  const res = await fetch(API + path, {
    credentials: "include",
    headers: { "Content-Type": "application/json", ...(options.headers || {}) },
    ...options,
  });
  const text = await res.text();
  let data = null;
  try {
    data = text ? JSON.parse(text) : null;
  } catch {
    data = { error: text || res.statusText };
  }
  if (!res.ok) {
    const err = new Error(data?.error || "Ошибка запроса");
    err.status = res.status;
    err.data = data;
    throw err;
  }
  return data;
}

export const authApi = {
  me: () => api("/api/auth/me"),
  login: (username, password) =>
    api("/api/auth/login", { method: "POST", body: JSON.stringify({ username, password }) }),
  register: (username, password) =>
    api("/api/auth/register", { method: "POST", body: JSON.stringify({ username, password }) }),
  logout: () => api("/api/auth/logout", { method: "POST" }),
};

export const productsApi = {
  list: () => api("/api/products"),
  create: (body) => api("/api/products", { method: "POST", body: JSON.stringify(body) }),
  update: (id, body) => api(`/api/products/${id}`, { method: "PUT", body: JSON.stringify(body) }),
  remove: (id) => api(`/api/products/${id}`, { method: "DELETE" }),
};

export const cartApi = {
  get: () => api("/api/cart"),
  add: (product_id, quantity = 1) =>
    api("/api/cart", { method: "POST", body: JSON.stringify({ product_id, quantity }) }),
  remove: (productId) => api(`/api/cart/${productId}`, { method: "DELETE" }),
};

export const balanceApi = {
  topup: (amount) => api("/api/balance/topup", { method: "POST", body: JSON.stringify({ amount }) }),
  checkout: () => api("/api/checkout", { method: "POST" }),
};
