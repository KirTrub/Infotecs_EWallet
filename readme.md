# Infotecs E-Wallet (Test Assignment)

Тестовое задание для компании **ИнфоТеКС** — реализация backend-сервиса, имитирующего простую платёжную систему.

Сервис позволяет:
- Получить баланс кошелька
- Выполнить перевод между кошельками
- Получить историю последних транзакций

Проект полностью контейнеризирован и запускается через Docker Compose.

---

##  Стек технологий

- **Go 1.25**
- **Fiber v3**
- **PostgreSQL 16**
- **sqlx** 
- **golang-migrate** 
- **Docker / Docker Compose**
- **shopspring/decimal**

---

##  API Эндпоинты

### 1.Получить баланс кошелька

```

GET /wallet/:id

```

#### Пример запроса:

```

GET /wallet/abc123

````

#### Ответ:

```json
{
  "id": "abc123",
  "balance": "1000.50"
}
````

#### Возможные ошибки:

* `404` — Wallet not found
* `500` — Internal error

---

### 2. Выполнить перевод

```
POST /send
```

#### Тело запроса:

```json
{
  "from": "wallet1",
  "to": "wallet2",
  "amount": "100.00"
}
```

#### Возможные ошибки:

* `400` — Insufficient funds
* `400` — Invalid amount
* `400` — Wallets are the same
* `404` — Wallet not found
* `500` — Internal error

---

### 3. Получить последние N транзакций

```
GET /transactions?count=N
```

#### Пример:

```
GET /transactions?count=5
```

#### Ответ:

```json
[
  {
    "id": "tx1",
    "from": "wallet1",
    "to": "wallet2",
    "amount": "100.00",
    "status": "OK"
  }
]
```

#### Ошибки:

* `400` — Invalid request
* `500` — Internal error

---

## База данных

Используется PostgreSQL.

Переменные окружения (из `.env`):

```
APP_PORT=8080

DB_HOST=db
DB_PORT=5432
DB_NAME=ewallet_db
DB_USER=ewallet_user
DB_PASSWORD=ewallet
DB_SSLMODE=disable
```

---

## Запуск через Docker Compose

### 1. Клонировать репозиторий

```bash
git clone https://github.com/KirTrub/Infotecs_EWallet.git
cd Infotecs_EWallet
```

### 2. Запустить сервис

```bash
docker-compose up --build
```

Сервис будет доступен по адресу:

```
http://localhost:8080
```

PostgreSQL:

```
localhost:5431
```



