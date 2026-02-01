# Calculator

Кроссплатформенная библиотека математических функций на Go с настроенным CI/CD пайплайном.

## Функции

| Функция | Описание |
|---------|----------|
| `Add`, `Subtract`, `Multiply`, `Divide` | Базовые арифметические операции |
| `Power`, `SquareRoot`, `Abs`, `Factorial` | Расширенные математические функции |

## Быстрый старт

```bash
# Сборка
go build -o calculator-app ./...

# Запуск тестов
go test -v ./...

# Запуск приложения
./calculator-app
```

## CI/CD

Пайплайн запускается автоматически при push/PR и включает:

- **Сборка и тесты** на Linux, Windows, macOS (Intel + Apple Silicon)
- **Линтинг** — go vet, gofmt
- **Безопасность** — Gosec
- **Деплой** — SSH на удалённый сервер (только main)

## Секреты для деплоя

```
DEPLOY_SSH_KEY  — приватный SSH ключ
DEPLOY_HOST     — адрес сервера
DEPLOY_USER     — пользователь
DEPLOY_PATH     — путь деплоя
```
