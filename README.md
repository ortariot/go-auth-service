# Практическое задание: Безопасный сервис аутентификации

## 🎯 Цель задания

Разработать безопасный REST API сервис с функциями регистрации и аутентификации пользователей на Go.

## 📋 Что нужно реализовать

### Обязательный функционал:
- ✅ **Регистрация пользователя** с хешированием пароля (bcrypt)
- ✅ **Вход в систему** с выдачей JWT токена
- ✅ **Защищенный эндпоинт** для получения профиля (требует JWT)
- ✅ **Защита от SQL-инъекций** (параметризованные запросы)

### API эндпоинты:
| Метод | Путь | Описание | Требует токен |
|-------|------|----------|--------------|
| POST | `/register` | Регистрация пользователя | Нет |
| POST | `/login` | Вход в систему | Нет |
| GET | `/profile` | Получить профиль | **Да** |
| GET | `/health` | Проверка состояния | Нет |

## 🏗️ Структура проекта

```
secure-service/
├── main.go              # Главный файл с запуском сервера
├── handlers.go          # HTTP обработчики
├── models.go            # Структуры данных
├── database.go          # Работа с БД
├── auth.go              # JWT и bcrypt
├── middleware.go        # Проверка токена
├── docker-compose.yml   # PostgreSQL в Docker
├── init.sql             # Схема БД
├── .env                 # Конфигурация (создать из .env.example)
├── go.mod               # Зависимости
├── docs/                # Swagger документация (генерируется `swag init`)
└── README.md           # Этот файл
```

## 🚀 Быстрый старт

### 1. Настройка окружения

```bash
# Создайте .env файл из примера
cp .env.example .env

# ВАЖНО: Измените JWT_SECRET в .env на свой ключ (минимум 32 символа)
nano .env
```

### 2. Запуск базы данных

```bash
# Запустите PostgreSQL в Docker
docker-compose up -d

# Проверьте, что БД запустилась
docker-compose ps
```

### 3. Установка зависимостей

```bash
# Скачайте Go модули
go mod download
```

## 🧪 Тестирование API

### 1. Проверка здоровья сервиса
```bash
curl http://localhost:8080/health
```

### 2. Регистрация пользователя
```bash
curl -X POST http://localhost:8080/register \
  -H "Content-Type: application/json" \
  -d '{
    "email": "user@example.com",
    "username": "testuser",
    "password": "SecurePass123"
  }'
```

### 3. Вход в систему
```bash
curl -X POST http://localhost:8080/login \
  -H "Content-Type: application/json" \
  -d '{
    "email": "user@example.com",
    "password": "SecurePass123"
  }'
```

### 4. Получение профиля (с токеном)
```bash
# Замените YOUR_JWT_TOKEN на токен из ответа /login
curl http://localhost:8080/profile \
  -H "Authorization: Bearer YOUR_JWT_TOKEN"
```

## Swagger (OpenAPI документация)

Интерактивная документация API генерируется из комментариев в коде
([swaggo/swag](https://github.com/swaggo/swag)) и доступна после запуска сервера:

- **Swagger UI:** http://localhost:8080/swagger/index.html
- **Спецификация OpenAPI:** http://localhost:8080/swagger/doc.json


### Перегенерация документации после изменения кода

```bash
go install github.com/swaggo/swag/cmd/swag@latest
swag init
go run *.go
```