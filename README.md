# API-тесты для проекта https://testboard.avito.com/

## Полезные ссылки

1. [Swagger-спецификация](https://testboard.avito.com/swagger/index.html)
2. [Техническое задание](https://docs.google.com/document/d/1IZ9SxEcePoQT6lyEmukycp1qNok4HZtok73UQnPwKSA/edit?usp=sharing)
3. [Библиотека для написания API-тестов](https://github.com/steinfletcher/apitest)
4. [Мощная библиотека анализа JSON для Go](https://github.com/tidwall/gjson)

## Запуск тестов

1. Установите любое IDE для разработки: [Jetbrains GoLand](https://www.jetbrains.com/ru-ru/go/) (Платное или по студенческой лицензии), [VS Code](https://code.visualstudio.com/) (бесплатное).
2. Установите [Git](https://git-scm.com/install/) на компьютер
3. [Установите](https://go.dev/doc/install) Go версии 1.25.1
4. [Настройте](https://docs.github.com/ru/authentication/connecting-to-github-with-ssh) доступ к своему Github-аккаунту
   по SSH-ключу.
5. Склонируйте себе репозиторий: `git clone <путь к вашему репозиторию>`
6. Подтяните необходимые зависимости через команду в корне проекта:

```bash
   go mod tidy
```

7. В файле `.env.override` (создайте его в корне, если нет) выставьте правильные значения для переменных окружения:

```
TEST_LOGIN=your_login
TEST_PASSWORD=your_password
TEST_BUYER_LOGIN=buyer_login
TEST_BUYER_PASSWORD=buyer_password
```

8. Для запуска всех тестов достаточно выполнить команду в корне проекта:

```bash
  go test -v ./...
```

9. Отдельный пакет с тестами можно запустить командой:

```bash
  go test -v ./tests/scenarios/myAdvertisement/
```

## Логирование

Для включения логирования request/response в консоль: выставьте переменную окружения `DEBUG=true` в
`.env.override`

## Запуск линтера

1. Установить приложение [golangci-lint](https://golangci-lint.run/docs/welcome/install/local/)
2. Запуск линтера (из корня репозитория):

```bash
  golangci-lint run
```

## UI-тесты Testboard

Два сценария Playwright находятся в `web-tests/tests/practice/login.spec.js`. Первый открывает форму входа и проверяет обе ошибки обязательных полей. Второй входит через API, открывает профиль через меню пользователя и сверяет email с настройками учебного аккаунта.

В `web-tests/pages/` находятся локаторы и действия страниц. Фикстура `authedPage` в `fixtures/auth.fixture.js` использует `helpers/auth.js` для получения сессии и записи в localStorage до открытия главной страницы. Модуль `configs/environment.js` загружает настройки стенда и учётные данные.

Из корня репозитория выполните (Node.js 22.15 или новее):

```bash
cd web-tests
npm ci
npx playwright install chromium
```

Для теста профиля скопируйте `.env.example` в `.env` в каталоге `web-tests` и заполните `E2E_USER_EMAIL` и `E2E_USER_PASSWORD` данными существующего аккаунта Testboard. Гостевой тест можно запустить сразу после установки.

```bash
npm test -- tests/practice -g "Пустая форма"
npm test -- tests/practice -g "Вход через API"
npm test -- tests/practice --repeat-each=3
npm run report
```
