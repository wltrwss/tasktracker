package remove

import (
	"database/sql"
	"fmt"
	showtask "tasktracker/internal/service/show"
)

func DeleteTask(db *sql.DB, descriptor int) error {
	fmt.Println("ВАШИ ТЕКУЩИЕ ЗАДАЧИ:")
	showtask.ShowTasks(db, descriptor)

	var taskChoice int //ОТСЛЕЖИВАНИЯ ПОЛЬЗОВАТЕЛЬСКОГО ВВОДА НЕТ!!!
	fmt.Println("ВВЕДИТЕ НОМЕР ЗАДАЧИ КОТОРУЮ ХОТИТЕ УДАЛИТЬ:")
	fmt.Print("->")
	fmt.Scan(&taskChoice)

	if _, err := db.Exec("DELETE FROM main.tasks WHERE id = $1", taskChoice); err != nil {
		return fmt.Errorf("db.Exec прервана:%w ", err)
	}

	fmt.Println("Задача успешно удалена!")
	return nil
}
