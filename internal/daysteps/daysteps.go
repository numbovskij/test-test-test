// internal/daysteps/daysteps.go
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
	// Длина одного шага в метрах.
	// Используется для расчёта дистанции в дневной активности.
	stepLength = 0.65

	// Количество метров в одном километре.
	// Нужна для перевода метров в километры.
	mInKm = 1000
)

// parsePackage отвечает за разбор строки дневной активности.
//
// Ожидаемый формат:
// "<шаги>,<продолжительность>"
// Пример: "6000,1h00m"
//
// Возвращает:
// - количество шагов (int)
// - длительность (time.Duration)
// - ошибку, если данные некорректны
func parsePackage(data string) (int, time.Duration, error) {

	// Разделяем строку по запятой.
	parts := strings.Split(data, ",")

	// Должно быть ровно 2 части: шаги и продолжительность.
	if len(parts) != 2 {
		return 0, 0, fmt.Errorf("некорректный формат данных")
	}

	stepsPart := parts[0]
	durPart := parts[1]

	// Пустые значения — ошибка.
	if stepsPart == "" || durPart == "" {
		return 0, 0, fmt.Errorf("некорректный формат данных")
	}

	// По требованиям тестов:
	// если есть пробелы в начале или конце — это считается ошибкой.
	if stepsPart != strings.TrimSpace(stepsPart) {
		return 0, 0, fmt.Errorf("некорректное количество шагов")
	}
	if durPart != strings.TrimSpace(durPart) {
		return 0, 0, fmt.Errorf("некорректная продолжительность")
	}

	// Преобразуем шаги в int.
	steps, err := strconv.Atoi(stepsPart)

	// Шаги должны быть числом > 0.
	if err != nil || steps <= 0 {
		return 0, 0, fmt.Errorf("некорректное количество шагов")
	}

	// Парсим продолжительность (например, "1h30m").
	dur, err := time.ParseDuration(durPart)

	// Продолжительность должна быть > 0.
	if err != nil || dur <= 0 {
		return 0, 0, fmt.Errorf("некорректная продолжительность")
	}

	return steps, dur, nil
}

// DayActionInfo — основной метод для обработки
// одной записи дневной активности.
//
// На вход принимает:
// - строку формата "<шаги>,<продолжительность>"
// - вес пользователя
// - рост пользователя
//
// Возвращает:
// - отформатированную строку с результатами
// - либо пустую строку при ошибке
func DayActionInfo(data string, weight, height float64) string {

	// Парсим входную строку.
	steps, dur, err := parsePackage(data)

	// Если данные некорректны —
	// логируем ошибку и возвращаем пустую строку.
	if err != nil {
		log.Printf("ошибка данных дневной активности: %v", err)
		return ""
	}

	// Расчёт дистанции:
	// шаги * длина шага / 1000 → километры.
	distKm := float64(steps) * stepLength / mInKm

	// Для расчёта калорий используем логику из пакета spentcalories.
	// В дневной активности всегда используется формула ходьбы.
	calories, err := spentcalories.WalkingSpentCalories(steps, weight, height, dur)

	// Если произошла ошибка при расчёте калорий —
	// логируем её и возвращаем пустую строку.
	if err != nil {
		log.Printf("ошибка расчёта калорий дневной активности: %v", err)
		return ""
	}

	// Формируем итоговую строку в строго заданном формате.
	return fmt.Sprintf(
		"Количество шагов: %d.\nДистанция составила %.2f км.\nВы сожгли %.2f ккал.\n",
		steps, distKm, calories,
	)
}
