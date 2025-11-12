package main

import (
	"fmt"
	"tasktracker/internal/connect"
	"tasktracker/internal/service/change"
	"tasktracker/internal/service/create"
	"tasktracker/internal/service/remove"
	showtask "tasktracker/internal/service/show"
)

func main() {
	//Подключение к БД
	db, err := connect.ConnectDB()
	if err != nil {
		fmt.Println(err)
	} else {
		fmt.Println("УСТАНОВЛЕНА СВЯЗЬ С БАЗОЙ ДАННЫХ")
	}
	//Отключение от БД
	defer func() {
		db.Close()
		fmt.Println("СВЯЗЬ С БАЗОЙ ДАННЫХ РАЗОРВАНА")
	}()

	//Создание новой таски - ТЕСТ
	err = create.NewTask(db)
	if err != nil {
		fmt.Println(err)
	}

	//Выгрузкка задач из БД- ТЕСТ
	err = showtask.ShowTasks(db, 0)
	if err != nil {
		fmt.Println(err)
	}
	err = showtask.ShowTasks(db, 1)
	if err != nil {
		fmt.Println(err)
	}
	err = showtask.ShowTasks(db, 2)
	if err != nil {
		fmt.Println(err)
	}
	//Изменение задач - ТЕСТ
	change.ChangeTask(db, 2)

	//Удаление задач - ТЕСТ
	remove.DeleteTask(db, 2)
}

//ТРАБЛЫ
//Продумать сценарии пустого ввода.
//Подробнее изучить ошибки где стоит сразу выводить, а когда сохранять в массив ошибок и отправлять в мейн.
//Покрыть функцию тестами и вообще изучить как изобретать маршруты тестирования.
