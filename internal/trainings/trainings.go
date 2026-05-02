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
	Steps        int
	TrainingType string
	Duration     time.Duration
	personaldata.Personal
}

func (t *Training) Parse(datastring string) (err error) {
	parts := strings.Split(datastring, ",")
	if len(parts) != 3 {
		return fmt.Errorf("неверный формат данных")
	}

	t.Steps, err = strconv.Atoi(parts[0])
	if err != nil {
		return err
	}

	t.TrainingType = parts[1]

	t.Duration, err = time.ParseDuration(parts[2])
	if err != nil {
		return err
	}

	// Валидация
	if t.Steps <= 0 || t.Duration <= 0 {
		return fmt.Errorf("invalid steps or duration")
	}

	return nil
}

func (t Training) ActionInfo() (string, error) {
	var calories float64
	var err error

	// 1. Считаем дистанцию и скорость
	dist := spentenergy.Distance(t.Steps, t.Height)
	speed := spentenergy.MeanSpeed(t.Steps, t.Height, t.Duration)

	// 2. Считаем калории в зависимости от типа
	switch t.TrainingType {
	case "Бег":
		calories, err = spentenergy.RunningSpentCalories(t.Steps, t.Weight, t.Height, t.Duration)
	case "Ходьба":
		calories, err = spentenergy.WalkingSpentCalories(t.Steps, t.Weight, t.Height, t.Duration)
	default:
		return "", fmt.Errorf("неизвестный тип тренировки")
	}

	if err != nil {
		return "", err
	}

	// 3. Формируем строку СТРОГО по образцу из инструкции
	// Обрати внимание на отсутствие точек в некоторых местах и пробелы
	return fmt.Sprintf("Тип тренировки: %s\nДлительность: %.2f ч.\nДистанция: %.2f км.\nСкорость: %.2f км/ч\nСожгли калорий: %.2f\n",
		t.TrainingType, t.Duration.Hours(), dist, speed, calories), nil
}
