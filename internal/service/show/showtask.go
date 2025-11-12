package showtask

import (
	"database/sql"
	"fmt"
	"tasktracker/internal/items"
)

func ShowTasks(db *sql.DB, descriptor int) error {
	const request0 string = "SELECT id,name,created,deadline,finished FROM completed.tasks"
	const request1 string = "SELECT id,name,created,deadline,finished FROM uncompleted.tasks"
	const request2 string = "SELECT id,name,created,deadline,finished FROM main.tasks"
	var err error

	switch descriptor {
	case 0:
		err = WriteSlc(db, request0)
	case 1:
		err = WriteSlc(db, request1)
	case 2:
		err = WriteSlc(db, request2)
	}

	if err != nil {
		return fmt.Errorf("ShowTasks:%w ", err)
	}

	return nil
}

// запись в слайс результата обращения
func WriteSlc(db *sql.DB, request string) error {
	var tasks []items.Task
	tasks, err := UploadTable(db, request)
	if err != nil {
		return fmt.Errorf("WriteSlc:%w ", err)
	}

	for _, v := range tasks {
		fmt.Println(v)
	}
	return nil
}

// Выгрузка запрошенной базы
func UploadTable(db *sql.DB, request string) ([]items.Task, error) {
	//Получение доступа к БД и направление запроса db.Query(request) - как раз эти запросы направляет
	rows, err := db.Query(request)
	if err != nil {
		return nil, fmt.Errorf("db.Query прервана: %w", err)
	}
	//Закрываем соединение. Нужно обязательно закрывать иначе когда нужно будет обратиться к БД и соединение не будет закрыто, будет ошибка доступа.
	defer rows.Close()

	//Массив задач - для загрузки туда стека задач из таблицы
	var tasks []items.Task

	//rows.Next() - выгружает данные из таблицы построчно.
	for rows.Next() {
		//чтоб было куда класть элементы таблицы
		var t items.Task
		//записать из строки в поля экземпляра t
		if err := rows.Scan(&t.ID, &t.Name, &t.Created, &t.Deadline, &t.Finished); err != nil {
			return nil, fmt.Errorf("rows.Scan: %w", err)
		}
		//сохранить строку в срез
		tasks = append(tasks, t)
	}

	//не знаю нахуя вообще это нужно потому что ошибки я вообще не логирую и не собираю но пусть будет
	if err := rows.Err(); err != nil {
		fmt.Println("rows.Err: прервана: %w", err)
	}

	return tasks, nil
}
