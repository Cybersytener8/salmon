# Salmon

Рабочая папка для сервера и нативного клиента iPhone. Открывайте её как корень проекта в Codex. Старый редактор Windows и его данные остаются отдельно.

## Сервер

В папке server с Go 1.25 выполните `go run .`. Альтернативный запуск из корня с Docker Desktop — `docker compose up --build`. Используйте один способ за раз.

Проверка в PowerShell — `Invoke-RestMethod http://127.0.0.1:8080/v1/health`. Ожидается status со значением ok. Порт меняется через SALMON_ADDR для запуска без Docker. API пока поддерживает только проверку доступности.

## iPhone

На Mac с Xcode, установленным симулятором iPhone и Homebrew выполните из корня

```bash
brew install xcodegen
bash ios/test.sh
open ios/Salmon.xcodeproj
```

Запустите сервер на этом же Mac. В Xcode выберите схему Salmon, симулятор iPhone с iOS 17+ и Run. Нажмите «Проверить соединение». Debug в симуляторе использует localhost:8080.

Для устройства выберите свою Team и уникальный Bundle ID в ios/project.yml или настройках подписи Xcode. Задайте SALMON_API_URL в Scheme → Run → Arguments → Environment Variables, указав доступный устройству HTTPS-адрес без /v1. Для распространения потребуется отдельная конфигурация адреса и подписи.

## Разработка

[Правила ИИ](AGENTS.md) · [Очередь задач](docs/backlog.md) · [Ответ API](contracts/health.json)

GitHub Actions после публикации запускает проверки Linux и macOS при push и pull request. Деплой и отправка в App Store не настроены.
