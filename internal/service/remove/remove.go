package remove

import (
	"database/sql"
	"fmt"
	showtask "tasktracker/internal/service/show"
)

func DeleteTask(db *sql.DB, descriptor int) {
	fmt.Println("ВАШИ ТЕКУЩИЕ ЗАДАЧИ:")
	showtask.ShowTasks(db, descriptor)

	var taskChoice int
	fmt.Println("ВВЕДИТЕ НОМЕР ЗАДАЧИ КОТОРУЮ ХОТИТЕ УДАЛИТЬ:")
	fmt.Print("->")
	fmt.Scan(&taskChoice)

	_, err := db.Exec("DELETE FROM main.tasks WHERE id = $1", taskChoice)
	if err != nil {
		fmt.Println(err)
	}
	fmt.Println("УСПЕШНО!")
}
