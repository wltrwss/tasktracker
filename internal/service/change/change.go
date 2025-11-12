package change

import (
	"database/sql"
	"fmt"
	showtask "tasktracker/internal/service/show"
)

func ChangeTask(db *sql.DB, descriptor int) error {
	fmt.Println("ВАШИ ТЕКУЩИЕ ЗАДАЧИ:")
	showtask.ShowTasks(db, descriptor)

	var taskChoice int
	fmt.Println("ВЫБЕРИТЕ ЗАДАЧУ ИЗ СПИСКА ПО НОМЕРУ:")
	fmt.Println("->")
	fmt.Scan(&taskChoice)

	var operationChoice int //ОТСЛЕЖИВАНИЯ ПОЛЬЗОВАТЕЛЬСКОГО ВВОДА НЕТ!!!
	fmt.Println("ЧТО ВЫ ХОТИТЕ ИЗМЕНИТЬ:")
	fmt.Println("")
	fmt.Println("1. НАЗВАНИЕ")
	fmt.Println("2. ДАТА ИСПОЛНЕНИЯ")
	fmt.Println("->")
	fmt.Scan(&operationChoice)

	var changes string //ОТСЛЕЖИВАНИЯ ПОЛЬЗОВАТЕЛЬСКОГО ВВОДА НЕТ!!!
	fmt.Println("ВВЕДИТЕ ИЗМЕНЕНИЯ:")
	fmt.Println("->")
	fmt.Scan(&changes)

	var request string
	switch operationChoice {
	case 1: //изменение названия
		request = "UPDATE main.tasks SET name = $1 WHERE ID = $2"
	case 2: //изменение дедлайна
		request = "UPDATE main.tasks SET deadline = $1 WHERE ID = $2"
	default:
		return fmt.Errorf("ChangeTask - неизвестная операция:%d ", operationChoice)
	}

	if err := Change(request, db, changes, taskChoice); err != nil {
		return fmt.Errorf("Change - не удалось изменить задачу (операция %d): %w", operationChoice, err)
	}

	fmt.Println("Задача успешно завершена!")
	return nil
}

func Change(request string, db *sql.DB, changes string, taskChoice int) error {

	_, err := db.Exec(request, changes, taskChoice)
	if err != nil {
		return fmt.Errorf("db.Exec прервана:%w ", err)
	}

	return nil
}
