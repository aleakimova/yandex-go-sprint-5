package actioninfo

import (
	"fmt"
	"log"
)

type DataParser interface {
	// TODO: добавить методы
	Parse(string) (err error)
	ActionInfo() (string, error)
}

func Info(dataset []string, dp DataParser) {
	// TODO: реализовать функцию
	for _, data := range dataset {
		err := dp.Parse(data)
		if err != nil {
			log.Printf("Parsing error: %s", err)
			continue
		}

		info, err := dp.ActionInfo()
		if err != nil {
			log.Printf("Action info call error: %s", err)
		}
		fmt.Println(info)
	}
}
