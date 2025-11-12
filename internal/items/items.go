package items

import (
	"database/sql"
	"time"
)

type Task struct {
	ID       int
	Name     string
	Created  time.Time //использование специального пакета для присвоения даты и времени
	Deadline time.Time
	Finished sql.NullTime //спец поле которое может быть нулевым
}
