import { authApi, productsApi, cartApi, balanceApi } from "./api.js";

const $ = (sel) => document.querySelector(sel);
const $$ = (sel) => document.querySelectorAll(sel);

let currentUser = null;
let cartCount = 0;

function showMsg(el, text, type = "error") {
  if (!el) return;
  el.textContent = text;
  el.className = `msg ${type}`;
  el.classList.remove("hidden");
}

function hideMsg(el) {
  if (el) el.classList.add("hidden");
}

function formatMoney(n) {
  return new Intl.NumberFormat("ru-RU", { style: "currency", currency: "RUB", maximumFractionDigits: 0 }).format(n);
}

function showSection(id) {
  $$("[data-section]").forEach((s) => s.classList.add("hidden"));
  const el = document.getElementById(id);
  if (el) el.classList.remove("hidden");
  $$("[data-nav]").forEach((a) => {
    a.classList.toggle("active", a.dataset.nav === id);
  });
}

async function refreshUser() {
  const data = await authApi.me();
  currentUser = data.user;
  const bar = $("#user-bar");
  const guest = $("#guest-nav");
  const userNav = $("#user-nav");
  const adminLink = $("#admin-link");

  if (currentUser) {
    guest?.classList.add("hidden");
    userNav?.classList.remove("hidden");
    if (bar) {
      bar.innerHTML = `Вы вошли как <strong>${escapeHtml(currentUser.username)}</strong>
        (${currentUser.role === "admin" ? "админ" : "покупатель"}).
        Баланс: <span class="balance">${formatMoney(currentUser.balance)}</span>`;
    }
    adminLink?.classList.toggle("hidden", currentUser.role !== "admin");
    await refreshCartBadge();
  } else {
    guest?.classList.remove("hidden");
    userNav?.classList.add("hidden");
    adminLink?.classList.add("hidden");
    if (bar) bar.textContent = "";
    $("#cart-badge")?.classList.add("hidden");
  }
}

async function refreshCartBadge() {
  const badge = $("#cart-badge");
  if (!currentUser || !badge) return;
  try {
    const cart = await cartApi.get();
    cartCount = cart.items.reduce((s, i) => s + i.quantity, 0);
    badge.textContent = cartCount;
    badge.classList.toggle("hidden", cartCount === 0);
  } catch {
    badge.classList.add("hidden");
  }
}

function escapeHtml(s) {
  const d = document.createElement("div");
  d.textContent = s;
  return d.innerHTML;
}

async function loadCatalog() {
  const grid = $("#catalog-grid");
  if (!grid) return;
  grid.innerHTML = "<p>Загрузка...</p>";
  const { products } = await productsApi.list();
  grid.innerHTML = products
    .map(
      (p) => `
    <article class="card">
      <div class="emoji">${escapeHtml(p.image_url || "🍬")}</div>
      <h3>${escapeHtml(p.name)}</h3>
      <p class="desc">${escapeHtml(p.description)}</p>
      <p class="price">${formatMoney(p.price)}</p>
      <p class="desc">На складе: ${p.stock}</p>
      <button class="btn add-cart" data-id="${p.id}" ${!currentUser || p.stock < 1 ? "disabled" : ""}>
        ${!currentUser ? "Войдите, чтобы купить" : p.stock < 1 ? "Нет в наличии" : "В корзину"}
      </button>
    </article>`
    )
    .join("");

  grid.querySelectorAll(".add-cart").forEach((btn) => {
    btn.addEventListener("click", async () => {
      try {
        await cartApi.add(Number(btn.dataset.id));
        await refreshCartBadge();
        btn.textContent = "Добавлено ✓";
        setTimeout(() => (btn.textContent = "В корзину"), 1200);
      } catch (e) {
        alert(e.message);
      }
    });
  });
}

async function loadCart() {
  const wrap = $("#cart-content");
  const msg = $("#cart-msg");
  hideMsg(msg);
  if (!currentUser) {
    wrap.innerHTML = "<p>Войдите в аккаунт, чтобы видеть корзину.</p>";
    return;
  }
  const cart = await cartApi.get();
  if (!cart.items.length) {
    wrap.innerHTML = "<p>Корзина пуста. Перейдите в каталог.</p>";
    return;
  }
  wrap.innerHTML = `
    <table>
      <thead><tr><th>Товар</th><th>Цена</th><th>Кол-во</th><th>Сумма</th><th></th></tr></thead>
      <tbody>
        ${cart.items
          .map(
            (i) => `
          <tr>
            <td>${escapeHtml(i.name)}</td>
            <td>${formatMoney(i.price)}</td>
            <td>${i.quantity}</td>
            <td>${formatMoney(i.line_total)}</td>
            <td><button class="btn btn-danger btn-sm remove-item" data-id="${i.product_id}">Удалить</button></td>
          </tr>`
          )
          .join("")}
      </tbody>
    </table>
    <p class="cart-total">Итого: ${formatMoney(cart.total)}</p>
    <p class="desc">Баланс: ${formatMoney(currentUser.balance)}</p>
    <div class="actions">
      <button class="btn" id="checkout-btn">Оформить заказ</button>
      <a href="#" data-goto="catalog" class="btn btn-outline">Продолжить покупки</a>
    </div>`;

  wrap.querySelectorAll(".remove-item").forEach((btn) => {
    btn.addEventListener("click", async () => {
      await cartApi.remove(Number(btn.dataset.id));
      await refreshUser();
      await loadCart();
    });
  });

  $("#checkout-btn")?.addEventListener("click", async () => {
    try {
      const res = await balanceApi.checkout();
      showMsg(msg, `Заказ оформлен! Списано ${formatMoney(res.spent)}. Остаток: ${formatMoney(res.balance)}`, "ok");
      await refreshUser();
      await loadCart();
      await loadCatalog();
    } catch (e) {
      showMsg(msg, e.message);
    }
  });
}

