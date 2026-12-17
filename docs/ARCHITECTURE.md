# SAFAR: архитектура MVP

Модульный монолит Go + Next.js App Router. PostgreSQL — источник истины, River — транзакционная очередь, MinIO — приватные объекты. Redis и Kafka не используются. Приложение предназначено для локального запуска; публикация в Sites не подходит для отдельного Go-сервера и TCP PostgreSQL и не входит в поставку архива.

## Ограничения и допущения

Полное docs/TZ.md не получено. Названия статусов, пять шагов анкеты (личные данные, образование, языки, предпочтения, проверка), семь этапов таймлайна и тексты — рабочие допущения. Каталог полностью демонстрационный, без реальных требований, партнёров и дедлайнов. Все цены пустые. Приветствие нейтральное. Дизайн-токены предложены, а не извлечены из отсутствующего ТЗ. Исходный brief сохранён в BUILD_BRIEF.md.

Используется актуальная доступная стабильная Go; версии зависимостей закреплены в go.mod/go.sum и package-lock.json. При недоступности скачивания проверка ограничивается установленным toolchain; фактическая версия указана в STATUS.md.

## Модули

auth: учётные записи, argon2id, cookie-сессии, TOTP, сброс пароля, согласия. profile: пятишаговая анкета. documents: метаданные, загрузки, события, заверения, изоляция владельцев. translation: DemoOCR/DemoTranslator и явное согласие на ИИ. applications: заявки и события, вычисляемый timeline. catalog: локализованные демонстрационные программы и SQL-фильтры. notifications: in-app и log notifier. billing: заявки на тариф, PAYMENTS=disabled. support: обращения. audit: журнал. staff: матрица разрешений. platform: конфигурация, БД, S3, River, шифрование и HTTP.

Модули владеют своими таблицами; межмодульные действия идут через service-интерфейсы с передаваемой транзакцией. Основные запросы документов, анкеты и каталога генерируются sqlc из internal/platform/db/queries.sql. Часть остальных repository-операций пока выполняется через pgx напрямую; ограничения границ модулей перечислены в STATUS.md. OpenAPI определяет контракт; oapi-codegen генерирует интерфейс сервера, openapi-typescript — фронтенд-типы.

## Сущности и связи

```mermaid
erDiagram
 accounts ||--o{ sessions : owns
 accounts ||--o{ consents : grants
 accounts ||--o| profiles : fills
 accounts ||--o{ documents : owns
 documents ||--o{ document_events : records
 documents ||--o| certifications : verified_by_partner
 documents ||--o{ translations : produces
 accounts ||--o{ applications : owns
 programs ||--o{ applications : receives
 applications ||--o{ application_events : records
 applications ||--o{ application_documents : includes
 documents ||--o{ application_documents : attached
 countries ||--o{ universities : contains
 universities ||--o{ programs : offers
 accounts ||--o{ notifications : receives
 accounts ||--o{ audit_log : acts
 accounts ||--o{ support_tickets : creates
 accounts ||--o{ data_deletion_requests : requests
```

## Документы: 8 статусов

checking → uploaded → translating → translated → in_review → approved → certified.
in_review → needs_correction → checking. checking → needs_correction при отклонении файла. translated → translating для повторного demo-перевода. approved → needs_correction. certified в этой поставке является конечным статусом; отзыв заверения не реализован.

system завершает проверку/перевод; applicant запускает перевод и проверку своих документов; doc_specialist/admin подтверждает или запрашивает исправление; doc_specialist/admin фиксирует заверение с партнёром, ссылкой/номером и датой. certified недоступен без certifications. Допустимые роли и переходы заданы явно в Go и покрыты таблицей тестов. upload_state отдельно описывает жизненный цикл presigned upload; файл в checking не доступен для скачивания.

## Заявки: 10 статусов

draft → documents_required → ready → review → submitted → accepted → enrolled.
submitted → additional_documents_requested → review. submitted → rejected. draft/documents_required/ready/review/submitted/additional_documents_requested/accepted → withdrawn. На submitted сотрудник обязан ввести официальный номер/ссылку и дату. Прямых интеграций с порталами нет.

