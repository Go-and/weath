package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"net/url"
	"os"
)

// Структура для парсинга ответа от OpenWeatherMap
type WeatherResponse struct {
	Name string `json:"name"`
	Main struct {
		Temp     float64 `json:"temp"`
		Humidity int     `json:"humidity"`
	} `json:"main"`
	Weather []struct {
		Description string `json:"description"`
	} `json:"weather"`
	Wind struct {
		Speed float64 `json:"speed"`
	} `json:"wind"`
}

func main() {
	// 1. Проверяем наличие API-ключа
	apiKey := os.Getenv("OPENWEATHER_API_KEY")
	if apiKey == "" {
		log.Fatal("❌ Установите переменную окружения OPENWEATHER_API_KEY")
	}

	// 2. Считываем город из аргументов
	if len(os.Args) < 2 {
		log.Fatal("📝 Использование: go run main.go <город>")
	}
	city := os.Args[1]

	// 3. Формируем URL (кодируем город на случай пробелов и кириллицы)
	encodedCity := url.QueryEscape(city)
	apiURL := fmt.Sprintf(
		"https://api.openweathermap.org/data/2.5/weather?q=%s&appid=%s&units=metric&lang=ru",
		encodedCity, apiKey,
	)

	// 4. Выполняем HTTP-запрос
	resp, err := http.Get(apiURL)
	if err != nil {
		log.Fatalf("🌐 Ошибка запроса: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		log.Fatalf("⚠️ API вернул ошибку: %s (статус %d)", resp.Status, resp.StatusCode)
	}

	// 5. Парсим JSON
	var data WeatherResponse
	if err := json.NewDecoder(resp.Body).Decode(&data); err != nil {
		log.Fatalf("📦 Ошибка парсинга JSON: %v", err)
	}

	// 6. Выводим результат
	fmt.Printf("\n🌍 Погода в городе: %s\n", data.Name)
	fmt.Printf("🌡️  Температура: %.1f°C\n", data.Main.Temp)
	fmt.Printf("💧 Влажность: %d%%\n", data.Main.Humidity)
	fmt.Printf("💨 Ветер: %.1f м/с\n", data.Wind.Speed)
	if len(data.Weather) > 0 {
		fmt.Printf("☁️  Описание: %s\n\n", data.Weather[0].Description)
	}
}