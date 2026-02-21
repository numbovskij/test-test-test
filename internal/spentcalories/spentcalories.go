// internal/spentcalories/spentcalories.go
package spentcalories

import (
	"fmt"
	"strconv"
	"strings"
	"time"
)

// Основные константы, необходимые для расчетов.
const (
	// Средняя длина шага в метрах.
	// В текущей реализации напрямую не используется,
	// но может быть применена как фиксированная длина шага.
	lenStep = 0.65

	// Количество метров в одном километре.
	// Используется для перевода расстояния в км.
	mInKm = 1000

	// Количество минут в часе.
	// Используется при расчёте калорий.
	minInH = 60

	// Коэффициент для расчета длины шага на основе роста.
	// Формула: длина шага = рост * коэффициент.
	stepLengthCoefficient = 0.45

	// Коэффициент для расчета калорий при ходьбе.
	// Ходьба сжигает меньше калорий, чем бег.
	walkingCaloriesCoefficient = 0.5
)

// parseTraining отвечает за разбор строки тренировки.
//
// Ожидаемый формат:
// "<шаги>,<тип>,<продолжительность>"
// Пример: "3456,Бег,1h00m"
//
// Возвращает:
// - количество шагов
// - тип тренировки ("Бег" или "Ходьба")
// - длительность
// - ошибку при некорректных данных
func parseTraining(data string) (int, string, time.Duration, error) {

	// Делим строку по запятой.
	parts := strings.Split(data, ",")

	// Должно быть ровно 3 части.
	if len(parts) != 3 {
		return 0, "", 0, fmt.Errorf("некорректный формат данных")
	}

	stepsPart := parts[0]
	typePart := parts[1]
	durPart := parts[2]

	// Пустые поля считаются ошибкой.
	if stepsPart == "" || typePart == "" || durPart == "" {
		return 0, "", 0, fmt.Errorf("некорректный формат данных")
	}

	// По требованиям тестов:
	// пробелы в начале/конце — это ошибка.
	if stepsPart != strings.TrimSpace(stepsPart) {
		return 0, "", 0, fmt.Errorf("некорректное количество шагов")
	}
	if typePart != strings.TrimSpace(typePart) {
		return 0, "", 0, fmt.Errorf("некорректный формат данных")
	}
	if durPart != strings.TrimSpace(durPart) {
		return 0, "", 0, fmt.Errorf("некорректная продолжительность")
	}

	// Преобразуем шаги в int.
	steps, err := strconv.Atoi(stepsPart)
	if err != nil || steps <= 0 {
		return 0, "", 0, fmt.Errorf("некорректное количество шагов")
	}

	// Парсим продолжительность (например, "1h30m").
	dur, err := time.ParseDuration(durPart)
	if err != nil || dur <= 0 {
		return 0, "", 0, fmt.Errorf("некорректная продолжительность")
	}

	// Тип тренировки может быть только "Бег" или "Ходьба".
	if typePart != "Бег" && typePart != "Ходьба" {
		return 0, "", 0, fmt.Errorf("неизвестный тип тренировки")
	}

	return steps, typePart, dur, nil
}

// distance рассчитывает дистанцию в километрах.
//
// Формула:
// длина шага = рост * stepLengthCoefficient
// дистанция = шаги * длина шага / 1000
func distance(steps int, height float64) float64 {

	// Некорректные данные — возвращаем 0.
	if steps <= 0 || height <= 0 {
		return 0
	}

	step := height * stepLengthCoefficient
	return float64(steps) * step / mInKm
}

// meanSpeed рассчитывает среднюю скорость в км/ч.
//
// Формула:
// скорость = дистанция / время(в часах)
func meanSpeed(steps int, height float64, duration time.Duration) float64 {

	// Если данные некорректны — скорость 0.
	if steps <= 0 || height <= 0 || duration <= 0 {
		return 0
	}

	distKm := distance(steps, height)

	h := duration.Hours()
	if h <= 0 {
		return 0
	}

	return distKm / h
}

// TrainingInfo — основной публичный метод пакета.
//
// Он:
// 1. Парсит строку тренировки
// 2. Проверяет корректность параметров пользователя
// 3. Считает дистанцию
// 4. Считает среднюю скорость
// 5. Считает калории (в зависимости от типа)
// 6. Возвращает отформатированный отчёт
func TrainingInfo(data string, weight, height float64) (string, error) {

	steps, typ, dur, err := parseTraining(data)
	if err != nil {
		return "", err
	}

	if weight <= 0 || height <= 0 {
		return "", fmt.Errorf("некорректные параметры пользователя")
	}

	distKm := distance(steps, height)
	speed := meanSpeed(steps, height, dur)

	var calories float64

	// В зависимости от типа выбирается формула расчёта калорий.
	switch typ {
	case "Бег":
		calories, err = RunningSpentCalories(steps, weight, height, dur)
	case "Ходьба":
		calories, err = WalkingSpentCalories(steps, weight, height, dur)
	default:
		return "", fmt.Errorf("неизвестный тип тренировки")
	}

	if err != nil {
		return "", err
	}

	// Возвращаем строго заданный формат строки.
	return fmt.Sprintf(
		"Тип тренировки: %s\nДлительность: %.2f ч.\nДистанция: %.2f км.\nСкорость: %.2f км/ч\nСожгли калорий: %.2f\n",
		typ, dur.Hours(), distKm, speed, calories,
	), nil
}

// RunningSpentCalories рассчитывает калории для бега.
//
// Формула:
// ккал = вес * скорость * время(мин) / 60
func RunningSpentCalories(steps int, weight, height float64, duration time.Duration) (float64, error) {

	if steps <= 0 || weight <= 0 || height <= 0 || duration <= 0 {
		return 0, fmt.Errorf("некорректные данные")
	}

	speed := meanSpeed(steps, height, duration) // км/ч
	minutes := duration.Minutes()

	if minutes <= 0 {
		return 0, fmt.Errorf("некорректная продолжительность")
	}

	return weight * speed * minutes / minInH, nil
}

// WalkingSpentCalories рассчитывает калории для ходьбы.
//
// Формула такая же, как для бега,
// но умножается на понижающий коэффициент (0.5).
func WalkingSpentCalories(steps int, weight, height float64, duration time.Duration) (float64, error) {

	if steps <= 0 || weight <= 0 || height <= 0 || duration <= 0 {
		return 0, fmt.Errorf("некорректные данные")
	}

	speed := meanSpeed(steps, height, duration)
	minutes := duration.Minutes()

	if minutes <= 0 {
		return 0, fmt.Errorf("некорректная продолжительность")
	}

	return weight * speed * minutes / minInH * walkingCaloriesCoefficient, nil
}
