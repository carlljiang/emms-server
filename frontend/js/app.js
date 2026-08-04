// ===== 路由 =====
let currentPage = 'login';
let cartCount = 0;

function navigate(page, params = {}) {
  currentPage = page;
  if (params) window._navParams = params;
  render();
}

function hashRouter() {
  const hash = window.location.hash.replace('#', '') || 'login';
  let [page, id] = hash.split('/');
  navigate(page, { id });
}

window.addEventListener('hashchange', hashRouter);

// ===== 渲染入口 =====
async function render() {
  const app = document.getElementById('app');
  const user = getUser();
  const isAdmin = user && user.role === 'admin';

  // 导航栏
  let nav = '';
  if (user) {
    nav = `
    <nav class="navbar">
      <div class="nav-brand" onclick="navigate('home')">EMMS 商城</div>
      <div class="nav-links">
        <a href="#home">首页</a>
        <a href="#cart">购物车<span class="badge" id="cartBadge">${cartCount || ''}</span></a>
        <a href="#orders">我的订单</a>
        ${isAdmin ? '<a href="#admin">管理后台</a>' : ''}
        <span class="nav-user">${user.nickname || user.username}</span>
        <a href="#login" onclick="doLogout()">退出</a>
      </div>
    </nav>`;
  }

  app.innerHTML = nav + '<div class="page" id="pageContent"></div>';
  const content = document.getElementById('pageContent');

  try {
    switch (currentPage) {
      case 'login': await renderLogin(content); break;
      case 'home': await renderHome(content); break;
      case 'detail': await renderDetail(content); break;
      case 'cart': await renderCart(content); break;
      case 'orders': await renderOrders(content); break;
      case 'admin': await renderAdmin(content); break;
      default: content.innerHTML = '<p>页面未找到</p>';
    }
  } catch (e) {
    content.innerHTML = `<div class="error-msg">加载失败: ${e.message}</div>`;
  }
}

function doLogout() {
  clearToken();
  currentPage = 'login';
  render();
}

// ===== 登录/注册页 =====
function renderLogin(content) {
  if (getUser()) { navigate('home'); return; }

  let mode = 'login';
  content.innerHTML = `
    <div class="login-container">
      <div class="login-card">
        <h2 id="loginTitle">登录</h2>
        <form id="loginForm">
          <div class="form-group">
            <label>用户名</label>
            <input type="text" id="loginUsername" required placeholder="请输入用户名" value="admin">
          </div>
          <div class="form-group">
            <label>密码</label>
            <input type="password" id="loginPassword" required placeholder="请输入密码" value="admin123">
          </div>
          <div class="form-group" id="regFields" style="display:none">
            <label>昵称</label>
            <input type="text" id="regNickname" placeholder="请输入昵称">
          </div>
          <button type="submit" class="btn btn-primary btn-block" id="loginBtn">登录</button>
        </form>
        <p class="switch-text">
          <span id="switchLabel">没有账号？</span>
          <a href="#" id="switchLink">去注册</a>
        </p>
        <p class="hint-text">本地测试：admin / admin123</p>
      </div>
    </div>`;

  document.getElementById('switchLink').onclick = (e) => {
    e.preventDefault();
    mode = mode === 'login' ? 'register' : 'login';
    document.getElementById('loginTitle').textContent = mode === 'login' ? '登录' : '注册';
    document.getElementById('loginBtn').textContent = mode === 'login' ? '登录' : '注册';
    document.getElementById('regFields').style.display = mode === 'login' ? 'none' : 'block';
    document.getElementById('switchLabel').textContent = mode === 'login' ? '没有账号？' : '已有账号？';
    document.getElementById('switchLink').textContent = mode === 'login' ? '去注册' : '去登录';
  };

  document.getElementById('loginForm').onsubmit = async (e) => {
    e.preventDefault();
    const username = document.getElementById('loginUsername').value;
    const password = document.getElementById('loginPassword').value;
    try {
      let res;
      if (mode === 'login') {
        res = await UserAPI.login({ username, password });
      } else {
        const nickname = document.getElementById('regNickname').value || username;
        res = await UserAPI.register({ username, password, nickname });
      }
      setToken(res.token);
      const profile = await UserAPI.profile();
      setUser({ id: profile.id, username: profile.username, nickname: profile.nickname, role: profile.role });
      navigate('home');
    } catch (err) {
      alert((mode === 'login' ? '登录' : '注册') + '失败: ' + err.message);
    }
  };
}

