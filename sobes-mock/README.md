# Tele2 Space | Sobes Mock API

**Версия 2.0.0 · Снимок 10.12.2026 · DEV/MVP only**

Локальный имитатор интеграции с Sobes для Altel Digital Hack v4. Повторяет пять подтверждённых GET-маршрутов HR API и отдельно имитирует обнаруженный публичный запрос быстрого отклика. Не подключается к Sobes, CRM, кандидатам и внешним сервисам. Не является официальным SDK или согласованным Production API.

## 1. Быстрый запуск

```bash
docker compose up --build
```

API: `http://localhost:4010`. Из другого контейнера в той же compose-сети: `http://sobes-mock:4010`.

Без Docker (Python 3.10+, без установки пакетов):

```bash
python server.py
```

Проверка:

```bash
curl -s http://localhost:4010/health
curl -s 'http://localhost:4010/hr/vacancies?page=1&limit=10&status=PUBLISHED' \
  -H 'Authorization: Bearer mock-token'
```

Настройки интеграции в вашем Go/Java backend (имена переменных рекомендованы, не навязаны продукту):

```dotenv
SOBES_BASE_URL=http://sobes-mock:4010
SOBES_TOKEN=mock-token
SOBES_PUBLIC_BASE_URL=http://sobes-mock:4010
```

Вне Docker используйте `localhost`. Dummy-токен `mock-token` специально не имеет отношения к Sobes. Настраивается `MOCK_TOKEN`. Не используйте реальные токены в локальной разработке. В Production замену базового URL, токена и доступов выполняют после согласования; публичный URL и официальный HR API могут отличаться. Не направляйте mock payload в Production.

## 2. Маршруты

| Метод | Путь | DTO из исходного HR Swagger | Auth в моке |
|---|---|---|---|
| GET | `/hr/vacancies` | `VacanciesPaginateResultDto` → `PaginatedVacancysDto` | Bearer |
| GET | `/hr/vacancies/{id}` | `VacancyDto` | Bearer |
| GET | `/hr/categories` | `CategoriesPaginateResultDto` | Bearer |
| GET | `/hr/dictionaries/vacancy-categories` | `DVacancyCategoriesPaginateResultDto` | Нет (как в выгрузке Swagger) |
| GET | `/hr/dictionaries/cities` | `DCitiesPaginateResultDto` | Нет (как в выгрузке Swagger) |
| POST | `/api/candidate-crmboard/quick-response` | Нет в HR Swagger; наблюдаемый request, синтетический response | Нет |
| GET | `/openapi.json` | Адаптированный профиль мока | Нет |
| GET | `/vacancy/{vacancyIdNumber}` и `/vacancy/{vacancyIdNumber}/quick-response` | Только локальные заглушки публичных ссылок | Нет |

Импортируйте `openapi.mock.json` в Swagger Editor / Postman / Insomnia. Это реконструированный профиль, а не оригинальная полная спецификация; см. CONTRACT_DIFF.md.

GET-параметры из Swagger: `page` (default 1), `limit` (default 10), `sortField` (default `_id`), `sortValue` (`1` / `-1`), `searchText`. Для вакансий дополнительно `status`, `statuses`, `cityIds`, `isBotConfigured`, `filialsIds`, `departmentsIds`, `divisionsIds`, `assignedHrUserIds`. Мок поддерживает массивы repeated query / comma-separated / `[]`; поведение этих форматов в Production ещё требует проверки. Поиск реализован без учёта регистра по названию, не предполагает идентичность алгоритму Sobes.

```bash
curl -s 'http://localhost:4010/hr/vacancies/6afaf85209f55800e1cb9332' \
  -H 'Authorization: Bearer mock-token'
curl -s 'http://localhost:4010/hr/vacancies?status=PUBLISHED&cityIds=629856c3d77b67970227dbff&limit=100' \
  -H 'Authorization: Bearer mock-token'
curl -s 'http://localhost:4010/hr/dictionaries/vacancy-categories?page=2&limit=100'
```

