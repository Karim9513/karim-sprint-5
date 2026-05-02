package personaldata

import "fmt"

// Personal — структура с персональными данными пользователя.
type Personal struct {
	Name   string
	Weight float64
	Height float64
}

// Print выводит персональные данные в формате, который ожидают тесты.
func (p Personal) Print() {
	fmt.Printf("Имя: %s\nВес: %.2f\nРост: %.2f\n", p.Name, p.Weight, p.Height)
}