// ===== 首页 商品列表 =====
async function renderHome(content) {
  content.innerHTML = `
    <div class="home-header">
      <h2>商品列表</h2>
      <div class="search-bar">
        <input type="text" id="searchInput" placeholder="搜索商品..." class="search-input">
        <button class="btn btn-primary" onclick="searchProducts()">搜索</button>
      </div>
    </div>
    <div class="product-grid" id="productGrid">加载中...</div>
    <div class="pagination" id="pagination"></div>`;

  window._homePage = window._homePage || 1;
  window._homeKeyword = window._homeKeyword || '';

  document.getElementById('searchInput').value = window._homeKeyword;
  document.getElementById('searchInput').onkeydown = (e) => {
    if (e.key === 'Enter') searchProducts();
  };

  await loadProducts();
}

async function loadProducts() {
  const grid = document.getElementById('productGrid');
  const page = window._homePage;
  const keyword = window._homeKeyword;
  try {
    const data = await ProductAPI.listSPU(page, 12, keyword);
    const list = data.list || data.items || [];
    if (list.length === 0) {
      grid.innerHTML = '<div class="empty">暂无商品数据，请先前往 <a href="#admin">管理后台</a> 添加商品</div>';
      return;
    }
    grid.innerHTML = list.map(p => `
      <div class="product-card" onclick="navigate('detail', {id: ${p.id}})">
        <div class="product-card-img">📦</div>
        <div class="product-card-info">
          <h3>${escHtml(p.title)}</h3>
          <p class="subtitle">${escHtml(p.sub_title || '')}</p>
          <div class="price-row">
            <span class="price">¥${p.min_price ? (p.min_price / 100).toFixed(2) : '--'}</span>
            <span class="status-tag ${p.status === 1 ? 'on' : 'off'}">${p.status === 1 ? '在售' : '下架'}</span>
          </div>
        </div>
      </div>
    `).join('');
    // pagination
    const total = data.total || list.length;
    document.getElementById('pagination').innerHTML = `
      <button class="btn btn-sm" ${page <= 1 ? 'disabled' : ''} onclick="goPage(${page - 1})">上一页</button>
      <span class="page-info">第 ${page} 页 / 共 ${Math.ceil(total / 12) || 1} 页</span>
      <button class="btn btn-sm" ${page * 12 >= total ? 'disabled' : ''} onclick="goPage(${page + 1})">下一页</button>`;
  } catch (e) {
    grid.innerHTML = `<div class="error-msg">加载失败: ${e.message}</div>`;
  }
}

function searchProducts() {
  window._homeKeyword = document.getElementById('searchInput').value;
  window._homePage = 1;
  loadProducts();
}

function goPage(p) {
  window._homePage = p;
  loadProducts();
  window.scrollTo(0, 0);
}

// ===== 商品详情 =====
async function renderDetail(content) {
  const id = window._navParams && window._navParams.id;
  if (!id) { navigate('home'); return; }
  content.innerHTML = '<div class="loading">加载中...</div>';

  try {
    const spu = await ProductAPI.getSPU(id);
    const skus = spu.skus || [];
    const minPrice = skus.length > 0 ? Math.min(...skus.map(s => s.price)) : 0;

    content.innerHTML = `
      <div class="detail-container">
        <button class="btn btn-back" onclick="navigate('home')">← 返回</button>
        <div class="detail-grid">
          <div class="detail-img">📦</div>
          <div class="detail-info">
            <h2>${escHtml(spu.title)}</h2>
            <p class="subtitle">${escHtml(spu.sub_title || '')}</p>
            <p class="desc">${escHtml(spu.description || '')}</p>
            <div class="price-large">¥${(minPrice / 100).toFixed(2)}</div>
            <p><span class="status-tag ${spu.status === 1 ? 'on' : 'off'}">${spu.status === 1 ? '在售' : '下架'}</span></p>

            <div class="sku-section">
              <h3>规格选择</h3>
              <div class="sku-list" id="skuList">
                ${skus.map(s => `
                  <div class="sku-item" onclick="selectSKU(${s.id}, ${s.price})" data-sku="${s.id}">
                    <span class="sku-spec">${escHtml(s.spec_name || '默认')}: ${escHtml(s.spec_value || '')}</span>
                    <span class="sku-price">¥${(s.price / 100).toFixed(2)}</span>
                    <span class="sku-stock">库存: ${s.stock}</span>
                  </div>
                `).join('')}
              </div>
            </div>

            <div class="cart-add-row">
              <input type="number" id="qtyInput" value="1" min="1" max="99" class="qty-input">
              <button class="btn btn-primary btn-lg" onclick="addToCartFromDetail(${id})" id="addCartBtn">加入购物车</button>
            </div>
            <p class="hint-text" id="cartMsg"></p>
          </div>
        </div>
      </div>`;

    window._detailSelectedSKU = skus.length > 0 ? skus[0].id : null;
    if (skus.length > 0) {
      document.querySelector(`.sku-item[data-sku="${skus[0].id}"]`)?.classList.add('selected');
    }
  } catch (e) {
    content.innerHTML = `<div class="error-msg">加载失败: ${e.message}</div>`;
  }
}

