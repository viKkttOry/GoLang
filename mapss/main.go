package main

import (
	"fmt"
	"reflect"
	// "sort"
	// "strings"
)

func main() {
	// 1
	// fmt.Println("Задание 1")

	// toolUsage := map[string]int{
	// 	"Go":     3,
	// 	"VSCode": 5,
	// 	"Git":    2,
	// }

	// for key, value := range toolUsage {
	// 	fmt.Printf("Название инструмента: %s, сколько раз использовался за день: %d\n", key, value)
	// }

	// // 2
	// fmt.Println("Задание 2")

	// var ifRun string
	// fmt.Println("Вы хотите запустить программу по сборке? / Do you want to run a build program?")
	// fmt.Scan(&ifRun)

	// buildStatus := map[string]bool{
	// 	"build": false,
	// 	"run":   false,
	// }

	// if "yes" == strings.ToLower(ifRun) || "да" == strings.ToLower(ifRun) {
	// 	fmt.Println("Вы запустили программу по сборке, пожалуйста подождите.")
	// 	buildStatus[strings.ToLower("BUILD")] = true
	// 	buildStatus[strings.ToLower("RUN")] = true
	// } else {
	// 	fmt.Println("Вы не запустили программу по сборке. Идёт отмена запуска, пожалуйста подождите.")
	// 	buildStatus[strings.ToLower("BUILD")] = false
	// 	buildStatus[strings.ToLower("RUN")] = false
	// }

	// switch {
	// case "yes" == strings.ToLower(ifRun) || "да" == strings.ToLower(ifRun):
	// 	fmt.Println("Идет сборка. Пожалуйста подождите.")
	// 	fmt.Println("25%")
	// 	fmt.Println("50%")
	// 	fmt.Println("75%")
	// 	fmt.Println("100%")
	// case "no" == strings.ToLower(ifRun) || "нет" == strings.ToLower(ifRun):
	// 	fmt.Println("Идет отмена сборки. Пожалуйста подождите.")
	// 	fmt.Println("25%")
	// 	fmt.Println("50%")
	// 	fmt.Println("75%")
	// 	fmt.Println("100%")
	// }

	// if buildStatus["build"] == true {
	// 	fmt.Println("Сборка прошла успешно!")
	// } else {
	// 	fmt.Println("Файл не собран. Сборка отменена.")
	// }

	// // 3
	// fmt.Println("Задание 3")

	// fmt.Println("Пожалуйста пройдите регистрацию!")

	// var name string
	// var age int
	// var email string

	// fmt.Println("Введите ваше имя:")
	// fmt.Scan(&name)
	// fmt.Println("Введите ваш возраст:")
	// fmt.Scan(&age)
	// fmt.Println("Введите ваш адрес электронной почты:")
	// fmt.Scan(&email)

	// ifRegistrated := false
	// if strings.Contains(email, "@") {
	// 	ifRegistrated = true
	// 	fmt.Println("Регистрация прошла успешно!")
	// } else {
	// 	fmt.Println("Адрес электронной почты должен содержать символ '@'!")
	// }

	// userInfo := map[string]string{"name": name, "isLoggedIn": "false"}
	// if ifRegistrated == true {
	// 	userInfo["isLoggedIn"] = "true"
	// }

	// if userInfo["isLoggedIn"] == "true" {
	// 	fmt.Println("Пользователь", name, "вошел в систему")
	// } else {
	// 	fmt.Printf("Такого пользователя: '%s' нету в системе!\n", name)
	// }

	// // 4
	// fmt.Println("Задание 4")

	// cpuLoad := map[int]int{}
	// for {
	// 	var cpu int
	// 	var load int
	// 	fmt.Println("Введите номер ядра cpu и его загрузку (или 'stop' для завершения, укажите оба значения через пробел):")

	// 	_, err := fmt.Scan(&cpu, &load)
	// 	if err != nil {
	// 		break
	// 	} else {
	// 		cpuLoad[cpu] = load
	// 	}
	// }

	// maxValue := 0
	// maxKey := 0

	// for key, value := range cpuLoad {
	// 	if value > maxValue {
	// 		maxValue = value
	// 		maxKey = key
	// 	}
	// }

	// fmt.Println("Номер ядра с большей нагрузкой: ", maxKey)

	// var f string
	// fmt.Scanln(&f)
	// // 5
	// fmt.Println("Задание 5")

	// examResults := map[string]int{}
	// for {
	// 	var name string
	// 	var score int
	// 	fmt.Println("Введите имя студента и его баллы (или 'stop' для завершения, укажите оба значения через пробел):")

	// 	_, err := fmt.Scan(&name, &score)
	// 	if strings.ToLower(name) == "stop" || err != nil {
	// 		break
	// 	} else {
	// 		examResults[name] = score
	// 	}
	// }

	// for name, score := range examResults {
	// 	if score >= 80 {
	// 		fmt.Printf("Студент: %s, сдал экзамен. Результат: %d баллов. Оценка: %d\n", name, score, 5)
	// 	} else if score >= 10 && score < 80 {
	// 		fmt.Printf("Студент: %s, не сдал экзамен. Результат: %d баллов. Оценка: %d\n", name, score, 4)
	// 	} else if score <= 4 {
	// 		fmt.Printf("Студент: %s, не сдал экзамен. Результат: %d балла. Оценка: %d\n", name, score, 3)
	// 	} else {
	// 		fmt.Printf("Студент: %s, не сдал экзамен. Результат: %d баллов. Оценка: %d\n", name, score, 2)
	// 	}
	// }

	// var d string
	// fmt.Scanln(&d)
	// // 6
	// fmt.Println("Задание 6")

	// var words []string
	// for {
	// 	var word string
	// 	fmt.Println("Введите слово про Golang (или 'stop' для завершения):")

	// 	fmt.Scan(&word)
	// 	if strings.ToLower(word) == "stop" {
	// 		break
	// 	} else {
	// 		words = append(words, word)
	// 	}
	// }

	// wordLength := make(map[string]int)

	// for _, word := range words {
	// 	wordLength[word] = len(word)
	// }

	// sort.Strings(words)
	// fmt.Println("Словарь слов и их длин:", wordLength)

	// var e string
	// fmt.Scanln(&e)

	// // 7
	// fmt.Println("Задание 7")

	// fmt.Println("Добро пожаловать новый создатель! Пожалуйста, создайте своё меню для ресторана 'Golang food'.")
	// menu := map[string]int{"coca-cola": 100}
	// for {
	// 	var food string
	// 	var price int
	// 	fmt.Println("Введите название позиции в меню и её стоимость (оба значения через пробел, или 'stop' для завершения):")

	// 	fmt.Scan(&food)
	// 	_, err := fmt.Scan(&price)
	// 	if strings.ToLower(food) == "stop" || err != nil {
	// 		break
	// 	} else {
	// 		menu[food] = price
	// 	}
	// }

	// fmt.Println("Вас приветствует ресторан 'Golang food'! Пожалуйста, выберите блюда из меню:")
	// for food, price := range menu {
	// 	fmt.Printf("- %s: %d ₸\n", food, price)
	// }

	// for food := range menu {
	// 	var ifOrder string
	// 	fmt.Println("Хотите заказать что-то ещё? (да/нет)")
	// 	fmt.Scan(&ifOrder)
	// 	if strings.ToLower(ifOrder) == "нет" || strings.ToLower(ifOrder) == "no" {
	// 		break
	// 	} else {
	// 		fmt.Println("Вы можете продолжить заказывать блюда из менюю")
	// 	}
	// 	fmt.Println("Введите название блюда, которое хотите заказать:")
	// 	fmt.Scan(&food)
	// 	if cost, ok := menu[food]; ok {
	// 		fmt.Printf("Вы заказали: %s, стоимость: %d ₸\n", food, cost)
	// 	}
	// }

	// fmt.Println("Спасибо за ваш заказ! Приятного аппетита!")

	// var s string
	// fmt.Scanln(&s)
	// // 8
	// fmt.Println("Задание 8")

	// loginAttempts := map[string]int{"admin": 2, "guest": 1}

	// loginAttempts["admin"]++

	// if loginAttempts["admin"] > 2 {
	// 	fmt.Println("Слишком много попыток входа для пользователя 'admin'. Доступ заблокирован.")
	// } else {
	// 	fmt.Println("Попытка входа для пользователя 'admin' успешна.")
	// }

	// var qq string
	// fmt.Scanln(&qq)
	// 9
	fmt.Println("Задание 9")

	days := [3]int{1, 2, 3}

	shops := [2]int{1, 2}

	var sales [len(days)][len(shops)]int

	total := make(map[int]int)

	for i := 0; i < len(days); i++ {
		for j := 0; j < len(shops); j++ {
			fmt.Printf("Введите продажи для дня %d и магазина %d: ", days[i], shops[j])
			fmt.Scan(&sales[i][j])
			total[shops[i]] += sales[i][j]
		}
	}

	fmt.Println("Общие продажи по магазинам:", total)
	for _, shop := range shops {
		fmt.Printf("Магазин %d: %d", shop, total[shop])
	}

	var gg string
	fmt.Scanln(&gg)
	//10
	fmt.Println("Задание 10")

	var numbers []int

	for {
		var number int
		fmt.Println("Введите любое число (или 'stop' для завершения):")
		_, err := fmt.Scan(&number)
		if err != nil {
			fmt.Println("Вы завершили ввод чисел.")
			break
		} else {
			numbers = append(numbers, number)
		}
	}

	isEven := "even"

	numberStatus := make(map[int]string)

	for _, num := range numbers {
		if num%2 == 0 {
			numberStatus[num] = isEven
		} else {
			numberStatus[num] = "odd"
		}
	}

	fmt.Println("Словарь чисел и их статусов (четное/нечетное):", numberStatus)

	var ff string
	fmt.Scanln(&ff)
	//11
	fmt.Println("Задание 11")

	var host string
	var port string
	var mode string

	fmt.Println("Введите хост:")
	fmt.Scan(&host)
	fmt.Println("Введите порт:")
	fmt.Scan(&port)
	fmt.Println("Введите режим (production/development):")
	fmt.Scan(&mode)

	defaultConfig := map[string]string{
		"host": host,
		"port": port,
		"mode": mode,
	}

	fmt.Printf("Конфигурация по умолчанию: %+v\n", defaultConfig)

	fmt.Println("Введите новые значения для конфигурации (оставьте пустым, чтобы использовать значение по умолчанию):")
	var newHost string
	var newPort string
	var newMode string

	fmt.Println("Введите хост:")
	fmt.Scan(&newHost)
	fmt.Println("Введите порт:")
	fmt.Scan(&newPort)
	fmt.Println("Введите режим (production/development):")
	fmt.Scan(&newMode)

	currentConfig := map[string]string{
		"host": newHost,
		"port": newPort,
		"mode": newMode,
	}

	fmt.Printf("Текущая конфигурация: %+v\n", currentConfig)

	if reflect.DeepEqual(defaultConfig, currentConfig) {
		fmt.Println("Конфигурация по умолчанию совпадает с текущей конфигурацией. Конфигурации совпадают.")
	} else {
		fmt.Println("Конфигурация по умолчанию не совпадает с текущей конфигурацией. Конфигурации отличаются.")
	}

	currentConfig["mode"] = "debug"
	fmt.Println("Изменяем режим текущей конфигурации на 'debug'.")

	if reflect.DeepEqual(defaultConfig, currentConfig) {
		fmt.Println("Конфигурация по умолчанию совпадает с текущей конфигурацией. Конфигурации совпадают.")
	} else {
		fmt.Println("Конфигурация по умолчанию не совпадает с текущей конфигурацией. Конфигурации отличаются.")
	}
}
