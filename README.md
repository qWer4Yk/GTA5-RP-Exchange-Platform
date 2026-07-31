<div align="center">

# 🎮 GTA5 RP Exchange Platform

### 💰 P2P-платформа для обмена внутриигровой валюты с автоматизированной гарант-системой

[![Go](https://img.shields.io/badge/Go-1.21+-00ADD8?style=for-the-badge&logo=go&logoColor=white)](https://go.dev/)
[![PostgreSQL](https://img.shields.io/badge/PostgreSQL-15-4169E1?style=for-the-badge&logo=postgresql&logoColor=white)](https://www.postgresql.org/)
[![Redis](https://img.shields.io/badge/Redis-7-DC382D?style=for-the-badge&logo=redis&logoColor=white)](https://redis.io/)
[![Docker](https://img.shields.io/badge/Docker-Ready-2496ED?style=for-the-badge&logo=docker&logoColor=white)](https://www.docker.com/)
[![License](https://img.shields.io/badge/License-MIT-green?style=for-the-badge)](LICENSE)

[Быстрый старт](#-быстрый-старт) • [API](#-api-endpoints) • [Архитектура](#-архитектура) • [Демо](#-демо)

</div>

---

## 📌 О проекте

Платформа решает проблему безопасного обмена виртуальной валюты в GTA 5 RP между игроками за реальные деньги. Система автоматически выступает гарантом в сделках, устраняя необходимость в ручном модерировании и снижая риски мошенничества.

**Ключевая особенность:** полностью автономная гарант-система, которая отслеживает статусы платежей и автоматически завершает сделки при выполнении условий.

---

## ✨ Возможности

<table>
<tr>
<td width="50%">

### 👤 Пользователи

- ✅ Регистрация с JWT-аутентификацией
- ✅ Безопасное хранение паролей (bcrypt)
- ✅ Профиль с балансом
- ✅ История сделок

</td>
<td width="50%">

### 💼 Торговля

- ✅ Создание объявлений (sell/buy)
- ✅ Автоматический матчинг сделок
- ✅ Гарант-система с вебхуками
- ✅ Статусы сделок в реальном времени

</td>
</tr>
<tr>
<td width="50%">

### 💳 Платежи

- ✅ Интеграция с платежными системами
- ✅ Обработка вебхуков
- ✅ Автоматическое обновление статусов
- ✅ Защита от двойных списаний

</td>
<td width="50%">

### 🛡️ Безопасность

- ✅ JWT токены с expiration
- ✅ Middleware авторизации
- ✅ Валидация входных данных
- ✅ Защита от SQL-инъекций

</td>
</tr>
</table>

---

## 🏗️ Архитектура

Проект реализован по принципам **Clean Architecture** с разделением на слои:

```
┌─────────────────────────────────────────────────────────┐
│                      HTTP Layer                          │
│  ┌──────────────┐  ┌──────────────┐  ┌──────────────┐  │
│  │   Handlers   │  │  Middleware  │  │   Router     │  │
│  └──────────────┘  └──────────────┘  └──────────────┘  │
└─────────────────────────────────────────────────────────┘
                          ↓
┌─────────────────────────────────────────────────────────┐
│                   Business Logic                         │
│  ┌──────────────┐  ┌──────────────┐  ┌──────────────┐  │
│  │ User Service │  │ Deal Service │  │Payment Service│  │
│  └──────────────┘  └──────────────┘  └──────────────┘  │
└─────────────────────────────────────────────────────────┘
                          ↓
┌─────────────────────────────────────────────────────────┐
│                   Data Access                            │
│  ┌──────────────┐  ┌──────────────┐  ┌──────────────┐  │
│  │  User Repo   │  │  Deal Repo   │  │ Payment Repo │  │
│  └──────────────┘  └──────────────┘  └──────────────┘  │
└─────────────────────────────────────────────────────────┘
                          ↓
┌─────────────────────────────────────────────────────────┐
│                   Storage Layer                          │
│         ┌──────────────┐      ┌──────────────┐          │
│         │  PostgreSQL  │      │    Redis     │          │
│         └──────────────┘      └──────────────┘          │
└─────────────────────────────────────────────────────────┘
```

---

## 🛠️ Технологический стек

| Категория           | Технология     | Назначение           |
| ------------------- | -------------- | -------------------- |
| **Язык**            | Go 1.21        | Backend разработка   |
| **База данных**     | PostgreSQL 15  | Хранение данных      |
| **Кэш**             | Redis 7        | Сессии и кэширование |
| **Авторизация**     | JWT            | Токены доступа       |
| **Хэширование**     | bcrypt         | Безопасность паролей |
| **Контейнеризация** | Docker         | Деплой и разработка  |
| **Оркестрация**     | Docker Compose | Локальный запуск     |

---

## 🚀 Быстрый старт

### 1️⃣ Клонирование

```bash
git clone https://github.com/твой-username/gta5-rp-exchange.git
cd gta5-rp-exchange
```

### 2️⃣ Конфигурация

```bash
cp .env.example .env
```

### 3️⃣ Запуск инфраструктуры

```bash
docker compose up -d
```

### 4️⃣ Применение миграций

```bash
make migrate
```

### 5️⃣ Запуск приложения

```bash
make run
```

✅ Сервер доступен на `http://localhost:8080`

---

## 📡 API Endpoints

### 🔐 Аутентификация

| Метод  | Endpoint        | Описание                        | Auth |
| ------ | --------------- | ------------------------------- | ---- |
| `POST` | `/api/register` | Регистрация нового пользователя | ❌   |
| `POST` | `/api/login`    | Получение JWT токена            | ❌   |

### 💼 Объявления

| Метод  | Endpoint                       | Описание                     | Auth |
| ------ | ------------------------------ | ---------------------------- | ---- |
| `POST` | `/api/offers`                  | Создать объявление           | ✅   |
| `GET`  | `/api/offers/active?type=sell` | Получить активные объявления | ✅   |

### 🤝 Сделки

| Метод  | Endpoint                    | Описание               | Auth |
| ------ | --------------------------- | ---------------------- | ---- |
| `POST` | `/api/deals`                | Создать сделку         | ✅   |
| `PUT`  | `/api/deals/status?id={id}` | Обновить статус сделки | ✅   |
| `GET`  | `/api/deals/my`             | Мои сделки             | ✅   |

### 💳 Платежи

| Метод  | Endpoint                | Описание                    | Auth |
| ------ | ----------------------- | --------------------------- | ---- |
| `POST` | `/api/payments`         | Создать платеж              | ✅   |
| `POST` | `/api/payments/webhook` | Вебхук от платежной системы | ❌   |

---

## 🎯 Демо: типичный сценарий использования

<details>
<summary><b>Пошаговый пример работы системы</b></summary>

### 1. Регистрация продавца

```bash
curl -X POST http://localhost:8080/api/register \
  -H "Content-Type: application/json" \
  -d '{
    "username": "seller1",
    "email": "seller@example.com",
    "password": "securepass123"
  }'
```

**Ответ:**

```json
{
	"token": "eyJhbGciOiJIUzI1NiIs...",
	"user": {
		"id": 1,
		"username": "seller1",
		"email": "seller@example.com",
		"balance": 0.0
	}
}
```

### 2. Создание объявления на продажу

```bash
curl -X POST http://localhost:8080/api/offers \
  -H "Authorization: Bearer <token>" \
  -H "Content-Type: application/json" \
  -d '{
    "type": "sell",
    "amount": 1000000,
    "price_per_unit": 0.5
  }'
```

### 3. Покупатель создает сделку

```bash
curl -X POST http://localhost:8080/api/deals \
  -H "Authorization: Bearer <buyer_token>" \
  -H "Content-Type: application/json" \
  -d '{
    "offer_id": 1,
    "amount": 500000
  }'
```

### 4. Система автоматически обрабатывает платеж

```bash
curl -X POST http://localhost:8080/api/payments/webhook \
  -H "Content-Type: application/json" \
  -d '{
    "payment_id": 1,
    "status": "completed"
  }'
```

### 5. Сделка завершена ✅

Статус сделки автоматически обновляется, валюты передаются покупателю.

</details>

---

## 📊 Статусы сделок

```
┌─────────┐      ┌──────────────┐      ┌───────────┐
│ pending │ ───→ │ payment_sent │ ───→ │ completed │
└─────────┘      └──────────────┘      └───────────┘
     │                    │
     ↓                    ↓
┌───────────┐      ┌──────────┐
│ cancelled │      │ disputed │
└───────────┘      └──────────┘
```

| Статус         | Описание                                 |
| -------------- | ---------------------------------------- |
| `pending`      | Сделка создана, ожидает оплаты           |
| `payment_sent` | Оплата отправлена, ожидает подтверждения |
| `completed`    | Сделка успешно завершена                 |
| `cancelled`    | Сделка отменена                          |
| `disputed`     | Сделка оспорена, требуется модерация     |

---

## 🐳 Docker

### Сборка образа

```bash
make docker-build
```

### Запуск в контейнере

```bash
make docker-run
```

### Остановка всех сервисов

```bash
docker compose down
```

---

## 📁 Структура проекта

```
gta5-rp-exchange/
├── cmd/api/                 # Точка входа приложения
├── internal/
│   ├── config/              # Конфигурация из .env
│   ├── handlers/            # HTTP обработчики
│   ├── models/              # Модели данных
│   ├── repository/          # Работа с БД (Data Access Layer)
│   ├── service/             # Бизнес-логика
│   └── middleware/          # Auth, logging middleware
├── pkg/
│   ├── auth/                # JWT утилиты
│   └── validator/           # Валидация данных
├── migrations/              # SQL миграции
├── docker-compose.yml       # Оркестрация контейнеров
├── Dockerfile               # Сборка образа
├── Makefile                 # Удобные команды
└── README.md                # Документация
```

---

## 🔐 Безопасность

- ✅ **bcrypt** для хэширования паролей (cost factor 10)
- ✅ **JWT** с настраиваемым временем жизни токенов
- ✅ **Middleware** для защиты приватных endpoints
- ✅ **Валидация** всех входных данных
- ✅ **Параметризованные запросы** для защиты от SQL-инъекций
- ✅ **CORS** и security headers

---

## 🤝 Contributing

## Contributions welcome! Если хочешь улучшить проект пиши мне.

## 📄 Лицензия

Проект распространяется под лицензией **MIT**.

---

## 👤 Автор

**qWer4Yk**  
Go Backend Developer

- GitHub: [@qWer4Yk](https://github.com/qWer4Yk)

---

<div align="center">

**⭐ Если проект был полезен, поставь звезду!**

[⬆ Наверх](#-gta5-rp-exchange-platform)

</div>
