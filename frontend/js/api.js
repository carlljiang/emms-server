// API 基础配置
const API_BASE = 'http://localhost:8080/api/v1';

function getToken() {
  return localStorage.getItem('emms_token');
}

function setToken(token) {
  localStorage.setItem('emms_token', token);
}

function clearToken() {
  localStorage.removeItem('emms_token');
  localStorage.removeItem('emms_user');
}

function getUser() {
  const u = localStorage.getItem('emms_user');
  return u ? JSON.parse(u) : null;
}

function setUser(user) {
  localStorage.setItem('emms_user', JSON.stringify(user));
}

async function api(method, path, body = null, auth = true) {
  const headers = { 'Content-Type': 'application/json' };
  if (auth) {
    const token = getToken();
    if (token) headers['Authorization'] = 'Bearer ' + token;
  }
  const opts = { method, headers };
  if (body && method !== 'GET') {
    opts.body = JSON.stringify(body);
  }
  const res = await fetch(API_BASE + path, opts);
  const data = await res.json();
  if (data.code !== 0 && data.code !== undefined) {
    throw new Error(data.message || '请求失败');
  }
  return data.data !== undefined ? data.data : data;
}

// ===== 用户 =====
const UserAPI = {
  register: (d) => api('POST', '/user/register', d, false),
  login: (d) => api('POST', '/user/login', d, false),
  profile: () => api('GET', '/user/profile'),
  updateProfile: (d) => api('PUT', '/user/profile', d),
};

// ===== 商品 =====
const ProductAPI = {
  listSPU: (page = 1, size = 12, keyword = '') =>
    api('GET', `/product/spu?page=${page}&page_size=${size}&keyword=${encodeURIComponent(keyword)}`, null, false),
  getSPU: (id) => api('GET', `/product/spu/${id}`, null, false),
  listCategories: () => api('GET', '/product/categories', null, false),
  listBrands: () => api('GET', '/product/brands', null, false),
  // admin
  createCategory: (d) => api('POST', '/product/category', d),
  createBrand: (d) => api('POST', '/product/brand', d),
  createSPU: (d) => api('POST', '/product/spu', d),
  updateSPU: (id, d) => api('PUT', `/product/spu/${id}`, d),
  updateSPUStatus: (id, d) => api('PUT', `/product/spu/${id}/status`, d),
  createSKU: (d) => api('POST', '/product/sku', d),
  updateSKU: (id, d) => api('PUT', `/product/sku/${id}`, d),
  deleteSKU: (id) => api('DELETE', `/product/sku/${id}`),
};

// ===== 购物车 =====
const CartAPI = {
  list: () => api('GET', '/cart'),
  add: (d) => api('POST', '/cart', d),
  update: (id, d) => api('PUT', `/cart/${id}`, d),
  remove: (id) => api('DELETE', `/cart/${id}`),
};

// ===== 订单 =====
const OrderAPI = {
  list: () => api('GET', '/order'),
  get: (id) => api('GET', `/order/${id}`),
  create: (d) => api('POST', '/order', d),
  cancel: (id) => api('PUT', `/order/${id}/cancel`),
};