function selectSKU(skuId, price) {
  window._detailSelectedSKU = skuId;
  document.querySelectorAll('.sku-item').forEach(el => el.classList.remove('selected'));
  document.querySelector(`.sku-item[data-sku="${skuId}"]`)?.classList.add('selected');
}

async function addToCartFromDetail(spuId) {
  if (!getUser()) { navigate('login'); return; }
  if (!window._detailSelectedSKU) { alert('请选择规格'); return; }
  const qty = parseInt(document.getElementById('qtyInput').value) || 1;
  try {
    await CartAPI.add({ sku_id: window._detailSelectedSKU, quantity: qty });
    await updateCartCount();
    document.getElementById('cartMsg').textContent = '已加入购物车！';
    setTimeout(() => { document.getElementById('cartMsg').textContent = ''; }, 2000);
  } catch (e) {
    alert('加入购物车失败: ' + e.message);
  }
}

// ===== 购物车 =====
async function renderCart(content) {
  if (!getUser()) { navigate('login'); return; }
  content.innerHTML = '<div class="loading">加载中...</div>';

  try {
    const items = await CartAPI.list();
    const cartItems = items.list || items || [];
    if (cartItems.length === 0) {
      content.innerHTML = '<div class="empty"><h3>购物车空空如也</h3><a href="#home" class="btn btn-primary">去逛逛</a></div>';
      return;
    }

    let total = 0;
    content.innerHTML = `
      <h2>购物车</h2>
      <div class="cart-list">
        ${cartItems.map(item => {
          const price = item.sku ? item.sku.price : 0;
          const spuTitle = item.sku && item.sku.spu ? item.sku.spu.title : '商品';
          const spec = item.sku ? (item.sku.spec_name + ': ' + item.sku.spec_value) : '';
          const sub = price * item.quantity;
          total += sub;
          return `
          <div class="cart-item">
            <div class="cart-item-info">
              <h4>${escHtml(spuTitle)}</h4>
              <p class="spec">${escHtml(spec)}</p>
              <p class="price">¥${(price / 100).toFixed(2)} × ${item.quantity}</p>
            </div>
            <div class="cart-item-actions">
              <span class="subtotal">¥${(sub / 100).toFixed(2)}</span>
              <input type="number" value="${item.quantity}" min="1" class="qty-input qty-sm"
                onchange="updateCartQty(${item.id}, this.value)">
              <button class="btn btn-danger btn-sm" onclick="removeCartItem(${item.id})">删除</button>
            </div>
          </div>`;
        }).join('')}
      </div>
      <div class="cart-footer">
        <div class="cart-total">合计: <span class="price-large">¥${(total / 100).toFixed(2)}</span></div>
        <button class="btn btn-primary btn-lg" onclick="placeOrder()">提交订单</button>
      </div>`;
  } catch (e) {
    content.innerHTML = `<div class="error-msg">加载失败: ${e.message}</div>`;
  }
}

async function updateCartQty(id, qty) {
  try {
    await CartAPI.update(id, { quantity: parseInt(qty) || 1 });
    await updateCartCount();
    renderCart(document.getElementById('pageContent'));
  } catch (e) { alert('更新失败: ' + e.message); }
}

async function removeCartItem(id) {
  if (!confirm('确定要删除吗？')) return;
  try {
    await CartAPI.remove(id);
    await updateCartCount();
    renderCart(document.getElementById('pageContent'));
  } catch (e) { alert('删除失败: ' + e.message); }
}

async function placeOrder() {
  try {
    const items = await CartAPI.list();
    const cartItems = items.list || items || [];
    const orderItems = cartItems.map(i => ({ sku_id: i.sku_id, quantity: i.quantity }));
    await OrderAPI.create({ items: orderItems, remark: '' });
    alert('下单成功！');
    await updateCartCount();
    navigate('orders');
  } catch (e) { alert('下单失败: ' + e.message); }
}