Для API-ответов список и детализация используют один источник, чтобы ID, статус, город и описание не расходились. Условие отображения на портале: `status == PUBLISHED`, `isHidden != true`, `isDeleted != true`; отсутствие флагов оценивайте согласно согласованному контракту. Запрос `status=PUBLISHED` сам по себе не обязан исключать скрытые записи. Не фильтровать по `selected` в справочнике городов без подтверждения семантики.

## 3. Данные и происхождение

* `data/vacancies.json`: **155 из 155 уникальных опубликованных вакансий** из полной выгрузки пользователя `sobes_tele2_all_vacancies.json` (10.12.2026, 22:21 по Алматы; 11 страниц, ошибок нет). Все названия, ID, номера, описания, доступные даты, зарплаты, настройки форм и профессиональные метатеги сохранены. 109 RESPONSE_FORM, 29 INTERVIEW_AND_TESTS, 17 AI_CHAT_BOT; 143 KZT, 12 RUB. У 18 вакансий есть хотя бы одна граница зарплаты, у 94 заполнена профессия в metatags. Описания после нормализации Quill семантически совпадают с исходными во всех 155 записях. Это снимок публичного сайта, не фактическая выдача HR API.
* `data/source-manifest.json`: метаданные выгрузки и контрольные количества.
* `data/vacancy-categories.json`: 175 профессий из фактического ответа справочника. Не равны четырём карьерным направлениям Tele2. Маппинг направлений согласовывается отдельно.
* `data/categories.json`: 6 пользовательских категорий Sobes, реконструированы по ранее предоставленному ответу. ID/названия/описания сохранены; технические даты синтетические.
* `data/cities.json`: 17 записей (5 ранее известных + 12 добавленных из фактических связей вакансий). Все 15 уникальных идентификаторов городов из каталога покрыты. Это не полный официальный справочник из 254 записей; координаты и даты неизвестны или синтетические. Один идентификатор соответствует нестандартной строке «Алматы - в офисе, в других города - удаленно», сохранённой без исправления.
* Служебный пользователь, недостающие технические даты и служебные значения синтетические. Публичные агрегированные `stats.views` и `stats.responses` сохранены как снимок; неизвестные счётчики ожидания синтетические (0). Токены, cookies, кандидаты, контакты рекрутеров, внутренние логи, scoringProps, вопросы интервью и тесты не включены. Резюме не загружаются. Не использовать технические mock-поля как бизнес-факты.

## 4. Негативные сценарии и расширенная выборка

Заголовки `X-Mock-*` существуют **только в локальном моке**, удалять при переключении на Sobes.

| Заголовок | Результат |
|---|---|
| `X-Mock-Dataset: extended` | Реальные 155 + 7 синтетических (162 всего). Содержит ARCHIVED, DRAFT, скрытую, удалённую, зарплатную, сменную, неполную, резюме-обязательную запись. |
| `X-Mock-Scenario: empty` | Пустой каталог, `totalDocs=0`, `totalPages=1`. |
| `X-Mock-Scenario: sparse-list` | Пустые описания в списке, детали сохранены. |
| `X-Mock-Scenario: unauthorized` | 401 |
| `X-Mock-Scenario: forbidden` | 403 |
| `X-Mock-Scenario: rate-limit` | 429 |
| `X-Mock-Scenario: server-error` | 500 |
| `X-Mock-Scenario: unavailable` | 503 |
| `X-Mock-Scenario: timeout` | 504 сразу, не реальный сетевой таймаут |
| `X-Mock-Scenario: duplicate` | 409 для mock POST |

```bash
curl -s 'http://localhost:4010/hr/vacancies?page=2&limit=100' \
  -H 'Authorization: Bearer mock-token' -H 'X-Mock-Dataset: extended'
curl -i 'http://localhost:4010/hr/vacancies?status=PUBLISHED' \
  -H 'Authorization: Bearer mock-token' -H 'X-Mock-Scenario: unavailable'
```

Все записи `extended` с префиксом `[MOCK]` синтетические. Для проверки сохранения последней успешной выгрузки сначала синхронизируйте базовый набор, затем вызовите 503; сайт должен обслуживать последнюю успешную выборку. Для проверки фильтрации закрытых и скрытых записей используйте extended. Имитации изменения во времени/мутации и реального таймаута нет, можно остановить локальный контейнер для проверки ошибки соединения.

