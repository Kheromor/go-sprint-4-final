package daysteps

import (
	"fmt"
	"log"
	"strconv"
	"strings"
	"time"

	"github.com/Yandex-Practicum/tracker/internal/spentcalories"
)

const (
	// Длина одного шага в метрах
	stepLength = 0.65
	// Количество метров в одном километре
	mInKm = 1000
)

func parsePackage(data string) (int, time.Duration, error) {
	// 1) Разделить строку на слайс строк
	parts := strings.Split(data, ",")

	// 2) Проверить, чтобы длина слайса была равна 2
	if len(parts) != 2 {
		return 0, 0, fmt.Errorf("некорректный формат данных: ожидается 2 части, получено %d", len(parts))
	}

	if strings.HasPrefix(parts[0], " ") || strings.HasSuffix(parts[0], " ") {
		return 0, 0, fmt.Errorf("некорректный формат данных: пробелы в начале или конце строки")
	}

	// 3) Преобразовать первый элемент слайса (количество шагов) в тип int
	steps, err := strconv.Atoi(parts[0])
	if err != nil {
		return 0, 0, fmt.Errorf("ошибка преобразования количества шагов: %w", err)
	}

	// 4) Проверить: количество шагов должно быть больше 0
	if steps <= 0 {
		return 0, 0, fmt.Errorf("количество шагов должно быть положительным, получено %d", steps)
	}

	// 5) Преобразовать второй элемент слайса в time.Duration
	duration, err := time.ParseDuration(parts[1])
	if err != nil {
		return 0, 0, fmt.Errorf("ошибка парсинга продолжительности: %w", err)
	}

	// Проверить, что продолжительность больше 0
	if duration <= 0 {
		return 0, 0, fmt.Errorf("продолжительность должна быть положительной, получено %v", duration)
	}

	// 6) Вернуть результаты
	return steps, duration, nil
}

func DayActionInfo(data string, weight, height float64) string {
	// 1) Получить данные с помощью parsePackage()
	steps, duration, err := parsePackage(data)
	if err != nil {

		log.Println(err)
		return ""
	}

	// 2) Проверить, чтобы количество шагов было больше 0
	if steps <= 0 {
		log.Printf("количество шагов должно быть положительным, получено %d", steps)
		return ""
	}

	// 3) Вычислить дистанцию в метрах
	distanceM := float64(steps) * stepLength

	// 4) Перевести дистанцию в километры
	distanceKm := distanceM / mInKm

	// 5) Вычислить количество калорий
	calories, err := spentcalories.WalkingSpentCalories(steps, weight, height, duration)
	if err != nil {
		log.Printf("Ошибка расчёта калорий: %v", err)
		return ""
	}

	// 6) Сформировать строку для возврата
	result := fmt.Sprintf("Количество шагов: %d.\nДистанция составила %.2f км.\nВы сожгли %.2f ккал.\n",
		steps, distanceKm, calories)

	return result
}
