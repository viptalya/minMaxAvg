package main

import (
	"fmt"
	"strconv"
)

func main() {
	fmt.Println("Введите значения массива, который будем обрабатывать. Когда все готово введите Ready.")

	var command string

	var slice []int

	for command != "Ready" && command != "ready" {
		fmt.Scanln(&command)

		value, err := strconv.Atoi(command)

		if err == nil {
			slice = append(slice, value)
		}
	}

	fmt.Printf("Min: %v\n", Min(slice))
	fmt.Printf("Max: %v\n", Max(slice))
	fmt.Printf("Avg: %v", Avg(slice))
}

// Поиск минимального значения в срезе.
func Min(slice []int) int {

	min := slice[0]

	for _, value := range slice {
		if value < min {
			min = value
		}
	}

	return min
}

// Поиск максимального значения в срезе.
func Max(slice []int) int {

	max := slice[0]

	for _, value := range slice {
		if value > max {
			max = value
		}
	}

	return max
}

// Подсчет среднего значения среза.
func Avg(slice []int) float64 {

	var avg float64

	for _, value := range slice {
		avg += float64(value)
	}

	return avg / float64(len(slice))
}