// ===== 订单列表 =====
async function renderOrders(content) {
  if (!getUser()) { navigate('login'); return; }
  content.innerHTML = '<div class="loading">加载中...</div>';

  try {
    const orders = await OrderAPI.list();
    const list = orders.list || orders || [];
    if (list.length === 0) {
      content.innerHTML = '<div class="empty"><h3>暂无订单</h3><a href="#home" class="btn btn-primary">去逛逛</a></div>';
      return;
    }

    content.innerHTML = `
      <h2>我的订单</h2>
      <div class="order-list">
        ${list.map(o => `
          <div class="order-card">
            <div class="order-header">
              <span class="order-no">订单号: ${escHtml(o.order_no)}</span>
              <span class="order-status status-${o.status}">${statusText(o.status)}</span>
            </div>
            <div class="order-body">
              ${(o.items || []).map(i => `
                <div class="order-item">
                  <span>📦 ${escHtml(i.sku && i.sku.spu ? i.sku.spu.title : '商品')} × ${i.quantity}</span>
                  <span class="price">¥${i.price ? (i.price / 100).toFixed(2) : '--'}</span>
                </div>
              `).join('')}
            </div>
            <div class="order-footer">
              <span class="order-total">总计: ¥${(o.total_amount / 100).toFixed(2)}</span>
              <span class="order-time">${formatTime(o.created_at)}</span>
              ${o.status === 1 || o.status === 0 ? `<button class="btn btn-danger btn-sm" onclick="cancelOrder(${o.id}, this)">取消订单</button>` : ''}
            </div>
          </div>
        `).join('')}
      </div>`;
  } catch (e) {
    content.innerHTML = `<div class="error-msg">加载失败: ${e.message}</div>`;
  }
}

async function cancelOrder(id, btn) {
  if (!confirm('确定取消此订单吗？')) return;
  try {
    btn.disabled = true;
    await OrderAPI.cancel(id);
    alert('订单已取消');
    renderOrders(document.getElementById('pageContent'));
  } catch (e) { alert('取消失败: ' + e.message); btn.disabled = false; }
}

function statusText(s) {
  const m = { 0: '待支付', 1: '已支付', 2: '已发货', 3: '已完成', 4: '已取消', 5: '已退款' };
  return m[s] || '未知';
}

// ===== 管理后台 =====
async function renderAdmin(content) {
  const user = getUser();
  if (!user || user.role !== 'admin') { navigate('home'); return; }

  let tab = window._adminTab || 'categories';
  content.innerHTML = `
    <h2>管理后台</h2>
    <div class="admin-tabs">
      <button class="btn btn-sm ${tab === 'categories' ? 'btn-primary' : ''}" onclick="switchAdminTab('categories')">类目管理</button>
      <button class="btn btn-sm ${tab === 'brands' ? 'btn-primary' : ''}" onclick="switchAdminTab('brands')">品牌管理</button>
      <button class="btn btn-sm ${tab === 'spus' ? 'btn-primary' : ''}" onclick="switchAdminTab('spus')">SPU 管理</button>
      <button class="btn btn-sm ${tab === 'skus' ? 'btn-primary' : ''}" onclick="switchAdminTab('skus')">SKU 管理</button>
    </div>
    <div class="admin-content" id="adminContent">加载中...</div>`;

  await loadAdminTab(tab);
}

function switchAdminTab(t) {
  window._adminTab = t;
  loadAdminTab(t);
}

async function loadAdminTab(tab) {
  const ac = document.getElementById('adminContent');
  if (!ac) return;

  switch (tab) {
    case 'categories': await renderCategories(ac); break;
    case 'brands': await renderBrands(ac); break;
    case 'spus': await renderSPUs(ac); break;
    case 'skus': await renderSKUs(ac); break;
  }
}

// Admin: 类目
async function renderCategories(ac) {
  try {
    const cats = await ProductAPI.listCategories();
    const list = cats.list || cats || [];
    ac.innerHTML = `
      <div class="form-inline" style="margin-bottom:16px">
        <input type="text" id="catName" placeholder="类目名称" class="form-input">
        <input type="number" id="catSort" placeholder="排序" value="1" class="form-input" style="width:80px">
        <button class="btn btn-primary" onclick="createCategory()">添加类目</button>
      </div>
      <table class="data-table">
        <thead><tr><th>ID</th><th>名称</th><th>排序</th><th>状态</th></tr></thead>
        <tbody>${list.map(c => `<tr><td>${c.id}</td><td>${escHtml(c.name)}</td><td>${c.sort}</td><td>${c.status === 1 ? '启用' : '禁用'}</td></tr>`).join('')}</tbody>
      </table>`;
  } catch (e) { ac.innerHTML = `<div class="error-msg">加载失败: ${e.message}</div>`; }
}

