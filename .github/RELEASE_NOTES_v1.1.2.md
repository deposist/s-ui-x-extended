# S-UI-X Extended 1.1.2

[По-русски](#по-русски) · [English guide](https://github.com/deposist/s-ui-x-extended/blob/v1.1.2/docs/INSTRUCTIONS-EN.md) · [Руководство](https://github.com/deposist/s-ui-x-extended/blob/v1.1.2/docs/INSTRUCTIONS-RU.md)

You can upgrade directly from 1.1.1 or any of the 13 betas. If you already run beta13, start with the next section. The rest of these notes cover changes since 1.1.1.

**Before upgrading**, back up each panel’s database and keep a copy of the keys and certificates stored outside it. Allow for a short interruption while the service restarts. If you use `ccm`, `ocm` or `admin-panel`, review those services first. The upgrade archives their records in the original database and removes them from the active configuration. They will no longer run.

## What changed after beta13

S-UI now runs sing-box-extended `v1.14.10-extended-2.7.12`. You can edit core options in S-UI without installing a second dashboard. Search Settings for a label or key, such as `webPort`. In a protocol form, open **Additional core options** to find or add a nested field. The editor explains what each option does and checks its value. Which options appear depends on the selected type and the build.

- Add an inline list, local file or remote source under **Providers**. Select the provider in a compatible outbound group and use the group’s tag in your rules. S-UI checks inline JSON and stops you from deleting or renaming a provider that a group still uses.
- Configure Call, Snell, manager services, HTTP clients and certificate providers from the panel. Snell can issue a separate key to each client. The panel migrates older direct routing actions, remote rule-set downloads and profiler listeners.
- If a save succeeds but the running core rejects the change, the panel tells you what happened. Check the log and correct the saved entry. A missing default outbound, DNS server or rule target now stops startup with an error that names the missing tag.
- You can request a subscription format under one base path, for example `/sub/json/<secret>` or `/sub/<secret>?format=clash`. S-UI checks the path first, then `?format=`, then the app’s `Accept` header. With no explicit choice, Clash clients get YAML and other apps get links. A disabled format returns HTTP 404. Behind a reverse proxy, preserve the path and query and list only your proxy addresses in `SUI_TRUSTED_PROXIES`.
- The XHTTP and mKCP editors explain the transport options. XHTTP checks ranges, separate downloads and conflicting settings before saving. V2Ray QUIC no longer offers unused security, key or header fields. If the default test site is unreachable, client diagnostics still shows the account, expiry and limits.

The [offline handbook](https://raw.githubusercontent.com/deposist/s-ui-x-extended/v1.1.2/docs/S-UI-X-Extended.html) includes a first connection walkthrough, troubleshooting steps and searchable field references. Save the link as an HTML file and switch between English and Russian on the page.

## Use a subscription as an outbound

In **Outbounds → Subscription**, load a provider’s list and choose a primary server and, optionally, a different backup. Use the saved tag in a rule or group. The panel accepts share links, Base64 lists, sing-box JSON and Clash/Mihomo YAML over HTTP(S). It imports self-contained servers only. It skips the provider’s routing and DNS policies and rejects local file references and external detours. Xray JSON and proprietary encrypted feeds are unsupported.

- The list refreshes every 24 hours by default. The minimum is one minute. A refresh looks for an exact, unique server name. If the download fails, the data is invalid or a selected server disappears, the last saved configuration stays in use.
- With a backup, the default check runs every 30 seconds, with a five-second minimum. Two successful checks in a row switch traffic back to the primary by default. If both servers fail, the current selection stays in place. Traffic never falls back to a direct connection. Applying changed server settings can briefly interrupt connections.
- If required by your provider, enter an HWID or generate an editable UUID. You can also set the device OS, model and OS version. The panel reuses `X-HWID`, `X-Device-OS`, `X-Device-Model` and `X-Ver-OS` on refresh, even after a restart. Empty fields send no header. A redirect to a different host, port or scheme strips these values. After changing them, reload the list and select the servers again.

## Manage several servers

**Nodes** remains a beta feature. Upgrade both panels. Create an invitation on Master and paste it on Slave within ten minutes. It contains the full HTTPS address and works once. The upgrade preserves existing roles and manually added nodes.

Set a client-facing address on Slave. Assign a client to one of its inbounds on Master. The link appears in the subscription once Slave confirms the assignment. Preview bulk changes before applying them. Node cards explain missing links and show when access expires. A normal disconnect waits for Slave to confirm cleanup. A forced disconnect removes links immediately. If Slave is offline, removal alone cannot confirm that old credentials have stopped working.

Each server enforces its own IP, connection, speed, traffic and expiry limits. Choose one speed limit or separate upload and download limits. Zero removes the speed or connection limit. Updated Slaves close managed connections after five minutes without renewal. Delayed start, automatic quota resets and additional protocols depend on both builds and the subscription format.

Check usage and remaining quota per node in client diagnostics. Overview lists incidents, and Telegram can send alerts. To test a VLESS TCP inbound from Master, set `SUI_NODE_PROBE_URL` to a trusted HTTPS endpoint that returns 2xx. **Check connection** briefly reloads that inbound to add and remove a temporary account.

## Day-to-day fixes

- Clients and charts. The client list loads one page at a time. Search, filters and sorting still cover every record. Bulk edits leave rows alone until the save succeeds. SQLite calculates traffic chart points and copies backup history. The overview loads only the clients it displays. Paired nodes reuse current subscription data, Slave records first use once, and AWG skips unchanged counters. Deleting a user removes their traffic counter.
- Connections. The core updates in the betas brought sing-box 1.14.1, 1.14.3 and 1.14.4, retaining AmneziaWG 3.1, the handshake fix for random trailers and live WireGuard peer changes. Time sync and HTTP clients shut down with the core. Changes to nested groups and providers now trigger the required reload. TrustTunnel gained path MTU control. MASQUE gained a handshake timeout and an L4 proxy option. Clash mode and logging follow the new core. Network resets close tracked connections, and old flows no longer change counters after a restart.
- Forms and imports. Late replies no longer overwrite newer edits. Client search treats special characters literally, and the interface masks compressed IPv6 addresses correctly. WebSocket Host edits keep other headers, SSH displays the username for key authentication, and VPN address allocation avoids duplicates after deletion. VMess import checks ports and `allowInsecure`. Invalid WireGuard keys produce an error. JSON subscriptions keep base TLS settings on partial overrides, and client changes invalidate stale links.
- Logs and stability. Routine MTProxy authentication rejections and relay shutdowns moved to debug. Other errors retain their severity. Fixed a race in AnyTLS when a peer disconnects or rejects authentication during a write. Sudoku limits memory for incoming WebSocket frames and hides keys in change history. Logs mask credentials even in addresses without a scheme. Punycode domains pass URL validation. The release includes fixes in Go, networking libraries and Docker packages.
- Upgrades and billing. Backups include nodes, assignments, limits and complete paid-subscription charges. Upgrades restore missing CryptoBot invoice references for older orders in one database transaction. DNS migration preserves HTTPS/H3 paths and nested response filters. Interrupted updates resume cleanup or rollback after checking binary hashes. A failed certificate renewal leaves the old certificate in place. The installer reports failed remote updates and checks archive paths with either kind of slash.

## Upgrade and check

On Linux, run the installer with the version argument. The last two commands should report `1.1.2` and `active`.

```sh
curl -fLsS https://raw.githubusercontent.com/deposist/s-ui-x-extended/v1.1.2/install.sh | sudo bash -s -- v1.1.2
/usr/local/s-ui/sui -v
systemctl is-active s-ui
```

On Windows, extract the AMD64 or ARM64 ZIP for your machine and run `install-windows.bat` as Administrator. This release includes the ARM64 packaging fix. On Linux AMD64 or ARM64 with Docker, set the image to `ghcr.io/deposist/s-ui-x-extended:v1.1.2` in your existing Compose file. Keep the same volumes. Run `docker compose pull s-ui` and `docker compose up -d s-ui`.

Sign in, check the core status and refresh a test subscription. Open a website through one of its connections. On paired panels, check the access deadline and link status on Master.

## Rollback

Reinstall the previous version and restore the matching pre-upgrade database and keys on each server. Versions before beta2 cannot read Subscription outbounds. If you keep the newer configuration, remove those outbounds and update all rules and groups that use them before downgrading. Beta2 omits HWID, and versions before beta4 omit device details. A provider that requires those headers may reject refreshes. Pair a Slave again if you return it to beta9 after using confirmed leases.

[Full history from beta1 to beta13](https://github.com/deposist/s-ui-x-extended/blob/v1.1.2/CHANGELOG-EN.md) · [Earlier release notes](https://github.com/deposist/s-ui-x-extended/releases)

## По-русски

На 1.1.2 можно перейти сразу с 1.1.1 или с любой из 13 бета-версий. Если у вас уже установлена beta13, начните со следующего раздела. Дальше собраны изменения за всю серию с версии 1.1.1.

**Перед обновлением** сохраните базу каждой панели и отдельно скопируйте ключи и сертификаты, которые лежат за её пределами. При перезапуске службы соединения ненадолго прервутся. Если вы используете `ccm`, `ocm` или `admin-panel`, заранее проверьте, что от них зависит. При обновлении панель перенесёт их записи в архив внутри исходной базы. Эти службы исчезнут из активной конфигурации и больше не запустятся.

### Что изменилось после beta13

Панель работает с ядром sing-box-extended `v1.14.10-extended-2.7.12`. Настраивать его можно прямо в S-UI. В «Настройках» введите в поиск название поля или ключ, например `webPort`. В форме протокола откройте «Дополнительные параметры ядра», чтобы найти или добавить вложенное поле. Редактор объясняет, на что влияет настройка, и проверяет значение. Список зависит от выбранного типа и сборки.

- В разделе «Провайдеры» добавьте список выходов вручную, из файла или по ссылке. Выберите провайдера в группе выходов и укажите тег группы в правилах. Панель проверит JSON и предупредит, если переименованию или удалению провайдера мешает ссылка из группы.
- В панели можно настроить Call, Snell, службы управления, HTTP-клиенты и поставщиков сертификатов. В Snell каждому клиенту можно выдать свой ключ. При обновлении панель перенесёт старые правила прямого выхода, настройки загрузки удалённых наборов правил и адреса профилировщика в новый формат.
- Если запись сохранилась, но ядро не смогло применить её, панель сообщит об этом. Посмотрите журнал и исправьте сохранённую запись. Если в настройках по умолчанию или в правиле указан несуществующий выход или DNS-сервер, при запуске вы увидите его тег в сообщении об ошибке.
- Формат подписки можно выбрать в пределах одного пути, например `/sub/json/<секрет>` или `/sub/<секрет>?format=clash`. Сначала панель проверяет формат в пути, затем `?format=`, затем заголовок `Accept` приложения. Если формат не задан, приложения Clash получают YAML, остальные — ссылки. Отключённый формат вернёт HTTP 404. Если используете обратный прокси, сохраните путь и параметры запроса, а в `SUI_TRUSTED_PROXIES` укажите только адреса своих прокси.
- В формах XHTTP и mKCP появились пояснения. Перед сохранением XHTTP панель проверяет диапазоны, отдельный канал приёма и совместимость настроек. Из V2Ray QUIC убраны неработающие поля защиты, ключа и заголовка. Если сайт стандартной проверки недоступен, в диагностике клиента всё равно видны состояние учётной записи, срок и лимиты.

В [офлайн-справочнике](https://raw.githubusercontent.com/deposist/s-ui-x-extended/v1.1.2/docs/S-UI-X-Extended.html) есть пошаговая настройка первого подключения, разбор частых ошибок и поиск по полям. Сохраните файл как HTML. Язык меняется кнопкой RU/EN на самой странице.

### Как использовать подписку провайдера для выхода в сеть

В разделе «Исходящие» выберите «Подписка». Загрузите список провайдера, выберите основной сервер и при необходимости другой сервер для резерва. Укажите тег созданного выхода в правиле или группе. Панель принимает по HTTP(S) ссылки подключений, списки Base64, sing-box JSON и Clash/Mihomo YAML. Из профиля берутся только самостоятельные серверы. Правила и DNS провайдера не переносятся. Ссылки на локальные файлы и зависимости от других выходов не допускаются. Xray JSON и закрытые зашифрованные форматы не поддерживаются.

- По умолчанию список обновляется раз в сутки. Минимальный интервал составляет одну минуту. Панель ищет точное и однозначное совпадение по имени. Если список не загрузился, данные повреждены или выбранный сервер исчез, продолжит работать последняя сохранённая конфигурация.
- При наличии резерва проверка по умолчанию идёт каждые 30 секунд. Минимальный интервал составляет 5 секунд. Для возврата на основной сервер по умолчанию нужны две успешные проверки подряд. Если недоступны оба сервера, панель сохраняет текущий выбор и не отправляет трафик напрямую. Применение изменённых настроек сервера может ненадолго прервать соединения.
- Если провайдер требует HWID, введите его или сгенерируйте UUID. Можно указать ОС, модель устройства и версию системы. Панель запомнит значения `X-HWID`, `X-Device-OS`, `X-Device-Model` и `X-Ver-OS` и использует их при обновлении даже после перезапуска. Пустые поля не отправляются. При смене хоста, порта или схемы HTTP/HTTPS во время перенаправления эти заголовки удаляются. После правки снова загрузите список и выберите серверы.

### Как управлять несколькими серверами

Раздел «Ноды» остаётся в бета-статусе. Обновите обе панели. Создайте одноразовое приглашение на Master и в течение десяти минут вставьте его на Slave. В нём уже есть полный HTTPS-адрес. При обновлении сохраняются роли панелей и ноды, добавленные вручную.

Укажите на Slave адрес для клиентов. На Master назначьте клиента на одно из входящих подключений Slave. Ссылка появится в подписке после подтверждения со стороны Slave. Перед массовым изменением можно посмотреть список назначений. В карточке ноды видно, почему нет ссылки и до какого времени действует допуск. При штатной отвязке Master ждёт подтверждения от Slave. Принудительная отвязка сразу убирает ссылки. Если Slave недоступен, проверить отзыв старых учётных данных в этот момент невозможно.

Каждый сервер отдельно проверяет число IP и соединений, скорость, расход трафика и срок доступа. Можно задать общую скорость или разные пределы на приём и отдачу. Ноль снимает ограничение скорости или числа соединений. Если за пять минут обновлённый Slave не получит продление допуска, он закроет управляемые соединения. Поддержка отложенного старта, автосброса квоты и дополнительных протоколов зависит от обеих сборок и формата подписки.

В диагностике клиента видны расход и остаток квоты на каждой ноде. Сбои попадают в «Обзор», уведомления можно включить в Telegram. Для проверки VLESS TCP с Master укажите в `SUI_NODE_PROBE_URL` адрес доверенного HTTPS-ресурса с ответом 2xx. При проверке панель перезагрузит выбранное входящее подключение, чтобы добавить и затем убрать временную учётную запись.

### Что ещё исправили за время бета-тестирования

- Клиенты и графики. Панель загружает список по страницам, а поиск, фильтры и сортировка по-прежнему работают по всей базе. При массовой правке строки меняются после успешного сохранения. SQLite рассчитывает точки графиков и копирует историю при резервном копировании. «Обзор» запрашивает только видимых клиентов. Ноды повторно используют актуальные данные подписки, отложенный старт на Slave срабатывает один раз, а AWG пропускает запись неизменившихся счётчиков. При удалении пользователя панель удаляет и его счётчик трафика.
- Соединения. За время бета-серии ядро прошло версии 1.14.1, 1.14.3 и 1.14.4. Сохранились AmneziaWG 3.1, исправление рукопожатия с `random_trailers` и управление пирами WireGuard без остановки. Синхронизация времени и HTTP-клиенты теперь останавливаются вместе с ядром. После изменения вложенных групп и провайдеров панель перезагружает конфигурацию. В TrustTunnel появилась настройка определения MTU пути, в MASQUE можно задать время ожидания рукопожатия и прокси L4. Обновлены режимы Clash API и вывод журнала. При сбросе сети соединения закрываются, а старые потоки больше не меняют счётчики после перезапуска.
- Формы и импорт. Запоздавший ответ больше не затирает новые правки. Поиск клиентов воспринимает спецсимволы буквально, а панель корректно скрывает части сокращённых IPv6-адресов. При смене Host в WebSocket сохраняются остальные заголовки. SSH показывает имя пользователя при входе по ключу. VPN не выдаёт повторные адреса после удаления. Импорт VMess проверяет порт и `allowInsecure`, а при неверном ключе WireGuard появляется ошибка. В JSON-подписке сохраняются базовые параметры TLS при частичной замене. После изменения клиента старые ссылки уходят из кэша.
- Журнал и стабильность. Обычные отказы авторизации MTProxy и сообщения о закрытии канала перенесены на уровень debug. Уровень других ошибок сохранился. Исправлен сбой AnyTLS при одновременной записи и закрытии соединения. В Sudoku ограничен расход памяти при приёме кадров WebSocket, ключи скрыты в истории изменений. Журнал скрывает пароли и в адресах без схемы. Появилась поддержка доменов в Punycode. Обновлены Go, сетевые библиотеки и пакеты Docker.
- Обновление и оплата. В резервные копии входят ноды, назначения, лимиты и полная история списаний. При обновлении панель восстанавливает недостающие номера счетов старых заказов CryptoBot. При переносе DNS сохраняются пути HTTPS/H3 и вложенные фильтры ответов. После прерывания обновления панель сверяет хеши файлов и продолжает очистку или откат. Если перевыпуск сертификата не удался, остаётся прежний сертификат. Установщик сообщает об ошибке удалённого обновления.

### Как обновиться и проверить результат

В Linux передайте установщику номер версии. Две последние команды должны показать `1.1.2` и `active`.

```sh
curl -fLsS https://raw.githubusercontent.com/deposist/s-ui-x-extended/v1.1.2/install.sh | sudo bash -s -- v1.1.2
/usr/local/s-ui/sui -v
systemctl is-active s-ui
```

В Windows распакуйте ZIP для AMD64 или ARM64 и запустите `install-windows.bat` от имени администратора. В выпуск входит исправление сборки архива ARM64. Для Docker на Linux AMD64 и ARM64 укажите в существующем файле Compose образ `ghcr.io/deposist/s-ui-x-extended:v1.1.2`. Сохраните текущие тома. Выполните `docker compose pull s-ui` и `docker compose up -d s-ui`.

Войдите в панель, проверьте состояние ядра и обновите тестовую подписку. Откройте сайт через одно из подключений. Если панели связаны, проверьте на Master срок допуска и статус ссылки.

### Как вернуться к прежней версии

Установите прежнюю версию и восстановите на каждом сервере его базу и ключи из копии до обновления. Версии до beta2 не распознают исходящие подключения типа «Подписка». Если оставляете новую конфигурацию, перед откатом удалите такие выходы и обновите ссылки на них во всех группах и правилах. Beta2 не передаёт HWID, а версии до beta4 не отправляют сведения об устройстве. Провайдер может отказать в обновлении списка без этих заголовков. Если после работы с продлением допуска вы возвращаете Slave на beta9, привяжите его заново.

[Изменения по версиям от beta1 до beta13](https://github.com/deposist/s-ui-x-extended/blob/v1.1.2/CHANGELOG-RU.md) · [Предыдущие выпуски](https://github.com/deposist/s-ui-x-extended/releases)
