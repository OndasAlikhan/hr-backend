# Сверка источников и расхождения контракта

Дата: 10.12.2026. Статус: DEV mock / не согласованный Production контракт.

## Источники

1. Ранее предоставленная OpenAPI 3.0.0 Sobes HR (`Вставленный текст(1).txt`), прочитана целиком как JSON, 617 624 символа. Выбраны пять нужных GET-методов, параметры и DTO. Исходный файл доступен для чтения в материалах проекта, но raw-byte экспорт в рабочую среду недоступен. Поэтому `openapi.mock.json` — реконструкция релевантного профиля, не побайтовая копия полного исходного Swagger.
2. Реальный HR detail архивной Middle QA (`Вставленный текст(2).txt`) и ранее предоставленный архивный ответ `/hr/vacancies` — форма wire response, Quill, объект города, пагинация, наличие/отсутствие полей.
3. Справочник профессий (`Вставленный текст(3).txt`, 175 записей), ранее предоставленные ответы категорий (6 записей) и фрагмент городов (5/254).
4. Публичный Next.js каталог Tele2 (`Вставленный текст(4).txt`, 15/155, page 1/11) и public detail 56028 (`Вставленный текст(5).txt`). Первая страница сверена с публичной страницей 10.12.2026: https://tele2.sobes.kz/employer/69478609c65ce20f4d88d30b (155 вакансий, первые 15 совпадают по списку). В v2 получена полная выгрузка `sobes_tele2_all_vacancies.json` от пользователя: 155/155, 11 страниц, complete=true, errors=[]. Live Swagger в среде подготовки не проверен. Нельзя подтвердить соответствие выданного в будущем контракта этим данным полностью.
5. Предоставленный фактический браузерный cURL быстрого отклика и сообщение пользователя об успешной отправке без cookies/Bearer. HTTP-статус/response body и запись CRM не предоставлены. Метод не найден в исходном HR Swagger.

## Маршруты и пагинация

| Элемент | Оригинальный Swagger | Наблюдение | Решение мока |
|---|---|---|---|
| GET /hr/vacancies | VacanciesPaginateResultDto.docs → PaginatedVacancysDto | docs + totalDocs, limit, totalPages, page и расширенная пагинация | Воспроизведены базовые и дополнительные поля |
| GET /hr/vacancies/{id} | VacancyDto | Детализация содержит больше параметров и полное описание | Отдельный маршрут, единый ID, full description; дополнительные данные только при наличии |
| /hr/categories | CategoriesPaginateResultDto | 6 категорий; расширенная пагинация | Фактические названия, синтетические даты |
| /hr/dictionaries/vacancy-categories | DVacancyCategoriesPaginateResultDto | 175; пагинация только docs/totalDocs/limit/page/totalPages | Фактический справочник |
| /hr/dictionaries/cities | DCitiesPaginateResultDto | 254 в источнике, доступно 5; не все страны проверены | 17 записей: 5 реконструированных + 12 городов из импорта |
| Authorization | Bearer у вакансий/категорий, нет operation-level security у двух словарей | Пользовательский токен имеет ограниченный scope | Dummy bearer на HR, словари без auth; права/токены настоящего сервиса не имитируются |

## DTO и форматы данных

| Поле | Swagger | Реальные примеры | Решение |
|---|---|---|---|
| `id` / `_id` | `id` string | Возвращаются оба, совпадают | Сохранить оба, использовать id для деталей |
| `vacancyIdNumber` | number | Числовой номер в URL публичной вакансии | Сохранить; не путать с id |
| `cities` | array items array | HR: [{id,name}], public: [name] | Привести к HR [{id,name}]; исправление только в mock profile |
| `cityId` | type object, deprecated | Строка | Строка по факту, использовать citiesIds |
| `citiesIds` | string[] | ID городов | Сохранить |
| `schedule`, `employment`, `experience` | enum | HR/public list: enum; public detail: русские строки | Использовать enum из списка |
| `descriptionMarked` | string | JSON-строка Quill Delta, в архивном списке могла быть пустой | Сохранить строку, sparse-list сценарий |
| `salaryMin`, `salaryMax` | required number | Есть хотя бы одна граница в 18 из 155; нет в архивном HR примере | Сохранить фактические суммы, не выдумывать нулевые зарплаты, nullable в профиле |
| `archivedAt` | required string | У 29 PUBLISHED есть строковое archivedAt; у остальных отсутствует, null в архивном HR примере | Не требовать, nullable |
| `assignedUser` | required VacancyAssignedUserDto | Служебные данные рекрутера | Синтетический id и даты, без контактов |
| `currency` | DCurrencyDto | Публичная форма не всегда содержит id/dates; _id присутствует | id из _id, синтетические отсутствующие даты; 143 KZT, 12 RUB; не заменять валюту |
| `metatags` | Не описан в выбранных DTO | HR detail может содержать domain/occupation/seniority; публичный полный каталог: 94 с domain/occupation/seniority | Сохранить имеющиеся поля, не выводить автоматически карьерные направления |
| `categoriesIds` | array items array | HR: массив идентификаторов; в примере пустой | Не заполнять по догадке; в профиле string[] |
| `resumeAllowedFormats` | enum pdf/doc/docx/rtf | Публичные настройки сохраняются при наличии | Сохранить; отдельная синтетическая проверка required resume |
| `isResumeRequestEnabled` / `isResumeRequired` | optional boolean | В detail 56028 false, в public list отсутствуют | Не подставлять false для всех неизвестных |
| `responseFormFields` | VacancyResponseFormFieldDto | FIRST_NAME / LAST_NAME / PHONE / EMAIL / BIRTH_DATE; isEnabled | Сохранить фактические конфигурации, не добавлять fields произвольно; dependentOptions не копировать без очистки |
| `tests`, `interviewTasks`, scoringProps | Внутренние DTO | Содержат служебные данные, задания, критерии оценки | tests пустой синтетический массив, остальное исключено; не часть публичного продукта |
| `responses` | required number в списке | Фактические счётчики | Сохранить агрегированные stats.responses и stats.views из публичного снимка, не считать актуальной метрикой |
| URL отклика | Явное поле в доступных примерах не найдено | /vacancy/{vacancyIdNumber}, /quick-response подтверждён для 54091 | Локальные заглушки; Production URL/условия согласовать |

