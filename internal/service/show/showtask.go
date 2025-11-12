package showtask

import (
	"database/sql"
	"fmt"
	"tasktracker/internal/items"
)

func ShowTasks(db *sql.DB, descriptor int) error {
	var request0 string = "SELECT id,name,created,deadline,finished FROM completed.tasks"
	var request1 string = "SELECT id,name,created,deadline,finished FROM uncompleted.tasks"
	var request2 string = "SELECT id,name,created,deadline,finished FROM main.tasks"
	switch true {
	case descriptor == 0:
		_ = WriteSlc(db, request0)
	case descriptor == 1:
		_ = WriteSlc(db, request1)
	case descriptor == 2:
		_ = WriteSlc(db, request2)
	}

	return nil
}

// запись в слайс результата обращения
func WriteSlc(db *sql.DB, request string) error {
	var tasks []items.Task
	tasks, err := UploadTable(db, request)
	if err != nil {
		fmt.Println(err)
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
		fmt.Println(err)
	}
	//Закрываем соединение. Нужно обязательно закрывать иначе когда нужно будет обратиться к БД и соединение не будет закрыто, будет ошибка доступа.
	defer rows.Close()

	//Массив задачь - для загрузки туда стека задачь из таблицы
	var tasks []items.Task

	//rows.Next() - выгружает данные из таблицы построчно.
	for rows.Next() {
		//чтоб было куда класть элементы таблицы
		var t items.Task
		//записать из строки в поля экземпляра t
		err := rows.Scan(&t.ID, &t.Name, &t.Created, &t.Deadline, &t.Finished)
		if err != nil {
			fmt.Println(err)
		}
		//сохранить строку в срез
		tasks = append(tasks, t)
	}

	//не знаю нахуя вообще это нужно потому что ошибки я вообще не логирую и не собираю но пусть будет
	if err = rows.Err(); err != nil {
		fmt.Println(err)
	}

	return tasks, nil
}
