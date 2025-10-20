package personaldata

import "fmt"

type Personal struct {
	// TODO: добавить поля
	Name   string
	Weight float64
	Height float64
}

func (p Personal) Print() {
	// TODO: реализовать функцию
	/* fmt.Println(
	"Имя: ", p.Name,
	"\nВес: ", p.Weight,
	"\nРост: ", p.Height) */
	fmt.Printf(
		`Имя: %v
Вес: %.2f кг.
Рост: %.2f м.
`, p.Name, p.Weight, p.Height)
}