async function createCategory() {
  const name = document.getElementById('catName').value.trim();
  const sort = parseInt(document.getElementById('catSort').value) || 1;
  if (!name) { alert('请输入类目名称'); return; }
  try { await ProductAPI.createCategory({ name, sort }); alert('创建成功'); switchAdminTab('categories'); }
  catch (e) { alert('失败: ' + e.message); }
}

// Admin: 品牌
async function renderBrands(ac) {
  try {
    const brands = await ProductAPI.listBrands();
    const list = brands.list || brands || [];
    ac.innerHTML = `
      <div class="form-inline" style="margin-bottom:16px">
        <input type="text" id="brandName" placeholder="品牌名称" class="form-input">
        <input type="text" id="brandLogo" placeholder="Logo URL（可选）" class="form-input">
        <button class="btn btn-primary" onclick="createBrand()">添加品牌</button>
      </div>
      <table class="data-table">
        <thead><tr><th>ID</th><th>名称</th><th>Logo</th></tr></thead>
        <tbody>${list.map(b => `<tr><td>${b.id}</td><td>${escHtml(b.name)}</td><td>${escHtml(b.logo_url || '')}</td></tr>`).join('')}</tbody>
      </table>`;
  } catch (e) { ac.innerHTML = `<div class="error-msg">加载失败: ${e.message}</div>`; }
}

async function createBrand() {
  const name = document.getElementById('brandName').value.trim();
  const logo = document.getElementById('brandLogo').value.trim();
  if (!name) { alert('请输入品牌名称'); return; }
  try { await ProductAPI.createBrand({ name, logo_url: logo || '' }); alert('创建成功'); switchAdminTab('brands'); }
  catch (e) { alert('失败: ' + e.message); }
}

// Admin: SPU
async function renderSPUs(ac) {
  try {
    const cats = await ProductAPI.listCategories();
    const catList = cats.list || cats || [];
    const brands = await ProductAPI.listBrands();
    const brandList = brands.list || brands || [];
    const data = await ProductAPI.listSPU(1, 100);
    const list = data.list || data.items || [];

    ac.innerHTML = `
      <div class="form-card" style="margin-bottom:16px">
        <h4>创建 SPU</h4>
        <div class="form-row">
          <select id="spuCatId" class="form-input">${catList.map(c => `<option value="${c.id}">${escHtml(c.name)}</option>`).join('')}</select>
          <select id="spuBrandId" class="form-input">${brandList.map(b => `<option value="${b.id}">${escHtml(b.name)}</option>`).join('')}</select>
        </div>
        <div class="form-row">
          <input type="text" id="spuTitle" placeholder="商品标题" class="form-input">
          <input type="text" id="spuSubTitle" placeholder="副标题" class="form-input">
        </div>
        <div class="form-row">
          <textarea id="spuDesc" placeholder="描述" class="form-input" rows="2"></textarea>
        </div>
        <button class="btn btn-primary" onclick="createSPU()">创建 SPU</button>
      </div>
      <table class="data-table">
        <thead><tr><th>ID</th><th>标题</th><th>状态</th><th>操作</th></tr></thead>
        <tbody>${list.map(s => `<tr><td>${s.id}</td><td>${escHtml(s.title)}</td><td>${s.status === 1 ? '在售' : '下架'}</td>
          <td><button class="btn btn-sm" onclick="toggleSPU(${s.id}, ${s.status})">${s.status === 1 ? '下架' : '上架'}</button></td></tr>`).join('')}</tbody>
      </table>`;
  } catch (e) { ac.innerHTML = `<div class="error-msg">加载失败: ${e.message}</div>`; }
}

async function createSPU() {
  const d = {
    category_id: parseInt(document.getElementById('spuCatId').value),
    brand_id: parseInt(document.getElementById('spuBrandId').value),
    title: document.getElementById('spuTitle').value.trim(),
    sub_title: document.getElementById('spuSubTitle').value.trim(),
    description: document.getElementById('spuDesc').value.trim(),
  };
  if (!d.title) { alert('请输入标题'); return; }
  try { await ProductAPI.createSPU(d); alert('创建成功'); switchAdminTab('spus'); }
  catch (e) { alert('失败: ' + e.message); }
}

