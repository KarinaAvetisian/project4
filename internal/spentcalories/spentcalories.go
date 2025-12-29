package spentcalories

import (
	"fmt"
	"log"
	"strconv"
	"time"
)

// Основные константы, необходимые для расчетов.
const (
	mInKm                      = 1000 // количество метров в километре.
	minInH                     = 60   // количество минут в часе.
	stepLengthCoefficient      = 0.45 // коэффициент для расчета длины шага на основе роста.
	walkingCaloriesCoefficient = 0.5  // коэффициент для расчета калорий при ходьбе
)

func parseTraining(data string) (int, string, time.Duration, error) {
	// TODO: реализовать функцию

	var parts []string // слайс, куда будут складываться найденные части строки
	begin := 0         // Индекс начала слова
	for i := 0; i < len(data); i++ {
		if data[i] == ',' {
			parts = append(parts, data[begin:i])
			begin = i + 1
		}
	}
	// Добавляем последний элемент после последней запятой
	parts = append(parts, data[begin:])

	//Проверка количества элементов
	if len(parts) != 3 {
		return 0, "", 0, fmt.Errorf("Не найдено 3 элемента в строке данных")
	}
	//Преобразуем первый элемент(шаги) в тип int
	steps, err := strconv.Atoi(parts[0])
	if err != nil {
		return 0, "", 0, fmt.Errorf("Ошибка преобразования шагов: %w", err)
	}
	if steps <= 0 {
		return 0, "", 0, fmt.Errorf("шаги должны быть положительным числом")
	}
	//Преобразуем третий элемент(продолжительность)
	duration, err := time.ParseDuration(parts[2])
	if err != nil {
		return 0, "", 0, fmt.Errorf("Ошибка преобразования продолжительности: %w", err)
	}
	if duration <= 0 {
		return 0, "", 0, fmt.Errorf("длительность должна быть положительной")
	}
	activityType := parts[1]

	return steps, activityType, duration, nil
}

func distance(steps int, height float64) float64 {
	// TODO: реализовать функцию

	//Расчет длины шага
	stepLength := stepLengthCoefficient * height

	//Расчет дистанции в метрах
	distanceMeters := float64(steps) * stepLength
	//Расчет длины в килоетрах
	distanceKilometers := distanceMeters / float64(mInKm)
	return distanceKilometers
}

func meanSpeed(steps int, height float64, duration time.Duration) float64 {
	// TODO: реализовать функцию
	if duration <= 0 {
		return 0
	}
	// Вычисляем дистанцию с помощью функции
	distanc := distance(steps, height)

	// Вычисляем cреднюю скорость
	averageSpeed := distanc / duration.Hours()
	return averageSpeed
}

func TrainingInfo(data string, weight, height float64) (string, error) {
	// TODO: реализовать функцию

	// Парсинг входящей строкт
	steps, activity, duration, err := parseTraining(data)

	// Логируем ошибку согласно алгоритму
	if err != nil {
		log.Println(err)
		return "", err
	}

	var distanc, speedMidle, calories float64
	var caloriesErr error

	// Опредляем тип тренировки и делаем расчет дистанции, скорости и калорий
	switch activity {
	case "Бег":
		distanc = distance(steps, height)
		speedMidle = meanSpeed(steps, height, duration)
		calories, caloriesErr = RunningSpentCalories(steps, weight, height, duration)
	case "Ходьба":
		distanc = distance(steps, height)
		speedMidle = meanSpeed(steps, height, duration)
		calories, caloriesErr = WalkingSpentCalories(steps, weight, height, duration)
	default:
		return "", fmt.Errorf("неизвестный тип тренировки")

	}
	if caloriesErr != nil {
		log.Println(caloriesErr)
		return "", caloriesErr
	}
	result := fmt.Sprintf("Тип тренировки: %s\n"+
		"Длительность: %.2f ч.\n"+
		"Дистанция: %.2f км.\n"+
		"Скорость: %.2f км/ч\n"+
		"Сожгли калорий: %.2f\n",
		activity,
		duration.Hours(),
		distanc,
		speedMidle,
		calories,
	)

	return result, nil
}

func RunningSpentCalories(steps int, weight, height float64, duration time.Duration) (float64, error) {
	// TODO: реализовать функцию

	if steps <= 0 || weight <= 0 || height <= 0 || duration <= 0 {
		return 0, fmt.Errorf("некорректные параметры")
	}
	mediumSpeed := meanSpeed(steps, height, duration)

	//вычисляем количество калорий
	durationMinutes := duration.Minutes()
	calories := (weight * mediumSpeed * durationMinutes) / float64(minInH)

	return calories, nil
}

func WalkingSpentCalories(steps int, weight, height float64, duration time.Duration) (float64, error) {
	calories, err := RunningSpentCalories(steps, weight, height, duration)
	if err != nil {
		return 0, err
	}
	//вычисляем количество калорий
	mediumSpeed := meanSpeed(steps, height, duration)
	durationMinutes := duration.Minutes()
	calories = (weight * mediumSpeed * durationMinutes) / float64(minInH)
	finalCalories := calories * walkingCaloriesCoefficient

	return finalCalories, nil
}
