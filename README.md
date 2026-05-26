# Sweet Delivery Shop

Интернет-магазин доставки сладостей из-за рубежа (учебный проект).

## Стек

- **Фронт:** HTML, CSS, JavaScript (без фреймворков)
- **Бэк:** Go 1.22+
- **БД:** SQLite

## Возможности

- Регистрация и вход (сессия в cookie)
- Роли: `user` и `admin`
- Каталог товаров
- Корзина: добавление и удаление позиций
- Условный баланс: пополнение и списание при оформлении заказа
- Админ-панель: CRUD товаров

## Демо-аккаунты

| Логин | Пароль   | Роль  | Баланс (старт) |
|-------|----------|-------|----------------|
| admin | admin123 | админ | 10 000 ₽       |
| user  | user123  | юзер  | 500 ₽          |

## Запуск

Требуется [Go](https://go.dev/dl/) 1.22+.

```powershell
cd backend
go mod tidy
go run .
```

Откройте в браузере: **http://localhost:8080**

База данных создаётся в `backend/data/shop.db` при первом запуске.

## Переменные окружения

| Переменная   | По умолчанию   | Описание        |
|--------------|----------------|-----------------|
| `ADDR`       | `:8080`        | Адрес сервера   |
| `DATA_DIR`   | `data`         | Папка с БД      |
| `STATIC_DIR` | `../frontend`  | Статика фронта  |

## API (кратко)

- `POST /api/auth/register`, `login`, `logout`
- `GET /api/auth/me`
- `GET /api/products` — каталог
- `POST/PUT/DELETE /api/products` — только admin
- `GET/POST /api/cart`, `DELETE /api/cart/{productId}`
- `POST /api/balance/topup`
- `POST /api/checkout` — оформление заказа
