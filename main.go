package main

import (
	"fmt"
	"sync"
)

func main() {

	// добавляем waitGroup для синхронизации корректного завершения горутин
	var wg sync.WaitGroup

	numbers := [5]int{2, 4, 6, 8, 10}

	for _, v := range numbers {
		wg.Add(1) // вызываем счетчик перед каждым запуском горутин в цикле

		// запускаем горутины с помощью анонимной функции
		go func(n int) {
			defer wg.Done() // уменьшаем счетчик при выходе
			fmt.Println(n * n)
		}(v) // передача копии v в параметр анонимной функции
	}

	wg.Wait() // ждем пока горутины закончат работу

}
