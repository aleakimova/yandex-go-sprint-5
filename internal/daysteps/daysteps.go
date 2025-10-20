package daysteps

import (
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/Yandex-Practicum/tracker/internal/personaldata"
	"github.com/Yandex-Practicum/tracker/internal/spentenergy"
)

type DaySteps struct {
	// TODO: добавить поля
	Steps    int
	Duration time.Duration
	personaldata.Personal
}

func (ds *DaySteps) Parse(datastring string) (err error) {
	// TODO: реализовать функцию
	parts := strings.Split(datastring, ",")
	if len(parts) != 2 {
		return fmt.Errorf("wrong input data format: %s", datastring)
	}

	steps, err := strconv.Atoi(parts[0])
	if err != nil {
		return fmt.Errorf("steps string to int parse error: %v", err)
	}
	if steps <= 0 {
		return fmt.Errorf("number of steps should be above zero")
	}
	ds.Steps += steps

	duration, err := time.ParseDuration(parts[1])
	if err != nil {
		return fmt.Errorf("duration parse error: %v", err)
	}
	if duration <= time.Duration(0) {
		return fmt.Errorf("duration should be > 0: %v", err)
	}
	ds.Duration += duration

	return nil
}

func (ds DaySteps) ActionInfo() (string, error) {
	// TODO: реализовать функцию

	dayCal, err := spentenergy.WalkingSpentCalories(ds.Steps, ds.Weight, ds.Height, ds.Duration)
	if err != nil {
		return "", fmt.Errorf("Walking spent calories calculation error")
	}
	dayDist := spentenergy.Distance(ds.Steps, ds.Height)

	/* 	output := fmt.Sprintf(
	"Количество шагов: ", ds.Steps, ".",
	"\nДистанция составила ", dayDist, "км.",
	"\nВы сожгли ", dayCal, "ккал.") */

	output := fmt.Sprintf(
		`Количество шагов: %v.
Дистанция составила %.2f км.
Вы сожгли %.2f ккал.
`, ds.Steps, dayDist, dayCal)

	return output, nil
}
