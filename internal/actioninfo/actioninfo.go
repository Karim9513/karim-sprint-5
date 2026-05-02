package actioninfo

import "fmt"

// DataParser — интерфейс, объединяющий методы для парсинга и вывода информации.
type DataParser interface {
	Parse(datastring string) error
	ActionInfo() (string, error)
}

// Info принимает слайс строк и объект, реализующий интерфейс DataParser.
func Info(dataset []string, dp DataParser) {
	for _, data := range dataset {
		// Парсим текущую строку данных
		err := dp.Parse(data)
		if err != nil {
			fmt.Printf("Ошибка при парсинге данных: %v\n", err)
			continue
		}

		// Получаем и выводим итоговую информацию
		info, err := dp.ActionInfo()
		if err != nil {
			fmt.Printf("Ошибка при получении информации: %v\n", err)
			continue
		}

		fmt.Println(info)
	}
}
