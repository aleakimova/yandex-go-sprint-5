package trainings

import (
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/Yandex-Practicum/tracker/internal/personaldata"
	"github.com/Yandex-Practicum/tracker/internal/spentenergy"
)

type Training struct {
	// TODO: добавить поля
	Steps        int
	TrainingType string
	Duration     time.Duration
	personaldata.Personal
}

func (t *Training) Parse(datastring string) (err error) {
	// TODO: реализовать функцию
	parts := strings.Split(datastring, ",")
	if len(parts) != 3 {
		return fmt.Errorf("wrong input data format: %s", datastring)
	}
	steps, err := strconv.Atoi(parts[0])
	if err != nil {
		return fmt.Errorf("steps string to int conversion error: %v", err)
	}
	if steps <= 0 {
		return fmt.Errorf("number of steps should be above zero")
	} else {
		t.Steps = steps
	}

	trainingType := parts[1]

	if trainingType == "" {
		return fmt.Errorf("training type must not be empty")
	} else {
		t.TrainingType = trainingType
	}

	duration, err := time.ParseDuration(parts[2])
	if err != nil {
		return fmt.Errorf("duration parse error: %v", err)
	}
	if duration <= time.Duration(0) {
		return fmt.Errorf("duration should be > 0: %v", err)
	} else {
		t.Duration = duration
	}
	return nil
}

func (t Training) ActionInfo() (string, error) {
	// TODO: реализовать функцию
	dist := spentenergy.Distance(t.Steps, t.Height)
	meanSpeed := spentenergy.MeanSpeed(t.Steps, t.Height, t.Duration)
	var spEnergy float64

	if t.TrainingType == "Бег" {
		energy, err := spentenergy.RunningSpentCalories(t.Steps, t.Weight, t.Height, t.Duration)
		spEnergy = energy
		if err != nil {
			return "", fmt.Errorf("Running spent calories calculation error: %s", t.TrainingType)
		}
	} else if t.TrainingType == "Ходьба" {
		energy, err := spentenergy.WalkingSpentCalories(t.Steps, t.Weight, t.Height, t.Duration)
		spEnergy = energy
		if err != nil {
			return "", fmt.Errorf("Walking spent calories calculation error: %s", t.TrainingType)
		}
	} else {
		return "", fmt.Errorf("неизвестный тип тренировки: %s", t.TrainingType)
	}

	/* output := fmt.Sprintf(
	"Тип тренировки: %v", t.TrainingType,
	"\nДлительность: %v ч.", t.Duration,
	"\nДистанция: ", dist,
	"\nСкорость: ", meanSpeed,
	"\nСожгли калорий: ", spEnergy)
	*/
	output := fmt.Sprintf(
		`Тип тренировки: %v
Длительность: %.2f ч.
Дистанция: %.2f км.
Скорость: %.2f км/ч
Сожгли калорий: %.2f
`, t.TrainingType, t.Duration.Hours(), dist, meanSpeed, spEnergy)
	return output, nil

}
