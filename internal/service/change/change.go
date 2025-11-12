package change

import (
	"database/sql"
	"fmt"
	showtask "tasktracker/internal/service/show"
)

func ChangeTask(db *sql.DB, descriptor int) {
	fmt.Println("ВАШИ ТЕКУЩИЕ ЗАДАЧИ:")
	showtask.ShowTasks(db, descriptor)
	fmt.Println("->")

	var taskChoice int
	fmt.Println("ВЫБЕРИТЕ ЗАДАЧУ ИЗ СПИСКА ПО НОМЕРУ:")
	fmt.Println("->")
	fmt.Scan(&taskChoice)

	var operationChoice int
	fmt.Println("ЧТО ВЫ ХОТИТЕ ИЗМЕНИТЬ:")
	fmt.Println("1. НАЗВАНИЕ")
	fmt.Println("2. ДАТА ИСПОЛНЕНИЯ")
	fmt.Println("->")
	fmt.Scan(&operationChoice)

	var changes string
	fmt.Println("ВВЕДИТЕ ИЗМЕНЕНИЯ:")
	fmt.Println("->")
	fmt.Scan(&changes)

	var request string
	var result sql.Result
	var err error
	switch operationChoice {
	case 1: //изменение названия
		request = "UPDATE main.tasks SET name = $1 WHERE ID = $2"
		err = Change(request, db, changes, taskChoice)
		if err != nil {
			fmt.Println(err)
		}
		fmt.Println("УСПЕШНО:", result)
	case 2: //изменение дедлайна
		request = "UPDATE main.tasks SET deadline = $1 WHERE ID = $2"
		err = Change(request, db, changes, taskChoice)
		if err != nil {
			fmt.Println(err)
		}
		fmt.Println("УСПЕШНО!")
	}
}

func Change(request string, db *sql.DB, changes string, taskChoice int) error {

	_, err := db.Exec(request, changes, taskChoice)
	if err != nil {
		return err
	}
	return nil
}