Transition(ctx,id,to,actor,comment) блокирует строку FOR UPDATE, проверяет роль и принадлежность, обновляет статус, записывает событие, аудит и River job в одной транзакции. Ошибка перехода типизирована, API возвращает 409. Внутренние комментарии не попадают в пользовательский ответ.

При needs_correction документ вызывает интерфейс applications.CorrectionTx: для submitted/accepted заявка переходит в additional_documents_requested, для draft/ready/review — в documents_required; события и уведомления в той же транзакции. Финальные enrolled/rejected/withdrawn не изменяются. Привязка документа явная через application_documents; при создании заявки текущие документы привязываются автоматически.

Таймлайн из семи этапов вычисляется на чтении из заполненности анкеты, документов, переводов и статуса заявки; отдельно не сохраняется.

## Загрузка и шифрование

1. Авторизованный API выдаёт presigned PUT только для уникального quarantine-ключа владельца, 5 минут.
2. Браузер грузит напрямую в S3 через XMLHttpRequest с прогрессом, затем complete.
3. Complete проверяет состояние, ставит River job. Worker читает максимум MAX_UPLOAD_BYTES+1, проверяет размер и magic bytes PDF/JPEG/PNG, опционально ClamAV.
4. Для каждого файла создаётся 32-байтный DEK. AES-256-GCM шифрует файл, мастер-ключ отдельно шифрует DEK. Nonce уникален для каждой операции. Зашифрованный объект записывается в private bucket; quarantine удаляется. Статус становится uploaded через Transition.
5. Просмотр/скачивание: проверка owner_id в repository, аудит, одноразовый 60-секундный токен доступа к API. API расшифровывает и возвращает файл с Cache-Control: no-store. Ключи и незашифрованные файлы не помещаются в URL или LocalStorage.
6. Soft delete немедленно скрывает документ, River удаляет оба объекта; повторная загрузка допустима только для needs_correction и также проходит проверку.

SSE-S3 требует MinIO KMS. Для локальной разработки используется envelope encryption; SSE включается флагом STORAGE_SSE и требует KMS. Это явное ограничение локальной конфигурации, а не обещание активного SSE.

## Безопасность

Session ID случайный, в БД хранится SHA-256; httpOnly/SameSite=Lax, Secure в production. Локальный HTTP допускает COOKIE_SECURE=false. Мутирующие запросы требуют CSRF токен с привязкой к сессии и проверку Origin. Argon2id 64 MiB/3 iterations. Login/register/reset ограничены по IP, истекающие bucket очищаются. Сброс одноразовый с SHA-256 токеном и сроком. TOTP обязателен для staff; demo-обход только DEMO_DISABLE_STAFF_2FA=true. Без AI consent перевод запрещён. Внутренние записи доступны по разрешениям staff. Массовые уведомления ещё не реализованы. Все ошибки клиенту санитизированы.

## Генерация и проверка

make gen: sqlc, oapi-codegen, openapi-typescript. make test: Go unit/integration при TEST_DATABASE_URL, проверка локалей. make lint: go vet, gofmt, TypeScript, ESLint, whitelist и content scan. make e2e: Playwright при поднятой инфраструктуре. Коммиты по фазам невозможны, пока .git доступен только для чтения; файлы поставляются без выдуманной истории.

## Локальная сборка MinIO

Готовые публичные образы оказались недоступны при проверке. deploy/minio.Dockerfile собирает официальный тег RELEASE.2025-10-15T17-29-55Z, коммит 9e49d5e7a648f00e26f2246f4dc28e6b07f8c84a. Это зафиксированное инфраструктурное исключение: продукт и S3 API не заменялись. Инструкция исходного релиза: https://github.com/minio/minio/releases/tag/RELEASE.2025-10-15T17-29-55Z . Код MinIO распространяется под AGPL-3.0; его LICENSE включён в runtime-образ.
