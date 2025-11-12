package create

import (
	"bufio"
	"database/sql"
	"fmt"
	"os"
	"strings"
	"tasktracker/internal/items"
	"time"
)

// ФУНКЦИЯ СОЗДАНИЯ НОВОЙ ЗАДАЧИ - значит создать экземпляр класса Task
// необходимо получить от пользователя:
// name, deadline
// поля: id, created - заполняются в БД и должны быть нулевыми.
// поле finished остается нулевым до тех пор пока задача не будет исполнена,
// в противном случае поле finished будет нулевым
func NewTask(db *sql.DB) error {

	var err error

	//Нейминг задачи от пользователя
	var name string
	var reader *bufio.Reader = bufio.NewReader(os.Stdin)

	//Цикл для повторного ввода названия задачи в случае некорректного ввода
	for {
		fmt.Println("ВВЕДИТЕ НАЗВАНИЕ ЗАДАЧИ:")
		name, _ = reader.ReadString('\n')
		name = strings.TrimSpace(name)

		if name == "" {
			fmt.Println("ERROR: НАЗВАНИЕ ЗАДАЧИ НЕ МОЖЕТ БЫТЬ ПУСТЫМ. ПОВТОРИТЕ ПОПЫТКУ.")
			continue
		}
		break
	}

	//Задаю шаблон для time.Parse - это нужно для того чтобы пакет понимал дату. Дата взята из документации как стандарт, по ней функция определяет где месяц где день где год и тд.
	const shortFormat string = "02.01.2006 15:04"
	//Временная переменная для даты, поскольку deadline time.Time принимает уже готовый формат времени.
	var deadlineInput string
	//Переменная даты и времени новой задачи.
	var deadline time.Time

	//Цикл для повторного ввода названия задачи в случае некорректного ввода
	for {
		//Реализация пользовательского ввода с заданым разделителем. Scan - не подходит, он образает строку до первого пробела.
		fmt.Println("ВВЕДИТЕ ДАТУ ИСПОЛНЕНИЯ В ФОРМАТЕ ДД.ММ.ГГГГ ЧЧ:ММ")

		//Запрос и ожидание пользовательских данных из потока вывода
		deadlineInput, _ = reader.ReadString('\n')

		//После работы bufio в строке остается мусор в виде /n и прочего, это необходимо убрать с помощью TrimSpace - удаление пробелов в конце строки.
		deadlineInput = strings.TrimSpace(deadlineInput)

		//Парсинг полученной строки в тип Time. Такой тип нужен для стабильной работы с базой данных.
		deadline, err = time.Parse(shortFormat, deadlineInput)

		now := time.Now()
		if deadlineInput == "" || err != nil || deadline.Before(now) {
			switch true {
			case err != nil:
				fmt.Println("INPUT ERROR | time.Parse:", err)
			case deadlineInput == "":
				fmt.Println("INPUT ERROR | time.Parse: The task deadline cannot be empty. Please try again.")
			case deadlineInput < now.String():
				fmt.Println("INPUT ERROR | time.Parse: The deadline date cannot be earlier than the current date. Please try again.")
			}
			continue
		}
		break
	}

	//Объявление и инициализация экземпляра структуры
	task := items.Task{
		Name:     name,
		Deadline: deadline,
	}

	query := "INSERT INTO main.tasks (name, deadline) VALUES ($1, $2)"
	_, err = db.Exec(query, task.Name, task.Deadline)
	if err != nil {
		return err
	}

	fmt.Println("Задача добавлена в БД.")
	return nil
}
