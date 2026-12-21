# Тестовая среда

После успешных проверок main задача deploy обновляет Fly.io и проверяет HTTPS /v1/health. Затем testflight архивирует приложение и отправляет его в App Store Connect. Публикации в публичном магазине нет. Пока переключатели не заданы, обе задачи пропускаются.

## Сервер

1. Войти через `flyctl auth login`. Проверить тариф и организацию. Создать отдельное приложение через `flyctl apps create ИМЯ`. Регион по умолчанию — Франкфурт, одна машина с автоостановкой. Возможны расходы.
2. Выпустить токен командой `flyctl tokens create deploy -a ИМЯ`. В GitHub → Settings → Secrets and variables → Actions сохранить его как repository secret FLY_API_TOKEN. Добавить repository variables FLY_APP (только имя) и DEPLOY_ENABLED=true.
3. В Actions → Checks → Run workflow выбрать main. Проверить https://ИМЯ.fly.dev/v1/health. При необходимости выделить приложению публичные адреса через Fly Dashboard. До настройки авторизации сервер принимает только проверку доступности.

## Подпись и TestFlight

1. В Apple Developer зарегистрировать явный App ID. Создать запись iOS в App Store Connect с тем же Bundle ID. В GitHub добавить variables BUNDLE_ID и APPLE_TEAM_ID (10 символов).
2. В App Store Connect → Users and Access → Integrations создать командный API key с правами на подпись и загрузку. Проверить доступ к облачной подписи и действующие соглашения. В GitHub repository secrets добавить ASC_KEY_ID, ASC_ISSUER_ID и ASC_KEY_P8 (полный текст файла .p8 с переносами строк). Не добавлять ключи в Git или сообщения. Ограничить доступ к изменениям main доверенными участниками.
3. Установить TESTFLIGHT_ENABLED=true в Variables и запустить Checks на main. После обработки Apple ответить на вопросы об экспортном контроле, если появятся.
4. В TestFlight → Internal Testing создать группу с автоматической раздачей, добавить свой аккаунт App Store Connect и первую сборку, если нужно. Принять приглашение на iPhone в TestFlight. Нажать «Проверить соединение». Ожидается «Сервер доступен».

Чтобы остановить новые загрузки, установить TESTFLIGHT_ENABLED=false. DEPLOY_ENABLED=false отключает обе задачи, но не удаляет запущенный сервер. Для отката вернуть нужные изменения через git revert и отправить в main.