async function toggleSPU(id, currentStatus) {
  try {
    await ProductAPI.updateSPUStatus(id, { status: currentStatus === 1 ? 0 : 1 });
    switchAdminTab('spus');
  } catch (e) { alert('失败: ' + e.message); }
}

// Admin: SKU
async function renderSKUs(ac) {
  try {
    const data = await ProductAPI.listSPU(1, 100);
    const spuList = data.list || data.items || [];
    ac.innerHTML = `
      <div class="form-card" style="margin-bottom:16px">
        <h4>创建 SKU</h4>
        <div class="form-row">
          <select id="skuSPUId" class="form-input">${spuList.map(s => `<option value="${s.id}">${escHtml(s.title)}</option>`).join('')}</select>
        </div>
        <div class="form-row">
          <input type="text" id="skuSpecName" placeholder="规格名（如：颜色）" class="form-input" value="颜色">
          <input type="text" id="skuSpecValue" placeholder="规格值（如：黑色）" class="form-input" value="黑色">
        </div>
        <div class="form-row">
          <input type="number" id="skuPrice" placeholder="价格（分）" class="form-input" value="699900">
          <input type="number" id="skuStock" placeholder="库存" class="form-input" value="100">
        </div>
        <button class="btn btn-primary" onclick="createSKU()">创建 SKU</button>
      </div>
      <div id="skuList">选择上方 SPU 查看已有 SKU</div>`;

    document.getElementById('skuSPUId').onchange = async function () {
      const spuId = this.value;
      try {
        const spu = await ProductAPI.getSPU(spuId);
        const skus = spu.skus || [];
        document.getElementById('skuList').innerHTML = `
          <h4>已有 SKU</h4>
          <table class="data-table"><thead><tr><th>ID</th><th>规格</th><th>价格</th><th>库存</th><th>操作</th></tr></thead>
          <tbody>${skus.map(s => `<tr><td>${s.id}</td><td>${escHtml(s.spec_name)}: ${escHtml(s.spec_value)}</td><td>¥${(s.price/100).toFixed(2)}</td><td>${s.stock}</td>
            <td><button class="btn btn-danger btn-sm" onclick="delSKU(${s.id})">删除</button></td></tr>`).join('')}</tbody></table>`;
      } catch (e) {}
    };
    if (spuList.length > 0) document.getElementById('skuSPUId').dispatchEvent(new Event('change'));
  } catch (e) { ac.innerHTML = `<div class="error-msg">加载失败: ${e.message}</div>`; }
}

async function createSKU() {
  const d = {
    spu_id: parseInt(document.getElementById('skuSPUId').value),
    spec_name: document.getElementById('skuSpecName').value.trim(),
    spec_value: document.getElementById('skuSpecValue').value.trim(),
    price: parseInt(document.getElementById('skuPrice').value),
    stock: parseInt(document.getElementById('skuStock').value),
  };
  if (!d.spec_name || !d.spec_value) { alert('请填写规格信息'); return; }
  try { await ProductAPI.createSKU(d); alert('创建成功'); switchAdminTab('skus'); }
  catch (e) { alert('失败: ' + e.message); }
}

async function delSKU(id) {
  if (!confirm('确定删除此 SKU？')) return;
  try { await ProductAPI.deleteSKU(id); alert('已删除'); switchAdminTab('skus'); }
  catch (e) { alert('失败: ' + e.message); }
}

// ===== 购物车数量 =====
async function updateCartCount() {
  if (!getToken()) return;
  try {
    const items = await CartAPI.list();
    const list = items.list || items || [];
    cartCount = list.reduce((sum, i) => sum + i.quantity, 0);
    const badge = document.getElementById('cartBadge');
    if (badge) {
      badge.textContent = cartCount > 0 ? cartCount : '';
      badge.style.display = cartCount > 0 ? 'inline' : 'none';
    }
  } catch (e) { cartCount = 0; }
}

// ===== 工具 =====
function escHtml(s) {
  if (!s) return '';
  const d = document.createElement('div');
  d.textContent = s;
  return d.innerHTML;
}

function formatTime(t) {
  if (!t) return '';
  return new Date(t).toLocaleString('zh-CN');
}

// ===== 启动 =====
async function init() {
  const user = getUser();
  if (user && getToken()) {
    try {
      const profile = await UserAPI.profile();
      setUser({ id: profile.id, username: profile.username, nickname: profile.nickname, role: profile.role });
      await updateCartCount();
    } catch (e) { clearToken(); }
  }
  hashRouter();
}

init();
