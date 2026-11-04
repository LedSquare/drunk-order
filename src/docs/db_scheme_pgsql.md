# Схема таблиц (PostgreSQL)

## Identity

### users
|Колонка|Тип|Ограничения|Комментарий|
|---|---|---|---|
|`id`|`uuid`|`PRIMARY KEY`||
|`name`|`text`|`NOT NULL`||
|`role`|`text`|`NOT NULL CHECK (role IN ('user', 'admin')) DEFAULT 'user'`|enum роли (user/admin/…)|
|`password_hash`|`text`|`NULL`|`NULL` для telegram/google-only|
|`email`|`text`|`NULL`, `UNIQUE`|нормализованный email; `NULL` для telegram-only|
|`phone`|`text`|`NULL`, `UNIQUE`|`NULL`, если телефон не задан|
|`created_at`|`timestamptz`|`NOT NULL DEFAULT now()`|UTC|
|`updated_at`|`timestamptz`|`NOT NULL DEFAULT now()`|UTC, обновляется триггером/ORM|
|`verified_at`|`timestamptz`|`NULL DEFAULT NULL`|UTC, обновляется при верификации

**Индексы/ограничения:**

- `users_pkey` — `PRIMARY KEY (id)`
- `users_email_key` — `UNIQUE (email)` (частичный: `WHERE email IS NOT NULL`, если хотите разрешить несколько NULL — в Postgres NULL и так не конфликтуют, но частичный индекс чище)
- `users_phone_key` — `UNIQUE (phone)` (аналогично)
    
### auth_providers
|Колонка|Тип|Ограничения|Комментарий|
|---|---|---|---|
|`id`|`uuid`|`PRIMARY KEY`||
|`user_id`|`uuid`|`NOT NULL`, `REFERENCES users(id) ON DELETE CASCADE`||
|`provider`|`text`|`NOT NULL`, `CHECK (provider IN ('google','telegram'))`|enum `Provider`|
|`provider_user_id`|`text`|`NOT NULL`|google: `sub`; telegram: `id` (строкой)|
|`created_at`|`timestamptz`|`NOT NULL DEFAULT now()`|когда привязали|
|`updated_at`|`timestamptz`|`NOT NULL DEFAULT now()`|обычно не меняется (привязка иммутабельна)|

**Индексы/ограничения:**

- `auth_providers_pkey` — `PRIMARY KEY (id)`
- `auth_providers_provider_user_uniq` — `UNIQUE (provider, provider_user_id)` — **ключевое**: один внешний аккаунт = один пользователь
- `auth_providers_user_id_idx` — `INDEX (user_id)` — для выборки «способы входа пользователя»
    
## Связи

```text
users 1 ──── N auth_providers
        (user_id → users.id, ON DELETE CASCADE)
```