Оригинальный список required для `VacancyDto`: createdAt, updatedAt, id, name, address, schedule, employment, publishedAt, archivedAt, status, experience, salaryType, salaryMax, salaryMin, videoUrl, userId, city, message, executionOrder, tests, isInterviewTimeRestricted, vacancyIdNumber, currencyCode, currency, hhVacanciesIds, fromHhVacancyId, assignedUserId, type, isCombinedInterview, isBotEnabled, isCombinedInterviewAutoSecondStageInvitation, assignedUser, withoutScoring. `PaginatedVacancysDto` дополнительно требует responses.

В mock profile обязательны только поля, надёжно наблюдаемые/необходимые для fixtures. Полный исходный DTO включает множество внутренних атрибутов, которые намеренно не моделируются. Profile допускает дополнительные свойства; не генерировать Production SDK из него без оригинальной спецификации. Отдельные значения `city`, `salary`, `description`, `archivedAt`, `section` и вложенные объекты могут отсутствовать/быть null в настоящем API; разработчик обязан проверять актуальный контракт.

## Подтверждённые enum оригинального Swagger

* schedule: FULLDAY, REMOTE, FLEXIBLE, SHIFT, ROTATIONAL
* employment: FULL, PART, PROJECT, REMOTE, PROBATION
* experience: NOT, LESS_1, FROM_1_TO_3, FROM_3_TO_6, MORE_6
* salaryType: GROSS, NET
* type: INTERVIEW_AND_TESTS, LIVE_AI_INTERVIEW, AI_CHAT_BOT, RESPONSE_FORM
* status query: PUBLISHED, ARCHIVED, VERIFICATION, DRAFT, APPROVAL, FARMERS_CREATED
* contractType: PERMANENT, TEMPORARY, FIXED_TERM (nullable)

## Известные ограничения реализации

- Базовый набор содержит 155/155 реальных опубликованных вакансий. Extended добавляет 7 явно синтетических сценариев, итого 162.
- Реальные открытые вакансии получены через публичный каталог; форма DTO сопоставлена с архивным HR API, но wire response HR на этих 155 не получен. Маппинг `cities` основан на наблюдаемом HR формате, а не на предположении о Swagger.
- Сортировка/поиск/массивы фильтров, max limit=1000, error body, duplicate, auth failures — локальные договорённости мока, не установленные гарантии Sobes.
- Исходный Swagger не содержит контракт quick-response. В ответе POST `success`, `responseId`, `mock` — полностью синтетические. Успешность реального отклика и защита от дублей/спама неизвестны. Нет локального состояния кандидатов, нет загрузки резюме.
- Даты и локализации городов/категорий частично реконструированы. Нельзя использовать их как настоящий полный справочник.
- Карьерные направления IT, Tech, Back Office, Front Line — продуктовый маппинг Tele2. Нет подтверждённого поля направления в HR API; определить правила отдельно.
- Поддержка полной локализации, наличие трёх переводов контента, реальные адреса API и сервисные права подлежат подтверждению.

## Приёмка интеграции перед Production

1. Получить согласованный Swagger/OpenAPI с разрешёнными методами, сервисным токеном и тестовым контуром.
2. Сверить реальные responses опубликованных вакансий (list/detail) со схемой; обработать nullable/missing и дополнительные поля; проверить фильтры, лимит, сортировку, все страницы и ID.
3. Уточнить доступный справочник карьерных категорий и логику их маппинга; не считать profession dictionary готовой карьерной классификацией.
4. Проверить публикацию, скрытие, архив, удаление, пустую успешную выдачу, частичную ошибку и сохранение последней успешной выгрузки.
5. Подтвердить официальную ссылку/метод отклика, согласия и поддержку формы/файлов, формат успешного ответа, идемпотентность и защиту данных. Не тестировать реальными откликами.
