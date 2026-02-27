package main

import (
	"bufio"
	"fmt"
	"os"
	"sort"
	"strconv"
	"strings"
)

func main() {
	operationType := inputOperationType()
	array := inputArray()
	result := calculate(operationType, array)
	switch operationType {
	case "avg":
		fmt.Println("Среднее значение: ", result)
	case "sum":
		fmt.Println("Сумма значений: ", result)
	default:
		fmt.Println("Медиана: ", result)

	}
}
func inputOperationType() string {
	operationType := ""
	for {
		fmt.Println("Введите тип операции (avg/sum/med):")
		fmt.Scan(&operationType)
		if operationType == "avg" || operationType == "sum" || operationType == "med" {
			break
		}
	}
	return operationType
}

func inputArray() []float64 {
	text := ""

	//для работы с пробелами
	scanner := bufio.NewScanner(os.Stdin)
	fmt.Print("Введите строку: ")
	if scanner.Scan() {
		text = scanner.Text()
		fmt.Println("Вы ввели:", text)
	}

	arrayStrings := strings.Split(text, ",")
	array := make([]float64, len(arrayStrings))

	for index, value := range arrayStrings {
		withoutWhiteSpace := strings.TrimSpace(value)
		floatValue, err := strconv.ParseFloat(withoutWhiteSpace, 64)
		if err == nil {
			array[index] = floatValue
		} else {
			fmt.Println("Ошибка при добавлении ", withoutWhiteSpace)
		}
	}
	return array
}

func calculate(operationType string, array []float64) float64 {
	if operationType == "med" {
		sort.Float64s(array)
		index := len(array) / 2
		return array[index]
	}
	result := 0.0
	for _, value := range array {
		result += value
	}
	if operationType == "avg" {
		return result / float64(len(array))
	}
	return result
}

// func fastSort(array []float64) []float64 {
// 	if len(array) <= 1 {
// 		return array
// 	}

// 	left := make([]float64, 0, len(array))
// 	right := make([]float64, 0, len(array))

// 	center := array[len(array)/2]
// 	for i, value := range array {
// 		if i == len(array)/2 {
// 			continue
// 		}
// 		if value <= center {
// 			left = append(left, value)
// 		} else {
// 			right = append(right, value)
// 		}
// 	}
// 	leftSorted := fastSort(left)
// 	rightSorted := fastSort(right)
// 	leftSorted = append(leftSorted, center)
// 	leftSorted = append(leftSorted, rightSorted...)

// 	return leftSorted
// }
