package postgres

// SQLSTATE-коды PostgreSQL. Сгруппированы по классам Appendix A.
const (
	// --- 08 Connection Exception: проблемы с соединением ---
	CodeConnectionException          = "08000" // connection_exception — общая ошибка соединения
	CodeSQLClientUnableToConnect     = "08001" // sqlclient_unable_to_establish_sqlconnection — не удалось установить соединение
	CodeConnectionDoesNotExist       = "08003" // connection_does_not_exist — соединение не существует (закрыто)
	CodeSQLServerRejected            = "08004" // sqlserver_rejected_establishment_of_sqlconnection — сервер отклонил подключение
	CodeConnectionFailure            = "08006" // connection_failure — обрыв соединения
	CodeTransactionResolutionUnknown = "08007" // transaction_resolution_unknown — исход транзакции неизвестен (обрыв на COMMIT)
	CodeProtocolViolation            = "08P01" // protocol_violation — нарушение протокола (несовместимый клиент)
	// --- 0A Feature Not Supported ---
	CodeFeatureNotSupported = "0A000" // feature_not_supported — возможность не поддерживается сервером
	// --- 22 Data Exception: неверные данные или приведение типов ---
	CodeDataException               = "22000" // data_exception — общая ошибка данных
	CodeStringDataRightTruncation   = "22001" // string_data_right_truncation — строка не влезает в колонку и обрезана
	CodeNumericValueOutOfRange      = "22003" // numeric_value_out_of_range — число вне диапазона типа
	CodeNullValueNotAllowed         = "22004" // null_value_not_allowed — NULL там, где он запрещён
	CodeInvalidDatetimeFormat       = "22007" // invalid_datetime_format — неверный формат даты/времени
	CodeDivisionByZero              = "22012" // division_by_zero — деление на ноль
	CodeInvalidParameterValue       = "22023" // invalid_parameter_value — недопустимое значение параметра
	CodeInvalidTextRepresentation   = "22P02" // invalid_text_representation — строку нельзя привести к типу ('abc'::uuid)
	CodeInvalidBinaryRepresentation = "22P03" // invalid_binary_representation — неверное бинарное представление
	CodeBadCopyFileFormat           = "22P04" // bad_copy_file_format — неверный формат файла COPY
	CodeUntranslatableCharacter     = "22P05" // untranslatable_character — символ не переводится в кодировку БД
	// --- 23 Integrity Constraint Violation: нарушены ограничения ---
	CodeIntegrityConstraintViolation = "23000" // integrity_constraint_violation — нарушено ограничение целостности
	CodeRestrictViolation            = "23001" // restrict_violation — запрещено ON DELETE/UPDATE RESTRICT
	CodeNotNullViolation             = "23502" // not_null_violation — в NOT NULL колонку передан NULL
	CodeForeignKeyViolation          = "23503" // foreign_key_violation — ссылка на несуществующую строку
	CodeUniqueViolation              = "23505" // unique_violation — дубликат по уникальному ключу
	CodeCheckViolation               = "23514" // check_violation — не пройдено ограничение CHECK
	CodeExclusionViolation           = "23P01" // exclusion_violation — нарушено ограничение EXCLUDE
	// --- 25 Invalid Transaction State ---
	CodeInvalidTransactionState  = "25000" // invalid_transaction_state — недопустимое состояние транзакции
	CodeActiveSQLTransaction     = "25001" // active_sql_transaction — BEGIN внутри уже открытой транзакции
	CodeReadOnlySQLTransaction   = "25006" // read_only_sql_transaction — попытка записи в read-only транзакции
	CodeNoActiveSQLTransaction   = "25P01" // no_active_sql_transaction — COMMIT/ROLLBACK без транзакции
	CodeInFailedSQLTransaction   = "25P02" // in_failed_sql_transaction — транзакция aborted, нужен ROLLBACK
	CodeIdleInTransactionTimeout = "25P03" // idle_in_transaction_session_timeout — сессия снята по таймауту простоя в транзакции
	CodeTransactionTimeout       = "25P04" // transaction_timeout — превышен лимит времени транзакции (PG 17+)
	// --- 28 Invalid Authorization Specification ---
	CodeInvalidAuthorization = "28000" // invalid_authorization_specification — недопустимая авторизация (роль, pg_hba)
	CodeInvalidPassword      = "28P01" // invalid_password — неверный пароль
	// --- 3D / 3F ---
	CodeInvalidCatalogName = "3D000" // invalid_catalog_name — база данных не существует
	CodeInvalidSchemaName  = "3F000" // invalid_schema_name — схема не существует
	// --- 40 Transaction Rollback ---
	CodeTransactionRollback        = "40000" // transaction_rollback — транзакция откачена
	CodeSerializationFailure       = "40001" // serialization_failure — конфликт сериализации, транзакцию нужно повторить
	CodeStatementCompletionUnknown = "40003" // statement_completion_unknown — состояние выполнения неизвестно, повторять только идемпотентно
	CodeDeadlockDetected           = "40P01" // deadlock_detected — взаимоблокировка, транзакция выбрана жертвой
	// --- 42 Syntax Error or Access Rule Violation (выборка) ---
	CodeSyntaxError            = "42601" // syntax_error — синтаксическая ошибка
	CodeInsufficientPrivilege  = "42501" // insufficient_privilege — недостаточно прав
	CodeUndefinedColumn        = "42703" // undefined_column — колонка не существует
	CodeUndefinedTable         = "42P01" // undefined_table — таблица не существует
	CodeUndefinedFunction      = "42883" // undefined_function — функция или оператор не найдены
	CodeUndefinedObject        = "42704" // undefined_object — объект не существует (тип, роль)
	CodeDuplicateColumn        = "42701" // duplicate_column — колонка указана дважды
	CodeDuplicateTable         = "42P07" // duplicate_table — таблица уже существует
	CodeDuplicateObject        = "42710" // duplicate_object — объект уже существует (индекс, constraint)
	CodeDatatypeMismatch       = "42804" // datatype_mismatch — несовпадение типов в выражении
	CodeInvalidColumnReference = "42P10" // invalid_column_reference — недопустимая ссылка на колонку (ON CONFLICT без подходящего индекса)
	CodeGeneratedAlways        = "428C9" // generated_always — попытка записать в GENERATED ALWAYS колонку
	// --- 53 Insufficient Resources ---
	CodeInsufficientResources      = "53000" // insufficient_resources — не хватает ресурсов
	CodeDiskFull                   = "53100" // disk_full — закончилось место на диске
	CodeOutOfMemory                = "53200" // out_of_memory — не хватило памяти
	CodeTooManyConnections         = "53300" // too_many_connections — превышен max_connections
	CodeConfigurationLimitExceeded = "53400" // configuration_limit_exceeded — превышен настроенный лимит
	// --- 54 Program Limit Exceeded ---
	CodeProgramLimitExceeded = "54000" // program_limit_exceeded — превышен лимит программы
	CodeStatementTooComplex  = "54001" // statement_too_complex — слишком сложный запрос
	CodeTooManyColumns       = "54011" // too_many_columns — слишком много колонок
	CodeTooManyArguments     = "54023" // too_many_arguments — слишком много аргументов
	// --- 55 Object Not in Prerequisite State ---
	CodeObjectNotInPrerequisiteState = "55000" // object_not_in_prerequisite_state — объект в неподходящем состоянии
	CodeObjectInUse                  = "55006" // object_in_use — объект занят другим сеансом (миграция на живой БД)
	CodeCantChangeRuntimeParam       = "55P02" // cant_change_runtime_param — параметр нельзя менять на ходу
	CodeLockNotAvailable             = "55P03" // lock_not_available — блокировку взять не удалось (NOWAIT, lock_timeout)
	CodeUnsafeNewEnumValueUsage      = "55P04" // unsafe_new_enum_value_usage — новое значение enum нельзя использовать в этой транзакции
	// --- 57 Operator Intervention ---
	CodeOperatorIntervention = "57000" // operator_intervention — вмешательство оператора
	CodeQueryCanceled        = "57014" // query_canceled — запрос отменён (statement_timeout, pg_cancel_backend)
	CodeAdminShutdown        = "57P01" // admin_shutdown — сервер остановлен администратором
	CodeCrashShutdown        = "57P02" // crash_shutdown — сервер аварийно завершился
	CodeCannotConnectNow     = "57P03" // cannot_connect_now — сервер не принимает подключения (старт, восстановление)
	CodeDatabaseDropped      = "57P04" // database_dropped — база данных удалена
	CodeIdleSessionTimeout   = "57P05" // idle_session_timeout — сессия снята по таймауту простоя
	// --- 58 System Error ---
	CodeSystemError   = "58000" // system_error — системная ошибка
	CodeIOError       = "58030" // io_error — ошибка ввода-вывода
	CodeUndefinedFile = "58P01" // undefined_file — файл не найден
	CodeDuplicateFile = "58P02" // duplicate_file — файл уже существует
	// --- P0 PL/pgSQL: ваши явные RAISE ---
	CodeRaiseException = "P0001" // raise_exception — исключение, поднятое через RAISE
	CodeNoDataFound    = "P0002" // no_data_found — SELECT INTO не вернул ни строки
	CodeTooManyRows    = "P0003" // too_many_rows — SELECT INTO вернул больше одной строки
	CodeAssertFailure  = "P0004" // assert_failure — не пройдено ASSERT
	// --- XX Internal Error ---
	CodeInternalError  = "XX000" // internal_error — внутренняя ошибка Postgres
	CodeDataCorrupted  = "XX001" // data_corrupted — повреждены данные
	CodeIndexCorrupted = "XX002" // index_corrupted — повреждён индекс
)
