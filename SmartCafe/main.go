package main

import (
	"fmt"
	"strings"
)

func main() {
	//Вы разрабатываете внутренний модуль для системы автоматизации кафе.
	//Ваша задача — создать консольное приложение,
	// которое позволяет просматривать меню, формировать заказ и рассчитывать итоговую стоимость с учетом налогов
	// и персональных скидок.

	//Part 1. Structure of data./структурирование данных.
	menu := make(map[string]float64)
	var cart []string
	var language string

	fmt.Println("Enter your language/Введите ваш язык(eng/рус):")

	fmt.Scan(&language)

	// Part 2. Functionality/Часть 2. Функционал
	if strings.ToLower(language) == "eng" || strings.ToLower(language) == "english" || strings.ToLower(language) == "en" {
		//Adding items and its price such as the owner./Добавление блюда и его цены как владелец.
		fmt.Println("Hello, Owner! You are welcome to the program for adding orders. Please, add the item in the menu:")

		for {
			var foodEng string
			var priceEng float64

			fmt.Println("Enter the item name and its price (enter both values separated by a space, or separated by enter, or 'exit' to go out):")
			fmt.Scan(&foodEng)

			_, err := fmt.Scan(&priceEng)
			if strings.ToLower(foodEng) == "exit" || strings.ToLower(foodEng) == "выход" || err != nil {
				fmt.Println("You have left the program.")
				break
			} else {
				menu[strings.ToLower(foodEng)] = priceEng
			}
		}

		for {
			for food, price := range menu {
				fmt.Printf("- %s: %v ₸\n", food, price)
			}
			var food string
			fmt.Println("You are welcome by the restaurant 'GoLang Food!'! Please choose the position in the menu (or 'exit' to stop the cycle):")

			fmt.Scan(&food)

			_, ok := menu[food]

			if ok {
				if strings.ToLower(food) == "exit" || strings.ToLower(food) == "ex" || strings.ToLower(food) == "выход" {
					fmt.Println("You've stopped ordering items")
					break
				} else {
					cart = append(cart, food)
				}
			}
		}

	} else {
		//Part 2. Fucntionality/Часть 2. Функционал
		//Adding items and its price such as the owner./Добавление блюда и его цены как владелец.
		fmt.Println("Зравствуйте, Владелец! Вас приветствует программа по добавлению заказов. Пожалуйста, добавьте блюдо в меню:")

		for {
			var foodRus string
			var priceRus float64

			fmt.Println("Введите название блюда и его цену (оба значения через пробел, или через enter, или 'выход' чтобы выйти из цикла):")
			fmt.Scan(&foodRus)

			_, err := fmt.Scan(&priceRus)
			if strings.ToLower(foodRus) == "exit" || strings.ToLower(foodRus) == "выход" || err != nil {
				fmt.Println("Вы вышли из цикла.")
				break
			} else {
				menu[strings.ToLower(foodRus)] = priceRus
			}
		}

		for {
			for foodR, priceR := range menu {
				fmt.Printf("- %s: %v ₸\n", foodR, priceR)
			}
			var foodRu string
			fmt.Println("Вас приветствует ресторан 'GolangFood'! Пожалуйста, выберите позицию из меню (или 'выход' чтобы выйти из цикла):")
			fmt.Println("Также если хотите скидку, то заказ должен быть на сумму более 5000 тг.")

			fmt.Scan(&foodRu)

			_, ok := menu[foodRu]

			if ok {
				cart = append(cart, foodRu)
			} else if strings.ToLower(foodRu) == "exit" || strings.ToLower(foodRu) == "ex" || strings.ToLower(foodRu) == "выход" {
				fmt.Println("Вы остановили заказ блюд.")
				break
			} else {
				fmt.Println("К сожалению такого блюда нет в меню.")
			}
		}

		counts := make(map[string]int)

		for _, order := range cart {
			counts[order]++
		}

		for order, count := range counts {
			fmt.Printf("Вы заказали: %s x%d — %.2f ₸.\n", order, count, menu[order]*float64(count))
		}
		summ := 0.0
		for _, order := range cart {
			summ += menu[order]
		}

		fmt.Println("Сумма без учёта скидки и без учёта НДС: ", summ)

		if summ > 5000 {
			fmt.Println("Ваш заказ был набран на сумму больше 5000 тг. Скидка 10%")
			summ -= summ * 0.10
			fmt.Println("Сумма со скидкой, без учёта НДС: ", summ)
		} else {
			fmt.Println("Ваш заказ был набран на сумму меньше 5000 тг. Скидка не учитывается")
		}

		//Additonal Task./ Дополнительное задание.

		summ += summ * 0.12

		fmt.Println("Итого (с учётом скидки, если есть, и с учётом НДС):", summ)
	}

}
