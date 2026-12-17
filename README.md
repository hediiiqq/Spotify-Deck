# Spotify Deck

Компактный настольный медиаконтроллер для управления воспроизведением Spotify на базе Raspberry Pi и Go. Работает самостоятельно по Wi-Fi через Spotify Web API (Spotify Connect) — без установки какого-либо софта на ПК.

> ⚠️ Проект в активной разработке (pet-project для изучения Go).

## Возможности

- Отображение обложки трека на размытом фоне, названия, исполнителя и прогресса воспроизведения
- Всплывающий тач-оверлей (OSD) с перемоткой, лайком, кнопками управления и выбором устройства Spotify Connect
- Переключение треков свайпами по экрану
- Физическое управление: энкодер EC11 (громкость и Play/Pause) + 2 кнопки (предыдущий / следующий трек)

## Железо

- **Одноплатник:** Raspberry Pi 3 Model B v1.2
- **Дисплей:** Waveshare 4.3" DSI (800×480, IPS, 5-точечный емкостный тач)
- **Управление:** энкодер EC11 + 2 кнопки (Kailh Choc V1 или тактовые 12×12 мм)
- **Питание:** 5V / 2.5A (Micro-USB)

### Подключение к GPIO (BCM)

| Элемент | Пин | GPIO (BCM) | Физический пин |
| :--- | :--- | :--- | :--- |
| Энкодер EC11 | `CLK` | GPIO 17 | Pin 11 |
| Энкодер EC11 | `DT` | GPIO 27 | Pin 13 |
| Энкодер EC11 | `SW` | GPIO 22 | Pin 15 |
| Энкодер EC11 | `VCC` / `GND` | 3.3V / GND | Pin 1 / Pin 9 |
| Кнопка «Назад» | `SIG` | GPIO 23 | Pin 16 |
| Кнопка «Вперёд» | `SIG` | GPIO 24 | Pin 18 |
| Общий минус кнопок | `GND` | GND | Pin 14 |

## Стек

- **Язык:** Go
- **Графика и UI:** [Ebitengine](https://github.com/hajimehoshi/ebiten)
- **Spotify API:** [zmb3/spotify/v2](https://github.com/zmb3/spotify) + `golang.org/x/oauth2`
- **GPIO:** [periph.io](https://periph.io/)
- **ОС на Raspberry Pi:** Raspberry Pi OS Lite (64-bit, Bookworm)

## Структура проекта

```text
spotify-deck/
├── cmd/spotify-deck/   # Точка входа (main.go)
├── internal/
│   ├── spotify/        # Авторизация OAuth2 и клиент Spotify Web API
│   ├── hardware/       # Работа с GPIO (и эмуляция ввода на ПК)
│   └── ui/             # Интерфейс 800×480 на Ebitengine
├── .env.example        # Пример переменных окружения
└── README.md
```

## Планы по разработке (Roadmap)

### Spotify API и бэкенд
- [x] Реализовать OAuth2-авторизацию через локальный HTTP-сервер и сохранение токена (`token.json`)
- [x] Настроить фоновый опрос состояния плеера (раз в 1.5–2 сек) и локальную интерполяцию прогресс-бара
- [x] Добавить команды управления: Play/Pause, переключение треков, перемотка, лайк и выбор устройства Spotify Connect
- [x] Реализовать буферизацию (debounce) команд громкости, чтобы не упираться в лимиты API

### Графический интерфейс (Ebitengine, 800×480)
- [x] Экран ожидания: загрузка и кэш обложек, размытый фон , трек, исполнитель и линия прогресса
- [x] Всплывающий оверлей (OSD) по касанию с автоскрытием через 3–4 секунды: ползунок перемотки, кнопки управления, лайк, список устройств
- [x] Анимации и индикатор громкости, переключение треков свайпами влево/вправо

### Ввод и сборка под Raspberry Pi
- [x] Сделать общий интерфейс ввода + эмуляцию энкодера и кнопок с клавиатуры/мыши для разработки на ПК
- [ ] Реализовать работу с GPIO на `periph.io` (прерывания + программный антидребезг) через build tags под Linux
- [ ] Настроить кросс-компиляцию (`GOOS=linux GOARCH=arm64`) и юнит-файл `systemd` для автозапуска

### Идеи на будущее
- [ ] Поддержка Spotify Canvas (получение видео-лупов через `spclient` / Protobuf и декодирование через `ffmpeg`)

## Быстрый старт (на ПК)

1. Создай приложение в [Spotify Developer Dashboard](https://developer.spotify.com/dashboard) (требуется Spotify Premium) и добавь Redirect URI:
   ```text
   http://127.0.0.1:8888/callback
   ```

2. Создай файл `.env` в корне проекта:
   ```env
   SPOTIFY_ID=your_client_id
   SPOTIFY_SECRET=your_client_secret
   SPOTIFY_REDIRECT_URI=http://127.0.0.1:8888/callback
   ```

3. Запусти проект:
   ```bash
   go run ./cmd/spotify-deck
   ```

## Кросс-компиляция под Raspberry Pi

```bash
GOOS=linux GOARCH=arm64 go build -o spotify-deck ./cmd/spotify-deck
```