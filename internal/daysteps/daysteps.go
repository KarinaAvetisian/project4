package daysteps

import (
	"fmt"
	"log"
	"strconv"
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
	commaIndex := -1
	// Поиск индекса запятой в заданной строке
	for i := 0; i < len(data); i++ {
		if data[i] == ',' {
			commaIndex = i
			break
		}
	}
	// Проверяем, найдела ли запятая в строке
	if commaIndex == -1 {
		log.Println("неверный формат")
		return 0, 0, fmt.Errorf("неверный формат")
	}

	stepsStr := data[:commaIndex]
	durationStr := data[commaIndex+1:]

	// Преобразуем шаги в тип int
	steps, err := strconv.Atoi(stepsStr)
	if err != nil {
		log.Printf("ошибка преобразования шагов: %v", err)
		return 0, 0, fmt.Errorf("ошибка преобразования шагов")
	}
	if steps <= 0 {
		log.Printf("количество шагов должно быть положительным: %d", steps)
		return 0, 0, fmt.Errorf("количество шагов должно быть положительным")
	}

	// Преобразование продолжительности
	duration, err := time.ParseDuration(durationStr)
	if err != nil {
		log.Printf("ошибка преобразования длительности: %v", err)
		return 0, 0, fmt.Errorf("ошибка преобразования длительности")
	}

	if duration <= 0 {
		log.Printf("продолжительность должна быть больше нуля: %v", duration)
		return 0, 0, fmt.Errorf("продолжительность должна быть больше нуля")
	}

	return steps, duration, nil
}

func DayActionInfo(data string, weight, height float64) string {
	//
	steps, duration, err := parsePackage(data)
	if err != nil {
		fmt.Println(err)
		return ""
	}

	// Проверка, что количество шагов больше нуля
	if steps <= 0 {
		fmt.Println(err)
		return ""
	}

	// Вычисляем дистанцию в метрах
	distanceMeter := float64(steps) * stepLength

	// Вычисляем дистанцию в километраы
	distanceKilometer := distanceMeter / float64(mInKm)

	// Вычисляем количество затраченных калорий
	calories, err := spentcalories.WalkingSpentCalories(steps, weight, height, duration)
	if err != nil {
		fmt.Println(err)
		return ""
	}

	return fmt.Sprintf("Количество шагов: %d.\nДистанция составила %.2f км.\nВы сожгли %.2f ккал.\n",
		steps, distanceKilometer, calories)
}