function bindAuth() {
  $("#login-form")?.addEventListener("submit", async (e) => {
    e.preventDefault();
    const msg = $("#login-msg");
    hideMsg(msg);
    const fd = new FormData(e.target);
    try {
      await authApi.login(fd.get("username"), fd.get("password"));
      e.target.reset();
      await refreshUser();
      showSection("catalog");
      await loadCatalog();
    } catch (err) {
      showMsg(msg, err.message);
    }
  });

  $("#register-form")?.addEventListener("submit", async (e) => {
    e.preventDefault();
    const msg = $("#register-msg");
    hideMsg(msg);
    const fd = new FormData(e.target);
    try {
      await authApi.register(fd.get("username"), fd.get("password"));
      e.target.reset();
      await refreshUser();
      showSection("catalog");
      await loadCatalog();
      showMsg(msg, "Регистрация успешна!", "ok");
    } catch (err) {
      showMsg(msg, err.message);
    }
  });

  $("#logout-btn")?.addEventListener("click", async () => {
    await authApi.logout();
    currentUser = null;
    await refreshUser();
    showSection("catalog");
    await loadCatalog();
  });
}

function bindBalance() {
  $("#topup-form")?.addEventListener("submit", async (e) => {
    e.preventDefault();
    const msg = $("#balance-msg");
    hideMsg(msg);
    const amount = Number(new FormData(e.target).get("amount"));
    try {
      const res = await balanceApi.topup(amount);
      showMsg(msg, `Пополнено на ${formatMoney(res.added)}. Баланс: ${formatMoney(res.balance)}`, "ok");
      e.target.reset();
      await refreshUser();
    } catch (err) {
      showMsg(msg, err.message);
    }
  });
}

function bindAdmin() {
  $("#product-form")?.addEventListener("submit", async (e) => {
    e.preventDefault();
    const msg = $("#admin-msg");
    hideMsg(msg);
    const fd = new FormData(e.target);
    const body = {
      name: fd.get("name"),
      description: fd.get("description"),
      price: Number(fd.get("price")),
      image_url: fd.get("image_url") || "🍬",
      stock: Number(fd.get("stock")),
    };
    const editId = fd.get("edit_id");
    try {
      if (editId) {
        await productsApi.update(editId, body);
        showMsg(msg, "Товар обновлён", "ok");
      } else {
        await productsApi.create(body);
        showMsg(msg, "Товар добавлен", "ok");
      }
      e.target.reset();
      fd.set("edit_id", "");
      await loadAdminList();
      await loadCatalog();
    } catch (err) {
      showMsg(msg, err.message);
    }
  });
}

async function loadAdminList() {
  const list = $("#admin-products");
  if (!list) return;
  const { products } = await productsApi.list();
  list.innerHTML = products
    .map(
      (p) => `
    <tr>
      <td>${escapeHtml(p.image_url)} ${escapeHtml(p.name)}</td>
      <td>${formatMoney(p.price)}</td>
      <td>${p.stock}</td>
      <td class="actions">
        <button class="btn btn-outline edit-prod" data-json='${JSON.stringify(p).replace(/'/g, "&#39;")}'>Изменить</button>
        <button class="btn btn-danger del-prod" data-id="${p.id}">Удалить</button>
      </td>
    </tr>`
    )
    .join("");

  list.querySelectorAll(".edit-prod").forEach((btn) => {
    btn.addEventListener("click", () => {
      const p = JSON.parse(btn.dataset.json);
      const form = $("#product-form");
      form.querySelector("[name=edit_id]").value = p.id;
      form.querySelector("[name=name]").value = p.name;
      form.querySelector("[name=description]").value = p.description;
      form.querySelector("[name=price]").value = p.price;
      form.querySelector("[name=image_url]").value = p.image_url;
      form.querySelector("[name=stock]").value = p.stock;
    });
  });

  list.querySelectorAll(".del-prod").forEach((btn) => {
    btn.addEventListener("click", async () => {
      if (!confirm("Удалить товар?")) return;
      await productsApi.remove(Number(btn.dataset.id));
      await loadAdminList();
      await loadCatalog();
    });
  });
}

function bindNav() {
  document.body.addEventListener("click", async (e) => {
    const goto = e.target.closest("[data-goto]");
    if (!goto) return;
    e.preventDefault();
    const id = goto.dataset.goto;
    showSection(id);
    if (id === "catalog") await loadCatalog();
    if (id === "cart") await loadCart();
    if (id === "admin" && currentUser?.role === "admin") await loadAdminList();
  });
}

async function init() {
  bindNav();
  bindAuth();
  bindBalance();
  bindAdmin();
  await refreshUser();
  showSection("catalog");
  await loadCatalog();
}

init();
