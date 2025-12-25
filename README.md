# Bus Stops Finder

Веб-приложение для поиска остановок, автобусов и времени прибытия на основе данных GTFS эстонского общественного транспорта.

## Требования

- Go 1.21+
- MySQL 5.7+
- Git (опционально)

## Установка

### 1. Настройка базы данных

```bash
mysql -u root -p < schema.sql
```

### 2. Загрузка GTFS данных

```bash
curl -O https://peatus.ee/gtfs/gtfs.zip
unzip gtfs.zip -d gtfs_data
```

### 3. Импорт данных

Используйте скрипт импорта:
```bash
./import_gtfs.sh
```

Или импортируйте вручную через MySQL:
```sql
LOAD DATA LOCAL INFILE '/путь/к/gtfs_data/stops.txt'
INTO TABLE bamba_stops
FIELDS TERMINATED BY ',' 
OPTIONALLY ENCLOSED BY '"'
LINES TERMINATED BY '\n'
IGNORE 1 ROWS
(stop_id, stop_code, stop_name, stop_lat, stop_lon, zone_id, @alias, @stop_area, stop_desc, @lest_x, @lest_y, zone_name, authority)
SET stop_region = COALESCE(NULLIF(zone_name, ''), authority, NULL);
```

Аналогично импортируйте routes.txt, trips.txt, stop_times.txt (см. schema.sql).

### 4. Настройка подключения к БД

Установите переменные окружения или измените значения по умолчанию в main.go:
- DB_USER (по умолчанию: root)
- DB_PASS (по умолчанию: пустой)
- DB_HOST (по умолчанию: localhost)
- DB_PORT (по умолчанию: 3306)
- DB_NAME (по умолчанию: busstops)

### 5. Запуск

```bash
go mod download
go run main.go
```

Приложение будет доступно на http://localhost:8080

## API Endpoints

- GET /api/regions - список регионов
- GET /api/stops?region=REGION_NAME - остановки по региону
- GET /api/buses?stop=STOP_NAME - автобусы для остановки
- GET /api/nearest?lat=LAT&lng=LNG - ближайшая остановка
- GET /api/arrivals?stop=STOP_NAME&bus=BUS_NUMBER - время прибытия

## Структура проекта

```
busStops/
├── main.go          # Backend сервер
├── schema.sql       # SQL схема базы данных
├── import_gtfs.sh   # Скрипт импорта GTFS данных
├── static/          # Frontend файлы
│   └── index.html
└── gtfs_data/       # GTFS данные (не включены в репозиторий)
```
