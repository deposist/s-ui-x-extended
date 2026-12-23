## S-UI-X Extended

[English](README.md) | [Русский](README-RU.md)

<p align="center">
  <img width="492" height="450" alt="Логотип S-UI-X Extended" src="https://raw.githubusercontent.com/deposist/s-ui-x-extended/refs/heads/main/docs/592996937-cfc9da97-f8ea-4c68-961c-2bf164932272.png" />
</p>
<p align="center">
  <a href="https://github.com/deposist/s-ui-x-extended/releases/latest">
    <img src="https://img.shields.io/github/v/release/deposist/s-ui-x-extended?style=for-the-badge&label=release" alt="Релиз">
  </a>
  <a href="https://github.com/deposist/s-ui-x-extended/releases">
    <img src="https://img.shields.io/github/downloads/deposist/s-ui-x-extended/total?style=for-the-badge&label=downloads" alt="Всего загрузок">
  </a>
  <a href="https://github.com/deposist/s-ui-x-extended/blob/main/LICENSE">
    <img src="https://img.shields.io/github/license/deposist/s-ui-x-extended?style=for-the-badge" alt="Лицензия">
  </a>
  <a href="https://github.com/deposist/s-ui-x-extended/stargazers">
    <img src="https://img.shields.io/github/stars/deposist/s-ui-x-extended?style=for-the-badge" alt="Звезды">
  </a>
</p>

<p align="center">
  <img width="1024" alt="Скриншоты панели S-UI-X Extended" src="https://github.com/deposist/s-ui-x-extended/blob/main/docs/screen1.png" />
</p>

<p align="center">
  <img width="1024" alt="Поддержать разработку S-UI-X Extended" src="docs/support-s-ui-x.png" />
</p>

## Поддержать S-UI-X Extended

S-UI-X Extended это проект с открытым исходным кодом. Пожертвования помогают оплачивать разработку, работу над безопасностью, тестирование и подготовку релизов.

