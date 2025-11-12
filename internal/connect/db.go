package connect

import (
	"database/sql"
	"fmt"
	"os"
	"time"

	_ "github.com/jackc/pgx/v5/stdlib"
	"github.com/joho/godotenv"
)

// фУНКЦИЯ ПОДКЛЮЧЕНИЯ К БАЗЕ ДАННЫХ
func ConnectDB() (*sql.DB, error) {
	//Подгрузка коннекта в переменную серды окружения
	_ = godotenv.Load()

	connStr := os.Getenv("DATABASE_URL")
	if connStr == "" {
		return nil, fmt.Errorf("DATABASE_URL is not set")
	}

	//с помощью диспетчера database/sql создаем переменную в которую помещаем готовую структуру с данными для подключения. На данном этапе подключения нет, осуществляется только подготовка данных.
	db, err := sql.Open("pgx", connStr)
	if err != nil {
		return nil, err
	}

	// устанавливаем лимиты по открытым и простаивающим соединениям для оптимизации
	db.SetMaxOpenConns(10)
	db.SetMaxIdleConns(5)
	db.SetConnMaxLifetime(time.Hour)

	//инициируем подключение командой Ping. Если подкключение не получиться установить, то будет ошибка с описанием.
	if err := db.Ping(); err != nil {
		return nil, err
	}

	return db, nil
}
