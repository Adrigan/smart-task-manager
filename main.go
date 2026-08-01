// Package main
package main

import (
	"fmt"
	"sync"
)

func ProcessTasks(tasks []string) {
	wg := new(sync.WaitGroup)
	countChan := make(chan int)

	for _, task := range tasks {
		wg.Go(func() {
			fmt.Printf("Processing task: %s\n", task)

			// Потенциально небезопасный доступ к общей переменной
			countChan <- 1

			// Имитация работы
			fmt.Println(riskyOperation(task))
		})
	}

	go func() {
		wg.Wait()
		close(countChan)
	}()

	counter := 0

	for count := range countChan {
		counter += count
	}

	fmt.Println("All tasks processed. Counter:", counter)
}

func riskyOperation(input string) string {
	// Упрощенная логика, которая всегда возвращает nil для ошибки
	// (но линтер может проверить, что ошибка всегда nil)
	return input + "_processed"
}

func main() {
	tasks := []string{"task1", "task2", "task3"}

	// Вызываем функцию, игнорируя потенциальные ошибки
	ProcessTasks(tasks)

	// Неиспользуемая переменная
	unusedVar := "I am not used"
	_ = unusedVar // Это костыль, но иногда используется

	// Неидиоматичное именование переменной (должно быть camelCase)
	anotherUnusedVar := 42
	_ = anotherUnusedVar
}
