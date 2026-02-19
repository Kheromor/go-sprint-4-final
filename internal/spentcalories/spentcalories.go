package spentcalories

import (
	"errors"
	"fmt"
	"log"
	"strconv"
	"strings"
	"time"
)

// Основные константы, необходимые для расчетов.
const (
	lenStep                    = 0.65 // средняя длина шага.
	mInKm                      = 1000 // количество метров в километре.
	minInH                     = 60   // количество минут в часе.
	stepLengthCoefficient      = 0.45 // коэффициент для расчета длины шага на основе роста.
	walkingCaloriesCoefficient = 0.5  // коэффициент для расчета калорий при ходьбе
)

func parseTraining(data string) (int, string, time.Duration, error) {
	// 1) Разделить строку на слайс строк
	parts := strings.Split(data, ",")

	// 2) Проверить, чтобы длина слайса была равна 3
	if len(parts) != 3 {
		return 0, "", 0, fmt.Errorf("неверный формат данных: ожидаемые 3 части, получено %d", len(parts))
	}

	// 3) Преобразовать первый элемент слайса в тип int
	steps, err := strconv.Atoi(parts[0])
	if err != nil {
		return 0, "", 0, fmt.Errorf("не удалось разобрать шаги: %w", err)
	}
	if steps <= 0 {
		return 0, "", 0, fmt.Errorf("количество шагов должно быть больше 0, получено %d", steps)
	}

	// Вид активности - второй элемент
	activity := parts[1]

	// 4) Преобразовать третий элемент слайса в time.Duration
	duration, err := time.ParseDuration(parts[2])
	if err != nil {
		return 0, "", 0, fmt.Errorf("не удалось проанализировать длительность: %w", err)
	}
	if duration <= 0 {
		return 0, "", 0, fmt.Errorf("длительность должна быть больше 0, получено %v", duration)
	}

	// 5) Вернуть результаты
	return steps, activity, duration, nil
}

func distance(steps int, height float64) float64 {
	// 1) Рассчитать длину шага: рост * коэффициент длины шага
	stepLen := height * stepLengthCoefficient

	// 2) Дистанция в метрах = количество шагов * длина шага
	distanceM := float64(steps) * stepLen

	// 3) Перевести в километры (разделить на количество метров в километре)
	return distanceM / mInKm
}

func meanSpeed(steps int, height float64, duration time.Duration) float64 {
	// 1) Проверить, что продолжительность больше 0
	if duration <= 0 {
		return 0
	}

	// 2) Вычислить дистанцию с помощью distance()
	dist := distance(steps, height)

	// 3) Вычислить и вернуть среднюю скорость
	// Перевести продолжительность в часы
	durationHours := duration.Hours()

	if durationHours <= 0 {
		return 0
	}

	return dist / durationHours
}

func TrainingInfo(data string, weight, height float64) (string, error) {
	// 1) Получить значения из строки данных с помощью функции parseTraining()
	steps, activity, duration, err := parseTraining(data)
	if err != nil {
		// Обработать ошибку и вывести её в лог
		log.Println(err)
		return "", err
	}

	// 2) Проверить, какой вид тренировки был передан
	var calories float64
	var dist float64
	var speed float64

	switch activity {
	case "Бег", "бег":
		dist = distance(steps, height)
		speed = meanSpeed(steps, height, duration)
		calories, err = RunningSpentCalories(steps, weight, height, duration)
		if err != nil {
			return "", err
		}

	case "Ходьба", "ходьба":
		dist = distance(steps, height)
		speed = meanSpeed(steps, height, duration)
		calories, err = WalkingSpentCalories(steps, weight, height, duration)
		if err != nil {
			return "", err
		}

	default:
		// 4) Неизвестный тип тренировки
		return "", fmt.Errorf("неизвестный тип тренировки: %s", activity)
	}

	// 3) Сформировать и вернуть строку
	durationHours := duration.Hours()

	result := fmt.Sprintf("Тип тренировки: %s\n"+
		"Длительность: %.2f ч.\n"+
		"Дистанция: %.2f км.\n"+
		"Скорость: %.2f км/ч\n"+
		"Сожгли калорий: %.2f\n",
		activity, durationHours, dist, speed, calories)

	return result, nil
}

func RunningSpentCalories(steps int, weight, height float64, duration time.Duration) (float64, error) {
	// 1) Проверить входные параметры на корректность
	if steps <= 0 {
		return 0, errors.New("количество шагов должно быть больше 0")
	}
	if weight <= 0 {
		return 0, errors.New("вес должен быть больше 0")
	}
	if height <= 0 {
		return 0, errors.New("высота должна быть больше 0")
	}
	if duration <= 0 {
		return 0, errors.New("продолжительность должна быть больше 0")
	}

	// 2) Рассчитать среднюю скорость с помощью meanSpeed()
	speed := meanSpeed(steps, height, duration)

	// 3) Рассчитать количество калорий
	durationMinutes := duration.Minutes()

	calories := (weight * speed * durationMinutes) / minInH

	return calories, nil
}

func WalkingSpentCalories(steps int, weight, height float64, duration time.Duration) (float64, error) {
	// 1) Проверить входные параметры на корректность
	if steps <= 0 {
		return 0, errors.New("количество шагов должно быть больше 0")
	}
	if weight <= 0 {
		return 0, errors.New("вес должен быть больше 0")
	}
	if height <= 0 {
		return 0, errors.New("высота должна быть больше 0")
	}
	if duration <= 0 {
		return 0, errors.New("продолжительность должна быть больше 0")
	}

	// 2) Рассчитать среднюю скорость с помощью meanSpeed()
	speed := meanSpeed(steps, height, duration)

	// 3) Рассчитать количество калорий
	durationMinutes := duration.Minutes()

	baseCalories := (weight * speed * durationMinutes) / minInH

	// 4) Умножить на корректирующий коэффициент
	calories := baseCalories * walkingCaloriesCoefficient

	return calories, nil
}
