# Skullgirls 2nd Encore — Glicko-2 Ranked Ladder

Веб-приложение для отслеживания рейтинга игроков в Skullgirls 2nd Encore. Бэкенд на Go (REST API), фронтенд на Next.js, база данных PostgreSQL. Рейтинг считается по системе Glicko-2, поверх которой отображаются ранги Danisen (1st Dan – 15th Dan).

---

## Содержание

- [Архитектура](#архитектура)
- [Структура проекта](#структура-проекта)
- [Бэкенд: пакеты и что они делают](#бэкенд-пакеты-и-что-они-делают)
- [Фронтенд: страницы и компоненты](#фронтенд-страницы-и-компоненты)
- [API эндпоинты](#api-эндпоинты)
- [Схема базы данных](#схема-базы-данных)
- [Система рейтинга Glicko-2](#система-рейтинга-glicko-2)
- [Ранги Danisen](#ранги-danisen)
- [Аутентификация](#аутентификация)
- [Запуск для разработки](#запуск-для-разработки)
- [Переменные окружения](#переменные-окружения)
- [Docker](#docker)
- [Что можно доработать](#что-можно-доработать)

---

## Архитектура

```
┌─────────────┐       ┌──────────────┐       ┌────────────┐
│  Next.js    │──API──│  Go Backend  │──SQL──│ PostgreSQL │
│  :3000      │       │  :8080       │       │  :5432     │
└─────────────┘       └──────────────┘       └────────────┘
                             │
                       Steam OpenID
```

- **Фронтенд** — Next.js 16 (App Router), Tailwind CSS, TanStack Query. Общается с бэкендом по HTTP, авторизация через httpOnly cookie.
- **Бэкенд** — Go, роутер chi, драйвер pgx, миграции golang-migrate. Отдаёт JSON API. Принимает результаты матчей, пересчитывает рейтинг Glicko-2, хранит всё в PostgreSQL.
- **БД** — PostgreSQL 16. Две таблицы: `players` и `matches`.

---

## Структура проекта

```
go-glicko-ladder/
├── backend/
│   ├── cmd/server/main.go           # Точка входа: собирает зависимости, поднимает HTTP-сервер
│   ├── internal/
│   │   ├── config/config.go         # Загрузка конфига из переменных окружения
│   │   ├── database/
│   │   │   ├── postgres.go          # Подключение к БД (pgx pool) + запуск миграций
│   │   │   └── migrations/
│   │   │       ├── 001_init.up.sql  # Создание таблиц players и matches
│   │   │       └── 001_init.down.sql
│   │   ├── glicko2/
│   │   │   ├── glicko2.go           # Реализация алгоритма Glicko-2
│   │   │   └── glicko2_test.go      # Тесты (проверка по примеру из статьи Гликмана)
│   │   ├── danisen/ranks.go         # Маппинг рейтинга → ранг Danisen (1–15)
│   │   ├── models/
│   │   │   ├── player.go            # Структура Player + JSON-теги
│   │   │   └── match.go             # Структура Match + DTO для запросов
│   │   ├── repository/
│   │   │   ├── player_repo.go       # CRUD-операции с таблицей players
│   │   │   └── match_repo.go        # CRUD-операции с таблицей matches (с JOIN имён)
│   │   ├── service/
│   │   │   ├── ladder.go            # Бизнес-логика: обработка матча, пересчёт рейтинга
│   │   │   └── auth.go              # Steam OpenID + JWT + загрузка Steam-профиля
│   │   ├── handler/
│   │   │   ├── response.go          # Хелперы writeJSON / writeError
│   │   │   ├── player_handler.go    # GET /api/players, GET /api/players/:steamId, ...
│   │   │   ├── match_handler.go     # POST /api/matches, GET /api/matches/recent
│   │   │   ├── auth_handler.go      # Steam login/callback/logout/me
│   │   │   └── admin_handler.go     # Админские эндпоинты (только при ENABLE_ADMIN=true)
│   │   └── middleware/
│   │       ├── auth.go              # JWT-мидлварь: проверяет cookie "token"
│   │       └── admin.go             # Гейт: блокирует запросы если админка выключена
│   ├── Dockerfile
│   ├── go.mod / go.sum
│   └── .env.example
├── frontend/
│   ├── src/
│   │   ├── app/
│   │   │   ├── layout.tsx           # Корневой лейаут: Providers + Navbar + main
│   │   │   ├── providers.tsx        # QueryClientProvider (TanStack Query)
│   │   │   ├── globals.css          # Глобальные стили, тёмная тема
│   │   │   ├── page.tsx             # Главная: герой-секция, статистика, последние матчи
│   │   │   ├── danisen/page.tsx     # Таблица лидеров с бейджами Danisen
│   │   │   ├── download/page.tsx    # Заглушка "Coming Soon"
│   │   │   ├── admin/page.tsx       # Админ-панель: формы добавления игроков/матчей
│   │   │   └── player/[steamId]/page.tsx  # Профиль игрока: статы + история матчей
│   │   ├── components/
│   │   │   ├── Navbar.tsx           # Навбар с навигацией и кнопкой Steam-логина
│   │   │   └── DanisenBadge.tsx     # Цветной бейдж ранга Danisen
│   │   └── lib/
│   │       ├── api.ts               # Обёртка над fetch для всех API-вызовов
│   │       ├── types.ts             # TypeScript-интерфейсы (Player, Match, ...)
│   │       └── utils.ts             # Хелперы: formatTimeAgo, rankName
│   ├── Dockerfile
│   ├── next.config.ts
│   └── package.json
├── docker-compose.yml               # PostgreSQL + backend + frontend
├── .env.example
└── README.md
```

---

## Бэкенд: пакеты и что они делают

### `config`
Загружает конфигурацию из переменных окружения. Поддерживает `.env` файл (через godotenv). Если обязательные переменные (`DATABASE_URL`, `JWT_SECRET`, `STEAM_API_KEY`) не заданы — сервер не запустится.

### `database`
- `Connect()` — создаёт пул соединений pgx, делает ping для проверки связи.
- `RunMigrations()` — встраивает SQL-файлы миграций через `embed.FS` и применяет их при старте сервера. Если миграции уже применены — это не ошибка.

### `glicko2`
Полная реализация алгоритма Glicko-2 по [статье Марка Гликмана](http://www.glicko.net/glicko/glicko2.pdf). Ключевые функции:
- `Update(player, results)` — пересчитывает рейтинг, RD и волатильность по результатам рейтингового периода.
- `UpdateSingle(p1, p2, score)` — удобная обёртка для одного матча: обновляет обоих игроков и возвращает оба результата.

Тесты проверяют соответствие эталонному примеру из статьи (игрок 1500/200/0.06 играет 3 матча — ожидается рейтинг ~1464.06, RD ~151.52).

### `danisen`
Маппинг рейтинга в ранг Danisen по формуле: `rank = floor((rating - 1000) / 100) + 1`, зажатый в диапазон 1–15. Рейтинг 1500 = 6th Dan. `RankName()` возвращает строку вида "5th Dan".

### `models`
Структуры данных Go с JSON-тегами. `Match` содержит поля `player1_name`, `player2_name`, `player1_avatar`, `player2_avatar` — они заполняются через JOIN в SQL, а не хранятся в таблице `matches`.

### `repository`
Слой доступа к данным. Работает напрямую с `pgxpool.Pool`.
- `PlayerRepo` — CRUD игроков, лидерборд (ORDER BY rating DESC), сброс рейтинга до дефолтов.
- `MatchRepo` — создание матчей, выборка последних матчей (с JOIN на таблицу `players` для подтягивания имён и аватарок).

### `service`
Бизнес-логика.
- `LadderService.ProcessMatch()` — основной метод. Загружает обоих игроков → вызывает Glicko-2 → обновляет рейтинги и ранги Danisen → сохраняет матч со снимками "до/после".
- `AuthService` — Steam OpenID (редирект → callback → верификация), генерация/валидация JWT, загрузка Steam-профиля (имя + аватарка) через Steam Web API (`GetPlayerSummaries v2`).

### `handler`
HTTP-обработчики. Принимают `http.Request`, отдают JSON. Используют `chi.URLParam()` для URL-параметров, `json.NewDecoder` для тела запроса. Ошибки отдаются в формате `{"error": "текст"}`.

### `middleware`
- `RequireAuth` — читает cookie `token`, валидирует JWT, кладёт `steam_id` в контекст запроса. Без валидного токена — 401.
- `RequireAdmin` — если `ENABLE_ADMIN != true`, возвращает 403 на все запросы.

### `cmd/server/main.go`
Точка входа. Собирает все зависимости вручную (без DI-фреймворка): config → migrations → pool → repos → services → handlers → router → ListenAndServe. Роутер chi с CORS, логгером и recovery-мидлварью.

---

## Фронтенд: страницы и компоненты

| Маршрут | Файл | Описание |
|---------|------|----------|
| `/` | `page.tsx` | Главная: заголовок, счётчики (игроки/матчи), лента последних 5 матчей |
| `/danisen` | `danisen/page.tsx` | Таблица лидеров: ранг, имя, рейтинг, RD. Имена — ссылки на профиль |
| `/download` | `download/page.tsx` | Заглушка "Coming Soon" для будущего клиента |
| `/admin` | `admin/page.tsx` | 4 формы: добавить игрока, отправить матч, сбросить рейтинг, удалить игрока |
| `/player/[steamId]` | `player/[steamId]/page.tsx` | Профиль: аватар, имя, Danisen-бейдж, статы, последние 10 матчей |

### Ключевые компоненты
- `Navbar` — навигация + кнопка "Login with Steam" (или имя пользователя + Logout если залогинен). Проверяет авторизацию через `GET /api/auth/me`.
- `DanisenBadge` — цветной бейдж ранга. Цвета зависят от диапазона: серый (1–3), синий (4–6), зелёный (7–9), золотой (10–12), фиолетовый (13–15).

### API-клиент (`lib/api.ts`)
Обёртка над `fetch` с `credentials: "include"` (для передачи cookies). Все методы типизированы. При ошибке HTTP выбрасывает `Error` с текстом из `{"error": "..."}`.

---

## API эндпоинты

### Публичные (без авторизации)
| Метод | Путь | Описание |
|-------|------|----------|
| GET | `/api/players?limit=50&offset=0` | Лидерборд, сортировка по рейтингу |
| GET | `/api/players/:steamId` | Профиль игрока |
| GET | `/api/players/:steamId/matches?limit=10` | Последние матчи игрока |
| GET | `/api/stats` | Общая статистика (кол-во игроков и матчей) |
| GET | `/api/matches/recent?limit=20` | Последние матчи |

### Авторизация
| Метод | Путь | Описание |
|-------|------|----------|
| GET | `/api/auth/steam` | Редирект на Steam OpenID |
| GET | `/api/auth/steam/callback` | Callback от Steam → создание игрока → JWT cookie → редирект на фронт |
| POST | `/api/auth/logout` | Очистка cookie |
| GET | `/api/auth/me` | Текущий пользователь (требует cookie) |

### Авторизованные
| Метод | Путь | Описание |
|-------|------|----------|
| POST | `/api/matches` | Отправить результат матча `{opponent_steam_id, winner_steam_id}` |

### Админские (только при `ENABLE_ADMIN=true`)
| Метод | Путь | Описание |
|-------|------|----------|
| POST | `/api/admin/players` | Добавить игрока `{steam_id, display_name}` |
| POST | `/api/admin/matches` | Отправить матч `{player1_steam_id, player2_steam_id, winner_steam_id}` |
| POST | `/api/admin/reset/:steamId` | Сбросить рейтинг игрока до дефолтов |
| DELETE | `/api/admin/players/:steamId` | Удалить игрока |

---

## Схема базы данных

### Таблица `players`
| Колонка | Тип | Описание |
|---------|-----|----------|
| `steam_id` | TEXT PK | Steam 64-bit ID |
| `display_name` | TEXT | Имя из Steam-профиля |
| `avatar_url` | TEXT | URL аватарки из Steam |
| `rating` | DOUBLE PRECISION | Рейтинг Glicko-2 (дефолт: 1500) |
| `rd` | DOUBLE PRECISION | Rating Deviation (дефолт: 350) |
| `volatility` | DOUBLE PRECISION | Волатильность (дефолт: 0.06) |
| `danisen_rank` | INTEGER | Ранг 1–15, вычисляется из рейтинга |
| `created_at` | TIMESTAMPTZ | Дата регистрации |
| `last_updated` | TIMESTAMPTZ | Дата последнего изменения рейтинга |

Индексы: `idx_players_rating DESC`, `idx_players_danisen_rank`.

### Таблица `matches`
| Колонка | Тип | Описание |
|---------|-----|----------|
| `id` | BIGSERIAL PK | |
| `player1_steam_id` | TEXT FK → players | |
| `player2_steam_id` | TEXT FK → players | |
| `winner_steam_id` | TEXT | Должен совпадать с одним из игроков (CHECK constraint) |
| `player1_rating_before/after` | DOUBLE PRECISION | Снимок рейтинга до/после матча |
| `player2_rating_before/after` | DOUBLE PRECISION | |
| `created_at` | TIMESTAMPTZ | |

Индексы: `idx_matches_player1`, `idx_matches_player2`, `idx_matches_created_at DESC`.

Имена и аватарки игроков **не хранятся** в таблице `matches` — они подтягиваются через JOIN при выборке.

---

## Система рейтинга Glicko-2

[Статья Гликмана (PDF)](http://www.glicko.net/glicko/glicko2.pdf)

Каждый игрок имеет три параметра:
- **Rating** (рейтинг) — "сила" игрока. Дефолт: 1500.
- **RD** (Rating Deviation) — неопределённость рейтинга. Чем меньше — тем точнее. Дефолт: 350. Растёт при неактивности.
- **Volatility** (волатильность) — насколько рейтинг "нестабилен". Дефолт: 0.06.

После каждого матча оба игрока получают пересчёт всех трёх параметров. Победа над сильным соперником даёт больше рейтинга, чем победа над слабым. Если у соперника большой RD (неточный рейтинг), результат матча меньше влияет на твой рейтинг.

Системная константа τ (tau) = 0.6. Контролирует скорость изменения волатильности.

---

## Ранги Danisen

15 рангов, привязанных к диапазонам рейтинга:

| Ранг | Рейтинг |
|------|---------|
| 1st Dan | < 1100 |
| 2nd Dan | 1100 – 1199 |
| 3rd Dan | 1200 – 1299 |
| 4th Dan | 1300 – 1399 |
| 5th Dan | 1400 – 1499 |
| 6th Dan | 1500 – 1599 |
| 7th Dan | 1600 – 1699 |
| 8th Dan | 1700 – 1799 |
| 9th Dan | 1800 – 1899 |
| 10th Dan | 1900 – 1999 |
| 11th Dan | 2000 – 2099 |
| 12th Dan | 2100 – 2199 |
| 13th Dan | 2200 – 2299 |
| 14th Dan | 2300 – 2399 |
| 15th Dan | >= 2400 |

Ранг пересчитывается автоматически после каждого матча.

---

## Аутентификация

1. Пользователь нажимает "Login with Steam" → GET `/api/auth/steam` → редирект на Steam OpenID.
2. Steam подтверждает личность → редирект на `/api/auth/steam/callback`.
3. Бэкенд проверяет OpenID-ответ (через POST обратно в Steam с `check_authentication`).
4. Если игрок новый — вызывается Steam Web API (`GetPlayerSummaries`) для получения имени и аватарки, создаётся запись в БД с дефолтным рейтингом.
5. Генерируется JWT (HS256, срок жизни 7 дней), ставится в httpOnly cookie `token`.
6. Редирект на фронтенд.

Фронтенд проверяет авторизацию через `GET /api/auth/me` — если cookie есть и JWT валиден, возвращается объект игрока.

---

## Запуск для разработки

### Требования
- Go 1.21+
- Node.js 20+
- Docker (для PostgreSQL)

### 1. Запустить PostgreSQL
```bash
docker compose up -d postgres
```

### 2. Запустить бэкенд
```bash
cd backend
cp .env.example .env
# Отредактировать .env — вписать настоящий STEAM_API_KEY
go run ./cmd/server
```
Сервер стартует на `http://localhost:8080`.

### 3. Запустить фронтенд
```bash
cd frontend
npm install
NEXT_PUBLIC_API_URL=http://localhost:8080 npm run dev
```
Фронтенд стартует на `http://localhost:3000` (или следующем свободном порту).

### 4. Проверить
- Открыть `http://localhost:3000` — главная страница.
- `http://localhost:3000/admin` — админка (если `ENABLE_ADMIN=true`).
- `http://localhost:8080/api/stats` — API отвечает JSON.

---

## Переменные окружения

| Переменная | Обязательная | Дефолт | Описание |
|-----------|:----:|--------|----------|
| `DATABASE_URL` | да | — | Строка подключения к PostgreSQL |
| `JWT_SECRET` | да | — | Секрет для подписи JWT-токенов. Любая длинная строка |
| `STEAM_API_KEY` | да | — | Ключ Steam Web API. Получить: https://steamcommunity.com/dev/apikey |
| `PORT` | нет | `8080` | Порт HTTP-сервера |
| `BASE_URL` | нет | `http://localhost:8080` | Внешний URL бэкенда (для Steam callback) |
| `FRONTEND_URL` | нет | `http://localhost:3000` | URL фронтенда (для CORS и редиректов после логина) |
| `ENABLE_ADMIN` | нет | `false` | Включить админские эндпоинты. Ставить `true` только для разработки |

---

## Docker

Полный запуск через Docker Compose:
```bash
STEAM_API_KEY=ваш-ключ docker compose up --build
```

Поднимутся три контейнера: PostgreSQL (:5432), бэкенд (:8080), фронтенд (:3000).

---

## Что можно доработать

Список фич и улучшений, которые не реализованы в текущей версии:

- **Страница Download** — сейчас заглушка. Когда будет готов клиент для автоматической отправки матчей — добавить ссылку на скачивание.
- **Пагинация на лидерборде** — сейчас грузится топ-100. Для большого количества игроков нужна постраничная навигация.
- **Поиск игроков** — по имени или Steam ID.
- **Обновление профиля** — периодическая подтяжка актуального имени/аватарки из Steam (сейчас только при регистрации).
- **Инфляция RD** — при неактивности RD должен расти со временем. Сейчас RD растёт только через `Update()` без результатов, но это нигде не вызывается по расписанию.
- **История рейтинга** — график изменения рейтинга игрока по матчам.
- **Подтверждение матчей** — сейчас матч засчитывается сразу. Можно добавить подтверждение от второго игрока.
- **Мобильная адаптация навбара** — гамбургер-меню для мобильных.
- **Rate limiting** — защита от спама эндпоинтов.
- **Тесты** — unit-тесты есть только для Glicko-2. Нужны тесты для хендлеров, сервисов и репозиториев.
- **CI/CD** — GitHub Actions для автосборки и деплоя.