- WEB: [https://web.tribute.tg/d/LRJ](https://web.tribute.tg/d/LRJ)
- Telegram: [https://t.me/tribute/app?startapp=dLRJ](https://t.me/tribute/app?startapp=dLRJ)

| Сеть | Адрес |
| ---- | ----- |
| TON | `UQB5-DZ3q5vjXGf3_tVUeOHPNuXMLh8lfY0MPW3uGzjdOzke` |
| ETH | `0x0e67e1b4363a163c36943Ef4F9227c3126bB952B` |
| SOL | `BtFm5E1BrUjpoaDNwv3emc2qbyvqkn6ECnDzwhgRn7Df` |
| TRX | `TFqEbp1Z82ZQebzDdsW1MbytMvVsHJGpPd` |
| BTC | `bc1qn86mfmsnackfwvjd4czjaalv75sh830fws7xc9` |

S-UI-X Extended это веб-панель на собственном форке [`sing-box-extended`](https://github.com/deposist/sing-box-extended). Ядро основано на [`shtorm-7/sing-box-extended`](https://github.com/shtorm-7/sing-box-extended) и `SagerNet/sing-box`.

Этот репозиторий основан на `alireza0/s-ui`, начиная с `v1.4.1`. Он сохраняет паритет с upstream s-ui-x `v1.5.10-beta7` и работает на ядре `sing-box-extended`.

Можно использовать опубликованные скрипты установки или сделать форк репозитория и собрать проект самостоятельно.

> Отказ от ответственности: проект предназначен только для личного обучения и обмена знаниями. Не используйте его в незаконных целях.

## Релизы

- [Как настроить S-UI-X Extended](docs/INSTRUCTIONS-RU.md) — первое подключение и 16 глав с примерами.
- [Настройки панели](docs/ru/fields.md) — как найти поле и что изменится при его настройке.
- [Параметры по типам](docs/ru/options.md) и [алфавитный указатель](docs/ru/parameters.md) — для протоколов, правил и служб ядра.
- [Словарь терминов](docs/ru/glossary.md) и [руководство на английском](docs/INSTRUCTIONS-EN.md).

История релизов и заметки по обновлению:

- Английский changelog: [`CHANGELOG-EN.md`](CHANGELOG-EN.md)
- Русский changelog: [`CHANGELOG-RU.md`](CHANGELOG-RU.md)
- Changelog на упрощенном китайском: [`CHANGELOG-ZH.md`](CHANGELOG-ZH.md)
- [Что изменилось в v1.1.2 и как обновиться](docs/releases/v1.1.2-ru.md) · [English](docs/releases/v1.1.2.md)
- [Скачать справочник на русском и английском](https://raw.githubusercontent.com/deposist/s-ui-x-extended/v1.1.2/docs/S-UI-X-Extended.html). Сохраните страницу как HTML и откройте её в браузере. Поиск и переключатель RU/EN работают без интернета.
- Справка по паритету с upstream: [`docs/releases/v1.5.10-beta7.md`](docs/releases/v1.5.10-beta7.md)

## Чем отличается от `alireza0/s-ui`

<details>
  <summary>Показать подробности</summary>

Форк рассчитан на совместимость с существующими установками 1.x. Можно заменить бинарный файл на уже установленном сервере, а панель выполнит миграции базы при первом запуске. Поведение протоколов остается близким к upstream; основные изменения относятся к безопасности, эксплуатации, наблюдаемости, обновлениям и интерфейсу администратора.

- При свежей установке создается случайный первый пароль администратора. Пароли хранятся через bcrypt, браузерные сессии используют усиленные cookie, изменяющие API-запросы из браузера требуют CSRF-защиты, а API-токены хранятся в виде хэшей с правами `admin`, `read`, `write` или `observability`.
- Учетные данные Telegram, прокси-учетные данные, install salt и другие чувствительные настройки шифруются при хранении через secretbox. Сообщения Telegram, детали аудита, подписи резервных копий и история изменений редактируются перед выходом из панели.
- Сетевые входные данные проверяются строже. `X-Forwarded-For` игнорируется без настроенных доверенных прокси. Загрузка внешних подписок проверяет URL и resolved IP, по умолчанию блокирует private и loopback цели, ограничивает ответ 4 MiB и повторно проверяет IP во время dial.
- Подписки поддерживают отдельные секреты для каждого клиента в форматах link, JSON и Clash. Старые URL по имени клиента работают, пока `subSecretRequired=false`. Ответы подписок очищают headers, применяют лимиты на IP, поддерживают gzip и недолго кэшируют успешный вывод.
- В бета-версии раздел [«Ноды»](#ноды-master-и-slave) позволяет связать панели, назначить клиентам входящие на удалённом сервере и проверить, появились ли подключения в подписке.
- sing-box запускается как встроенная Go-библиотека, а не как subprocess. Изменения clients, TLS, inbounds, outbounds, endpoints и services применяются через hot apply к затронутому объекту, когда это возможно. Полный restart используется только если изменение требует его или hot apply не может безопасно сохранить running config.
- Маршрутизация включает outbound-группы под управлением панели и участников от providers. Группы Selector, URLTest, fallback и failover используют проверку tag-ссылок, предварительный просмотр и capability metadata. Тип `failover` под управлением панели проверяет участников по HTTPS, переводит новые подключения с отказавшего активного участника и поддерживает явные all-down policies.
- Панель умеет обновляться из Settings. Администратор может проверить stable или beta-релизы, сверить скачанный бинарный файл с release SHA-256, применить обновление и автоматически откатиться, если новый бинарный файл несколько раз не стартует. Действие записывается в audit и требует повторного ввода пароля.
- Backup и import стали осторожнее. Import ограничен 64 MiB, проверяет SQLite magic, использует staging, read-only integrity checks, schema migrations и rollback к предыдущей базе при ошибке. Локальный незашифрованный экспорт базы стримит подготовленный SQLite-файл вместо буферизации всего backup в памяти.
- Audit и observability встроены в панель. Панель хранит audit events с retention cleanup, предоставляет scoped и paginated audit API, хранит bounded logs, собирает bounded observability buckets и публикует realtime events через защищенный WebSocket path с одноразовыми tokens и Origin checks.
- История IP клиентов по умолчанию хранится как salted hashes. Raw IP display включается отдельно, retention настраивается, а enforce mode отклоняет только новые подключения сверх лимита и не закрывает активные.
- HTTP-серверы панели и подписок используют read, write, header и idle timeouts. TLS использует `MinVersion = 1.2`. Security headers включены, а ответы подписок помечены no-store. Если сохраненный listen IP больше не существует на хосте, fallback остается ограниченным и не расширяет доступ молча.
- Nexus это основной интерфейс панели. Общие страницы переиспользуют существующие компоненты там, где это практично, настройки показывают defaults и help text, release notes обновлений отображаются как безопасный Markdown, а route-based code splitting не добавляет тяжелые views в initial page load.
- Работа над производительностью покрывает ежедневные операции: оптимизированные stats queries и chart downsampling, пакетная запись stats, меньше повторных settings reads в `/api/load`, параллельное чтение независимых данных загрузки, одна сериализация на WebSocket broadcast и разделенные frontend vendor chunks для browser cache.
- Панель, install script и terminal menu включают локализацию на английском, русском и китайском.

</details>

## Ноды Master и Slave

Откройте **Прокси → Ноды → Привязка панелей и роли**. Если список пуст, нажмите **Связать панели**. Кнопка **Добавить вручную** предназначена для серверов, которые подключаются к менеджеру нод sing-box.

1. На панели, где хранятся клиенты и подписки, нажмите **Сделать эту панель Master** и **Создать код привязки**. Чтобы скопировать приглашение, откройте Master по HTTPS. Одноразовый код действует десять минут.
2. Установите панель на второй сервер. Если там уже есть локальные клиенты, перенесите их на Master. Отключите активные дочерние ноды. В разделе **Slave** вставьте приглашение, проверьте адрес и нажмите **Подключить как Slave**. Можно ввести код и полный HTTPS-адрес Master с путём панели вручную. Сервер Slave должен доверять цепочке сертификатов Master.
3. На Slave настройте входящие, исходящие, маршрутизацию и TLS. Сохраните публичное DNS-имя или IP-адрес, по которому будут подключаться клиенты, без схемы и порта. После синхронизации Master покажет входящие этой ноды.
4. На Master нажмите **Клиенты** в строке ноды, выберите входящее и отметьте клиентов. Проверьте список изменений и нажмите **Применить назначения**. Когда Slave подтвердит доступ, обновите подписку. В диагностике клиента видно, опубликована ли ссылка.
5. Для штатной отвязки нажмите **Отключить ноду** на Master, пока Slave доступен. При принудительной отвязке ссылки сразу исчезнут из новых подписок. На обновлённой панели Slave доступ прекратится по истечении срока подтверждения. На старых версиях может потребоваться локальная отвязка.

Кнопка **Проверить подключение** запускает дополнительную проверку через опубликованное входящее VLESS TCP. На Master задайте в `SUI_NODE_PROBE_URL` адрес доверенного HTTPS-ресурса, который отвечает кодом 2xx. Если у ресурса частный центр сертификации, укажите путь к его сертификату в `SUI_NODE_PROBE_CA_FILE`. Для установки и удаления временной учётной записи панель перезагружает выбранное входящее.

Каждый сервер отдельно учитывает трафик и применяет ограничения по IP, скорости, числу соединений и сроку доступа. Набор доступных протоколов зависит от сборок обеих панелей и формата подписки. После отката Slave на beta9 повторите привязку, если до отката панель использовала подтверждение доступа.

## Поддерживаемые протоколы

<details>
  <summary>Показать поддерживаемые протоколы</summary>

Список следует capability matrix репозитория. Для части протоколов, endpoints и services нужна сборка с соответствующими core tags.

### Входящие протоколы

| Протокол | Примечания |
| :--- | :--- |
| Socks | |
| HTTP | |
| Mixed | Socks + HTTP на одном порту |
| Shadowsocks | AEAD-шифры, методы 2022 |
| VMess | UUID-авторизация, xudp/gRPC/WS |
| VLESS | Reality / TLS-транспорт |
| Trojan | HTTPS-маскировка, fallback |
| Naive | Сетевой стек Chromium |
| Hysteria | QUIC-транспорт |
| Hysteria2 | QUIC-транспорт |
| TUIC | QUIC-транспорт |
| AnyTLS | |
| ShadowTLS | Detour к скрытому протоколу |
| Mieru | Stealth-протокол |
| Sudoku | HTTP-маскировка; автоматическая доставка отдельных split key клиентам |
| TrustTunnel | QUIC-туннель |
| SSH | Эмуляция SSH-сервера |
| MTProxy | Telegram-прокси, FakeTLS, отдается как `tg://proxy` |
| Direct | Проброс порта / relay |
| Tun | Виртуальный сетевой интерфейс |
| Redirect | Прозрачный redirect proxy в Linux |
| TProxy | Прозрачный proxy в Linux |
| Bond | Нативная агрегация inbound в core |
| Core failover | Нативный failover inbound в core |

### Исходящие протоколы

| Протокол | Примечания |
| :--- | :--- |
| Direct | Прямой трафик без прокси |
| Block | Тихий сброс трафика |
| Socks | |
| HTTP | |
| Shadowsocks | |
| VMess | |
| VLESS | |
| Trojan | |
| Naive | |
| Tor | SOCKS5 к Tor daemon |
| SSH | |
| ShadowTLS | |
| AnyTLS | |
| Mieru | |
| TrustTunnel | |
| Sudoku | |
| MASQUE | |
| OpenVPN | |
| Hysteria | |
| Hysteria2 | |
| TUIC | |
| Core failover | Нативный dial-time failover в core |

### Исходящие группы

| Тип | Управляется | Примечания |
| :--- | :--- | :--- |
| Selector | Core | Ручное переключение, участника выбирает оператор |
| URLTest | Core | Автовыбор участника с минимальной latency |
| Fallback | Core | Failover во время подключения |
| Failover | Panel | Периодические health checks и all-down policies; влияет на новые подключения |

### Провайдеры

| Тип | Примечания |
| :--- | :--- |
| Inline | Участники задаются вручную в панели |
| Local | Локальный file provider |
| Remote | Удаленный subscription provider |

### Конечные точки

| Тип | Примечания |
| :--- | :--- |
| WireGuard | Нужна core-сборка с WireGuard |
| Tailscale | Нужна core-сборка с Tailscale |
| VPN | WARP/VPN endpoint для клиента и сервера |

### Сервисы ядра

| Сервис | Примечания |
| :--- | :--- |
| resolved | DNS resolver service |
| ssm-api | SSM API service |
| derp | DERP service |
| oom-killer | Нужна core-сборка с oom-killer |
| profiler | Сервис профилирования для разработки |

</details>

## Поддерживаемые платформы

| Платформа | Архитектура | Статус |
|----------|--------------|---------|
| Linux | amd64, arm64, armv7, armv6, armv5, 386, s390x | Поддерживается |
| Windows | amd64, 386, arm64 | Поддерживается |
| macOS | amd64, arm64 | Экспериментальная поддержка |

## Информация об установке по умолчанию

- Порт панели: 2095
- Путь панели: /app/
- Порт подписки: 2096
- Путь подписки: /sub/
- Новый лимит запросов подписки с одного IP (`subRateLimitPerIP`) действует со следующего запроса.
- Имя пользователя: admin
- При первой установке панель сохраняет пароль в закрытом файле рядом с базой данных. Путь к нему указан в сообщении `initial admin password saved to` при запуске. В Linux его можно найти через `journalctl -u s-ui`. При первом входе смените пароль и удалите файл, если он остался.

## Форматы подписки

Во всех форматах используется один и тот же секрет клиента. По умолчанию сервер подписок слушает порт `2096`, а панель управления — `2095`.

| Формат | Путь по умолчанию | Заголовок запроса к `/sub/<секрет>` |
| --- | --- | --- |
| Ссылки | `/sub/<секрет>` | `Accept: text/plain` или без предпочтений |
| JSON для sing-box | `/json/<секрет>` или `/sub/<секрет>?format=json` | `Accept: application/json` |
| YAML для Clash | `/clash/<секрет>` или `/sub/<секрет>?format=clash` | `Accept: application/yaml` или `Accept: text/yaml` |

Сначала сервер проверяет формат в пути, затем параметр `format`, затем заголовок `Accept`. Если подходящий тип не указан, клиент с `User-Agent`, который начинается с `Clash`, по умолчанию получает YAML. Остальные получают ссылки. Для отключённого формата сервер возвращает HTTP 404.

Если `?format=json` работает, а `/json/` возвращает 404, проверьте, какие пути обратный прокси направляет на сервер подписок. Если прокси пропускает только `/sub/`, используйте параметр `format` или пути `/sub/json/<секрет>` и `/sub/clash/<секрет>`. Сохраняйте путь и параметры запроса при проксировании. Чтобы лимит запросов учитывал IP каждого клиента, укажите IP-адреса или подсети прокси в `SUI_TRUSTED_PROXIES` и настройте передачу `X-Forwarded-For`.

## Установка или обновление

Перед обновлением сделайте резервную копию базы. Если панели связаны, сохраните копию на каждом сервере и обновите обе стороны. [Что изменилось с версии 1.1.1 и как вернуться к прежней версии](docs/releases/v1.1.2-ru.md).

### Стабильная версия 1.1.2 для Linux

```sh
curl -fLsS https://raw.githubusercontent.com/deposist/s-ui-x-extended/v1.1.2/install.sh | sudo bash -s -- v1.1.2
/usr/local/s-ui/sui -v
systemctl is-active s-ui
```

Передайте `v1.1.2` установщику явно. Без аргумента он выберет последнюю стабильную версию на GitHub независимо от адреса скрипта. После обновления проверьте, что панель показывает версию `1.1.2`, а служба отвечает `active`.

### Установка из локальной копии

```sh
git clone --branch v1.1.2 --depth 1 https://github.com/deposist/s-ui-x-extended.git
cd s-ui-x-extended
sudo bash install.sh v1.1.2
```

### Windows

Скачайте `v1.1.2` на [странице релиза](https://github.com/deposist/s-ui-x-extended/releases/tag/v1.1.2), распакуйте ZIP и запустите `install-windows.bat` от имени администратора.

Существующие установки сохраняют settings, users, inbounds, outbounds, clients, TLS, services и tokens. Миграции базы запускаются автоматически при первом старте. Заметки по обновлению и откату находятся в changelog: [EN](CHANGELOG-EN.md), [RU](CHANGELOG-RU.md), [中文](CHANGELOG-ZH.md).

## Ручная установка

<details>
  <summary>Показать шаги ручной установки</summary>

### Linux

1. Скачайте последнюю версию S-UI-X Extended для вашей системы и архитектуры из GitHub: [https://github.com/deposist/s-ui-x-extended/releases/latest](https://github.com/deposist/s-ui-x-extended/releases/latest)
2. Необязательно: скачайте последнюю версию `s-ui.sh`: [https://raw.githubusercontent.com/deposist/s-ui-x-extended/v1.1.2/s-ui.sh](https://raw.githubusercontent.com/deposist/s-ui-x-extended/v1.1.2/s-ui.sh)
3. Необязательно: скопируйте `s-ui.sh` в `/usr/bin/` и выполните `chmod +x /usr/bin/s-ui`.
4. Распакуйте tar.gz-архив S-UI-X Extended в выбранный каталог и перейдите в распакованную папку.
5. Скопируйте файлы `*.service` в `/etc/systemd/system/`, затем выполните `systemctl daemon-reload`.
6. Выполните `systemctl enable s-ui --now`, чтобы включить автозапуск и запустить службу `s-ui`, используемую S-UI-X Extended.

Ядро запускается вместе с панелью.

### Windows

1. Скачайте последнюю версию для Windows из GitHub: [https://github.com/deposist/s-ui-x-extended/releases/latest](https://github.com/deposist/s-ui-x-extended/releases/latest)
2. Скачайте подходящий пакет для Windows, например `s-ui-windows-amd64.zip`.
3. Распакуйте ZIP-файл в выбранный каталог.
4. Запустите `install-windows.bat` от имени администратора.
5. Следуйте инструкциям мастера установки.
6. Откройте панель: http://localhost:2095/app

</details>

## Удаление S-UI-X Extended

```sh
sudo -i

systemctl disable s-ui  --now

rm -f /etc/systemd/system/s-ui.service
systemctl daemon-reload

rm -fr /usr/local/s-ui
rm /usr/bin/s-ui
```

## Установка с помощью Docker

<details>
   <summary>Показать подробности</summary>

### Использование

Шаг 1: установите Docker

```shell
curl -fsSL https://get.docker.com | sh
```

Шаг 2: установите S-UI-X Extended

Для новой установки на Linux с процессором AMD64 или ARM64 скачайте [файл Docker Compose](docker-compose.yml) в отдельный каталог. В нём уже указана версия `v1.1.2`. Если панель работает в Docker, оставьте существующие тома и укажите `ghcr.io/deposist/s-ui-x-extended:v1.1.2` в своём файле Compose. Смена каталога или имени тома может создать пустую базу.

```sh
docker compose pull s-ui
docker compose up -d s-ui
docker compose ps s-ui
```

Файл проекта использует сеть хоста. Если вы изменили порт, путь или протокол панели, задайте `SUI_HEALTHCHECK_URL` для нового адреса входа. [Пример и проверка](docs/ru/server.md).

Самостоятельная сборка образа:

```shell
git clone https://github.com/deposist/s-ui-x-extended
docker build -t s-ui-x-extended .
```

</details>

## Ручной запуск для разработки и участия в проекте

<details>
   <summary>Показать подробности</summary>

### Сборка и запуск полного проекта

```shell
./runSUI.sh
```

### Клонирование репозитория

```shell
git clone https://github.com/deposist/s-ui-x-extended
```

### Фронтенд

Код фронтенда находится в каталоге [frontend](frontend).

### Бэкенд

Перед сборкой бэкенда нужно хотя бы один раз собрать фронтенд.

Сборка бэкенда:

```shell
rm -fr web/html/*
cp -R frontend/dist/ web/html/
go build -o sui main.go
```

Запуск бэкенда из корня репозитория:

```shell
./sui
```

</details>

## Языки

- Английский
- Персидский
- Вьетнамский
- Упрощенный китайский
- Традиционный китайский
- Русский

## Переменные окружения

В [руководстве по запуску на сервере](docs/ru/server.md) описаны переменные окружения, их исходные значения, настройка за обратным прокси и примеры для systemd и Docker.

При установке через `install.sh` в системе с systemd панель создаёт ключ `SUI_SECRETBOX_KEY` и сохраняет его в `/etc/s-ui/secretbox.env`. Держите этот файл в секрете. Для восстановления [сохраните ключи](docs/ru/server.md#какие-ключи-сохранить-при-переезде) отдельно от копии базы.

## SSL-сертификаты

<details>
  <summary>Показать подробности</summary>

### Certbot

```bash
snap install core; snap refresh core
snap install --classic certbot
ln -s /snap/bin/certbot /usr/bin/certbot

certbot certonly --standalone --register-unsafely-without-email --non-interactive --agree-tos -d <ваш домен>
```

</details>

#### Благодарности

- Автор оригинальной панели: [alireza0/s-ui](https://github.com/alireza0/s-ui)
- Extended-ядро: [deposist/sing-box-extended](https://github.com/deposist/sing-box-extended)
- Исходное extended-ядро: [shtorm-7/sing-box-extended](https://github.com/shtorm-7/sing-box-extended)

<picture>
  <source media="(prefers-color-scheme: dark)" srcset="https://api.star-history.com/chart?repos=deposist/s-ui-x-extended&type=date&theme=dark" />
  <source media="(prefers-color-scheme: light)" srcset="https://api.star-history.com/chart?repos=deposist/s-ui-x-extended&type=date" />
  <img alt="График истории звезд" src="https://api.star-history.com/chart?repos=deposist/s-ui-x-extended&type=date" />
</picture>