## 5. Локальный отклик (опционально, не обязательный MVP)

Наблюдаемый запрос публичного сайта; **официальный ответ Sobes не получен**. Мок не хранит данные и не обращается в CRM. Используйте только вымышленные контакты, локальный адрес и согласованный сценарий. `responseId` синтетический, не является ID Sobes. Настоящий API, проверка успеха, валидация, антиспам и загрузка файлов подлежат согласованию.

```bash
curl -s -X POST http://localhost:4010/api/candidate-crmboard/quick-response \
  -H 'Content-Type: application/json' \
  -H 'Accept-Language: ru' \
  --data '{"vacancyId":"6afaf85209f55800e1cb9332","firstname":"Test","lastname":"Mock","phone":"+12025550100","utm_source":"tele2_space","utm_campaign":"mock","utm_custom":null,"ur":null,"eventSourceUrl":"http://localhost:4010/","responseFormFieldsAnswers":[{"type":"FIRST_NAME","answer":"Test"},{"type":"LAST_NAME","answer":"Mock"},{"type":"PHONE","answer":"+12025550100"}]}'
```

Форма в моке проверяет только базовые поля и их дублирование в answers. Не реализует все динамические поля, file upload, действительный дедуп, отправку OTP, тесты, аудио/видео. Ответ 409 задаётся сценарием, а не хранилищем кандидатов. На MVP базовое решение — переход на согласованную ссылку Sobes; работа с реальными откликами запрещена в рамках конкурсного этапа.

## 6. Как обновлять полный каталог

Если организатор разрешил использование публичной выгрузки для подготовки обезличенных фикстур:

1. Открыть публичный каталог Tele2 в обычном браузере: `https://tele2.sobes.kz/employer/69478609c65ce20f4d88d30b`.
2. В DevTools Console выполнить содержимое `tools/export-public.js`. Скрипт читает только публичные GET страниц каталога; использует текущий Next.js build ID, без cookies, не отправляет POST. Публичный Next.js route не является поддерживаемым S2S API. При изменении структуры скрипт останавливается. Не повторять при 403/429; попросить выгрузку у организатора.
3. Полученный `tele2-public-vacancies.json` проверить на отсутствие персональных данных и корректность полей. В папке проекта:

```bash
python tools/build_data.py /path/to/tele2-public-vacancies.json
python tests/smoke.py
docker compose up --build
```

Скрипт импортирует только Tele2 PUBLISHED + isHidden=false + isDeleted=false, дедуплицирует по ID, нормализует поля и исключает служебные данные. Для одной дополнительной детализации можно передать `--detail /path/to/detail.json`. Импорт отклоняет выгрузку, помеченную как неполную, либо несовпадение ожидаемого количества. Экспорт проверяет изменение количества и количества страниц, но не является транзакционным снимком. Исходную публичную выгрузку не следует передавать командам без очистки.

## 7. Переход на Production

Backend должен отдельно хранить last successful sync, реализовать атомарную замену набора после всех страниц, периодичность не реже раза в сутки, retry/backoff, мониторинг, обработку пустых/неполных данных и маппинг направлений. Мок не реализует эти обязанности за backend. Не привязывать продуктовые DTO напрямую ко всем внутренним полям Sobes. При получении официального доступа сверить OpenAPI, реальные JSON списка/детали, авторизацию, pagination, enum, ссылки отклика. Не включать в публичный API Tele2 сведения о рекрутерах, scoringProps или кандидатах.

## 8. Тесты

```bash
python tests/smoke.py
```

Проверено локально: 10 smoke-тестов, включая контрактные поля, пагинацию, фильтры, ошибки, словари, описание, заглушку POST. Docker Compose предоставлен, но Docker runtime в среде подготовки отсутствует, поэтому запуск контейнера отдельно не проверялся. Для проверки оригинального Swagger после его получения см. `tools/compare_contract.py`.
