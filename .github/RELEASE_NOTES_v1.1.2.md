# S-UI-X Extended 1.1.2

[Полные заметки на русском](https://github.com/deposist/s-ui-x-extended/blob/v1.1.2/docs/releases/v1.1.2-ru.md) · [Full release notes in English](https://github.com/deposist/s-ui-x-extended/blob/v1.1.2/docs/releases/v1.1.2.md)

## Русский

Теперь можно добавить второй сервер в действующую подписку клиента, выбрать резервный выход и найти настройку по имени из ошибки sing-box. Всё это делается в S-UI. Выпуск объединяет 13 бета-версий.

**Перед обновлением сохраните базу каждой панели, ключи и сертификаты.** Службы `ccm`, `ocm` и `admin-panel` отключатся. Их записи останутся в архиве базы. Ноды пока в бета-статусе.

### Что изменилось после beta13

- Ядро обновлено с 1.14.4 до [sing-box-extended 1.14.10-extended-2.7.12](https://github.com/deposist/sing-box-extended/tree/v1.14.10-extended-2.7.12). В S-UI можно редактировать вложенные параметры подключений, сервисов, TLS, DNS и правил. У полей есть пояснения и проверка значений. Список зависит от сборки.
- Лупа в «Настройках» находит поле по названию или ключу, например `webPort`. Сохраняются только ваши правки. Появились настройки cookie, истории IP, памяти мониторинга, сертификата для IP и возвратов Stars.
- В «Провайдерах» добавьте список вручную, из файла или по URL. Подключите его к Selector или URLTest. Панель проверит список и защитит от удаления провайдера, который использует группа.
- Доступны Call, отдельные ключи Snell, общие HTTP-клиенты, поставщики сертификатов и сервисы управления ядрами. XHTTP сохраняет отдельную загрузку, сеансы и HTTP/3. У mKCP появились подсказки. Из V2Ray QUIC убраны неработающие поля.
- Старые правила `direct`, загрузка наборов правил и адреса профилировщика переносятся автоматически. Ошибка запуска указывает недостающий тег. Если ядро не применило сохранённую запись, панель предупредит.
- В [руководстве](https://github.com/deposist/s-ui-x-extended/blob/v1.1.2/docs/INSTRUCTIONS-RU.md) есть примеры, разбор ошибок, 147 настроек панели и 754 названия параметров ядра, включая старые. В офлайн-справочнике при смене языка сохраняется место в тексте. Заметки доступны и после установки.

### По обращениям пользователей

- [#5 · Управление нодами](https://github.com/deposist/s-ui-x-extended/issues/5). Обновите обе панели. В «Нодах» создайте приглашение на Master. Вставьте его на Slave в течение десяти минут. На Slave задайте адрес для клиентов. На Master назначьте клиенту вход ноды. После подтверждения со Slave новый сервер появится в прежней подписке.
- [#11 · Формат подписки](https://github.com/deposist/s-ui-x-extended/issues/11). Один URL выдаёт ссылки, JSON или YAML. Приоритет у пути, затем `?format=` и заголовка `Accept`. Без явного формата Clash получает YAML. Работают `/json/…` и `/sub/json/…`. Отключённый формат вернёт 404. Смена секрета отзывает старую ссылку во всех форматах.

### Что вошло из beta1–beta13

- **beta1.** Обычные отказы MTProxy перенесены в `debug`. Обновлены Go и сетевые библиотеки.
- **beta2–beta4.** В «Исходящих → Подписка» выберите основной и резервный серверы из ссылок, Base64, sing-box JSON или Clash YAML. При сбое обновления остаётся прежняя конфигурация. Если недоступны оба сервера, трафик не уйдёт напрямую. HWID, ОС, модель и версия сохраняются после перезапуска и не передаются другому хосту при переадресации.
- **beta5–beta7.** Исправлены архив Windows ARM64 и инструкции Docker. В ядрах 1.14.1 и 1.14.3 сохранились AmneziaWG 3.1 и смена пиров WireGuard без остановки. Добавлены параметры MTU для TrustTunnel, рукопожатия и прокси L4 для MASQUE.
- **beta8.** Ядро 1.14.4, раздел «Ноды», лимиты скорости и соединений. Копии включают назначения, лимиты и историю платежей. Исправлены импорт VMess, выдача адресов VPN, перенос правил DNS, частичная замена TLS и восстановление после прерванного обновления.
- **beta9–beta10.** Привязка по HTTPS, массовые назначения с предпросмотром, проверка VLESS TCP, квоты по нодам и оповещения Telegram. Обновлённый Slave закрывает управляемые соединения через пять минут без продления допуска. Совместимые пары поддерживают отложенный старт и автосброс.
- **beta11–beta13.** Исправлен сбой AnyTLS при закрытии потока. Клиенты загружаются по страницам, поиск работает по всей базе. Графики считает SQLite. Сокращены записи счётчиков AWG, ограничен расход памяти Sudoku, восстанавливаются номера счетов CryptoBot.

### Ранее закрытые задачи

До выхода 1.1.1 закрыли [#1 Mieru и XHTTP](https://github.com/deposist/s-ui-x-extended/issues/1), [#2 AmneziaWG](https://github.com/deposist/s-ui-x-extended/issues/2), [#3 часовой пояс](https://github.com/deposist/s-ui-x-extended/issues/3), [#4 Sudoku](https://github.com/deposist/s-ui-x-extended/issues/4), [#6 устройства AWG](https://github.com/deposist/s-ui-x-extended/issues/6), [#7 TrustTunnel](https://github.com/deposist/s-ui-x-extended/issues/7), [#8 расход памяти](https://github.com/deposist/s-ui-x-extended/issues/8) и [#9 установка на Ubuntu](https://github.com/deposist/s-ui-x-extended/issues/9). В полных заметках можно сравнить прежние исправления и доработки в 1.1.2.

### Обновление

Можно перейти сразу с 1.1.1 или любой беты. В Linux выберите Main в панели или используйте команду ниже. Для Windows распакуйте ZIP своей архитектуры и запустите `install-windows.bat` от администратора. Для Docker сохраните тома и смените образ на `ghcr.io/deposist/s-ui-x-extended:v1.1.2`.

```sh
curl -fLsS https://raw.githubusercontent.com/deposist/s-ui-x-extended/v1.1.2/install.sh | sudo bash -s -- v1.1.2
```

После перезапуска проверьте ядро и обновите тестовую подписку. Для отката верните прежнюю версию и соответствующую копию базы и ключей. [Журнал изменений](https://github.com/deposist/s-ui-x-extended/blob/v1.1.2/CHANGELOG-RU.md)

## English

Add a second server to an existing client subscription, choose a backup outbound and find a setting by the key in a sing-box error. All three are available in S-UI. This release includes all 13 betas.

**Back up each panel’s database, keys and certificates first.** The upgrade stops running `ccm`, `ocm` and `admin-panel` and archives their records in the original database. Nodes remains in beta.

### What changed since beta13

- The core moves from 1.14.4 to [sing-box-extended 1.14.10-extended-2.7.12](https://github.com/deposist/sing-box-extended/tree/v1.14.10-extended-2.7.12). Edit nested connection, service, TLS, DNS and routing options in S-UI with explanations and validation. Available fields depend on the build.
- Search Settings by label or key, such as `webPort`. Only edited fields are saved. Configure cookies, IP retention, monitoring memory, IP certificates and Stars refund policy.
- Add inline, local or remote Providers to Selector and URLTest groups. The panel checks the list and prevents removal of a provider that a group still uses.
- Configure Call, individual Snell keys, HTTP clients, certificate providers and core management services. XHTTP keeps separate downloads, session settings and HTTP/3. mKCP has field help. V2Ray QUIC drops unused controls.
- The upgrade migrates `direct` actions, rule-set downloads and profiler addresses. Startup errors identify missing tags. The panel warns you if the core cannot apply a saved change.
- The [guide](https://github.com/deposist/s-ui-x-extended/blob/v1.1.2/docs/INSTRUCTIONS-EN.md) covers examples, troubleshooting, 147 panel settings and 754 core option names, including legacy names. Switching languages in the offline handbook keeps your place. Release notes remain available after installation.

### User requests

- [#5 · Remote nodes](https://github.com/deposist/s-ui-x-extended/issues/5). Upgrade both panels. In Nodes, create an invitation on Master and paste it on Slave within ten minutes. Set the client-facing address and assign clients to an inbound from Master. Slave confirms before the new server appears in the existing subscription.
- [#11 · Subscription formats](https://github.com/deposist/s-ui-x-extended/issues/11). One URL serves links, JSON or YAML. The panel checks the path, then `?format=`, then `Accept`. Clash defaults to YAML. Both `/json/…` and `/sub/json/…` work. Disabled formats return 404. Secret rotation revokes old links in every format.

### Highlights from beta1–beta13

- **beta1.** Routine MTProxy rejections moved to `debug`. Updated Go and network libraries.
- **beta2–beta4.** In Outbounds → Subscription, pin a primary and backup from links, Base64, sing-box JSON or Clash YAML. Failed refreshes keep the working configuration. If both servers fail, traffic never falls back to direct. HWID and device details survive restarts and stay out of cross-origin redirects.
- **beta5–beta7.** Fixed Windows ARM64 ZIPs and Docker instructions. Cores 1.14.1 and 1.14.3 retained AmneziaWG 3.1 and live WireGuard peer changes. Added TrustTunnel path MTU controls and MASQUE handshake and L4 proxy settings.
- **beta8.** Core 1.14.4, Nodes, speed and connection limits. Backups include assignments, limits and charge history. Fixed VMess imports, VPN addresses, DNS migrations, partial TLS overrides and interrupted update recovery.
- **beta9–beta10.** HTTPS pairing, bulk previews, VLESS TCP checks, per-node quotas and Telegram alerts. Updated Slaves close managed connections after five minutes without renewal. Compatible pairs support delayed start and automatic resets.
- **beta11–beta13.** Fixed an AnyTLS stream closure race. Clients load by page with full-list search. SQLite calculates charts. AWG skips redundant writes. Sudoku limits frame allocations. The upgrade restores missing CryptoBot invoice references.

### Previously closed issues

The [issue history table](https://github.com/deposist/s-ui-x-extended/blob/v1.1.2/docs/releases/v1.1.2.md#previously-closed-github-issues) separates fixes shipped by 1.1.1 from follow-up work in 1.1.2 for #1 Mieru/XHTTP, #2 AmneziaWG, #3 chart time zone, #4 Sudoku, #6 AWG devices, #7 TrustTunnel, #8 memory use and #9 Ubuntu installation.

### Upgrade

Upgrade directly from 1.1.1 or any beta. On Linux, choose Main in the panel or see the [installer command](https://github.com/deposist/s-ui-x-extended/blob/v1.1.2/docs/releases/v1.1.2.md#upgrade-and-check). On Windows, extract the matching ZIP and run `install-windows.bat` as Administrator. With Docker, keep the existing volumes and select `ghcr.io/deposist/s-ui-x-extended:v1.1.2`.

After restart, check the core status and refresh a test subscription. To roll back, restore the previous version with the matching database and keys. [Changelog](https://github.com/deposist/s-ui-x-extended/blob/v1.1.2/CHANGELOG-EN.md)
