package main

import (
	"fmt"
	"strings"
)

func languages(lang ...string) {
	fmt.Println(lang)
}

// First task./Первое задание.

func plus(nums []int) int {
	sum := 0
	for _, num := range nums {
		sum += num
	}
	return sum
}

func minus(nums ...int) int {
	if len(nums) == 0 {
		return 0
	}

	result := nums[0]

	for _, num := range nums[1:] {
		result -= num
	}

	return result
}

func multiply(nums []int) int {
	multiply := 1
	for _, num := range nums {
		multiply *= num
	}
	return multiply
}

func division(nums ...int) int {
	if len(nums) == 0 {
		return 0
	}

	result := nums[0]

	for _, num := range nums[1:] {
		if num == 0 {
			return 0
		}

		result /= num
	}

	return result
}

func square(number int) int {
	result := number * number
	return result
}

//Second task./Второе задание.

func maxNumber(num1, num2 int) int {
	if num1 > num2 {
		return num1
	} else if num1 == num2 {
		return -1
	} else {
		return num2
	}
}

func minNumber(num1, num2 int) int {
	if num1 < num2 {
		return num1
	} else if num1 == num2 {
		return -1
	} else {
		return num2
	}
}

// Third task./Третье задание.

func isEven(num int) bool {
	if num%2 == 0 {
		return true
	} else {
		return false
	}
}

// Fourth and Sixth tasks./Четвёртое и Шестое задания.
func greetUser(name string) {
	fmt.Printf("Привет, %s!\n", name)
}

func checkLogin(login, password string) bool {
	TrueLogin := map[string]string{"admin": "1234"}
	if strings.ToLower(login) == "admin" || password == TrueLogin["admin"] {
		return true
	} else {
		return false
	}
}

// Seventh task./Седьмое задание.
func increaseBalance(balance, topUpAmount int) int {
	balance += topUpAmount
	return balance
}

//Eighth task./Восьмое задание.

func resetAttempts(attempts int) int {
	if attempts > 3 {
		attempts = 0
		return attempts
	} else {
		return attempts
	}
}

func main() {
	var choice string
	fmt.Println("Языки:")
	languages("Русский", "English")
	fmt.Println("Выберите ваш язык из всех предложенных/ Choose your language from all the options available:")
	fmt.Scan(&choice)

	if strings.ToLower(choice) == "русский" || strings.ToLower(choice) == "ru" {
		//Первое и пятое задания.
		fmt.Println("Первое и пятое задания.")

		var want string
		fmt.Println("Вас приветствует функция 'калькулятор'! Выберите что хотите сделать (плюс/минус/умножить/разделить/квадрат числа): ")
		fmt.Scan(&want)

		if strings.ToLower(want) == "плюс" || strings.ToLower(want) == "plus" {
			var wants []int
			for {
				var num int
				fmt.Println("Введите число:")
				_, err := fmt.Scan(&num)
				if err != nil {
					fmt.Println("Вы остановили добавление чисел в слайс.")
					break
				} else {
					wants = append(wants, num)
					fmt.Println("Число принято.")
				}
			}

			fmt.Printf("Итог вашего плюса: %v\n", plus(wants))

		}

		if strings.ToLower(want) == "минус" || strings.ToLower(want) == "minus" {
			var wants []int
			for {
				var num int
				fmt.Println("Введите число:")
				_, err := fmt.Scan(&num)
				if err != nil {
					fmt.Println("Вы остановили добавление чисел в слайс.")
					break
				} else {
					wants = append(wants, num)
					fmt.Println("Число принято.")
				}
			}

			fmt.Printf("Итог вашего минуса: %v\n", minus(wants...))

		}

		if strings.ToLower(want) == "умножение" || strings.ToLower(want) == "умножить" || strings.ToLower(want) == "multiply" {
			var wants []int
			for {
				var num int
				fmt.Println("Введите число:")
				_, err := fmt.Scan(&num)
				if err != nil {
					fmt.Println("Вы остановили добавление чисел в слайс.")
					break
				} else {
					wants = append(wants, num)
					fmt.Println("Число принято.")
				}
			}

			fmt.Printf("Итог вашего умножения: %v\n", multiply(wants))

		}

		if strings.ToLower(want) == "разделить" || strings.ToLower(want) == "деление" || strings.ToLower(want) == "division" {
			var wants []int
			for {
				var num int
				fmt.Println("Введите число:")
				_, err := fmt.Scan(&num)
				if err != nil {
					fmt.Println("Вы остановили добавление чисел в слайс.")
					break
				} else {
					wants = append(wants, num)
					fmt.Println("Число принято.")
				}
			}

			fmt.Printf("Итог вашего деления: %v\n", division(wants...))

		}

		if strings.ToLower(want) == "квадрат" || strings.ToLower(want) == "квадрат числа" || strings.ToLower(want) == "square" {
			for {
				var num int
				fmt.Println("Введите число:")
				_, err := fmt.Scan(&num)
				if err != nil {
					fmt.Println("Вы не ввели число. Повторите действие еще раз.")
				} else {
					fmt.Printf("Число принято. Квадрат числа %d: %d\n", num, square(num))
					break
				}
			}
		}

		var ss string
		fmt.Scanln(&ss)

		//Второе задание.
		fmt.Println("Второе задание.")

		var choi string
		fmt.Println("Вас приветствует функция 'Сравнение чисел'! Выберите , что хотите сделать (сравнить какое число больше, или меньше):")
		fmt.Scan(&choi)

		if strings.ToLower(choi) == "сравнить какое число больше" || strings.ToLower(choi) == "большее" || strings.ToLower(choi) == "больше" {
			for {
				var num1 int
				var num2 int
				fmt.Println("Введите первое и второе число (оба через пробел):")
				_, err := fmt.Scan(&num1, &num2)
				if err != nil {
					fmt.Println("Вы не ввели числа. Повторите действия еще раз.")
				} else {
					switch {
					case maxNumber(num1, num2) == num1:
						fmt.Printf("Числа приняты. Число %v больше чем число %d\n", maxNumber(num1, num2), num2)
					case maxNumber(num1, num2) == -1:
						fmt.Printf("Числа приняты. Числа равны.\n")
					default:
						fmt.Printf("Числа приняты. Число %v больше чем число %d\n", maxNumber(num1, num2), num1)
					}
					break
				}
			}
		}

		if strings.ToLower(choi) == "сравнить какое число меньше" || strings.ToLower(choi) == "меньшее" || strings.ToLower(choi) == "меньше" {
			for {
				var num1 int
				var num2 int
				fmt.Println("Введите первое и второе число (оба через пробел):")
				_, err := fmt.Scan(&num1, &num2)
				if err != nil {
					fmt.Println("Вы не ввели числа. Повторите действия еще раз.")
				} else {
					switch {
					case minNumber(num1, num2) == num1:
						fmt.Printf("Числа приняты. Число %v меньше чем число %v\n", minNumber(num1, num2), num2)
					case minNumber(num1, num2) == -1:
						fmt.Printf("Числа приняты. Числа равны.\n")
					default:
						fmt.Printf("Числа приняты. Число %v меньше чем число %v\n", minNumber(num1, num2), num1)
					}
					break
				}
			}
		}

		var hh string
		fmt.Scanln(&hh)
		//Третье задание
		fmt.Println("3 Задание")

		var vib string
		fmt.Println("Хотите ли вы проверить число на чётность?")
		fmt.Scan(&vib)

		if strings.ToLower(vib) == "yeah" || strings.ToLower(vib) == "yes" || strings.ToLower(vib) == "да" || strings.ToLower(vib) == "da" {
			for {
				var input string
				fmt.Println("Вы хотите остановить проверку на чётность?")
				fmt.Scan(&input)

				if strings.ToLower(input) == "yeah" || strings.ToLower(input) == "yes" || strings.ToLower(input) == "да" || strings.ToLower(input) == "da" {
					fmt.Println("Цикл по проверке чётности чисел остановлен.")
					break
				} else {
					var num int
					fmt.Println("Введите число:")
					_, err := fmt.Scan(&num)
					if err != nil {
						fmt.Println("Вы не ввели число. Повторите действия еще раз.")
					} else {
						if isEven(num) == true {
							fmt.Printf("Ваше число: %d - чётное!\n", num)
						} else {
							fmt.Printf("Ваше число: %d - нечётное!\n", num)
						}
					}
				}

			}
		}

		var gg string
		fmt.Scanln(&gg)

		// Четвёртое и шестое задания.
		fmt.Println("4 и 6 Задания.")

		userList := make(map[string]string)
		for {
			var inpt string
			fmt.Println("Вы хотите продолжить создание пользователей?")
			fmt.Scan(&inpt)

			if strings.ToLower(inpt) == "yes" || strings.ToLower(inpt) == "yeah" || strings.ToLower(inpt) == "da" || strings.ToLower(inpt) == "да" {
				var name string
				var password string

				fmt.Println("Введите логин:")
				fmt.Scan(&name)
				fmt.Println("Введите пароль:")
				_, err := fmt.Scan(&password)

				counter := 0
				if err == nil && strings.ToLower(name) != "stop" && strings.ToLower(name) != "стоп" {
					userList[name] = password
					fmt.Println("Создание пользователя произошло успешно!")
				} else if counter == 3 {
					fmt.Println("Вы истратили попытки входа. Попробуйте позже!")
					break
				} else {
					fmt.Println("Вы ввели неверные данные! повторите ещё раз.")
					counter++
				}
			} else {
				fmt.Println("Вы прекратили создание пользователей. Выход из цикла.")
				break
			}
		}

		for name, password := range userList {
			var inpp string
			fmt.Println("Хотите продолжить проверку?")
			fmt.Scan(&inpp)

			if strings.ToLower(inpp) == "yes" || strings.ToLower(inpp) == "yeah" || strings.ToLower(inpp) == "da" || strings.ToLower(inpp) == "да" {
				greetUser(name)

				ifTrue := checkLogin(name, password)

				if ifTrue {
					fmt.Println("Логин и пароль совпадают. Админ найден!")
				} else {
					fmt.Println("Логин и пароль не совпадают")
				}
			} else {
				fmt.Println("Вы отказались от продолжения проверки.")
				break
			}

		}

		//Седьмое задание.
		fmt.Println("Седьмое Задание")

		for {
			var inpttt int
			fmt.Println("Вас приветсвует телефонный агент! У вас закончился интернет на телефоне, в данный момент у вас баланс 0. Что вы выбираете? 1 - пополнить баланс, 2 - оставить 0.")
			fmt.Scan(&inpttt)
			balance := 0

			if inpttt == 1 {
				var topUpAmount int
				fmt.Println("Введите на сколько хотите пополнить баланс:")
				fmt.Scan(&topUpAmount)

				increaseBalance(balance, topUpAmount)
			} else {
				fmt.Println("Вы решили не пополнять баланс.")
				break
			}
		}

		//Восьмое задание.
		fmt.Println("8 Задание")

		for {
			var ipt string
			fmt.Println("Хотите попробывать войти?")
			fmt.Scan(&ipt)

			if strings.ToLower(ipt) == "yes" || strings.ToLower(ipt) == "yeah" || strings.ToLower(ipt) == "da" || strings.ToLower(ipt) == "да" {
				var attempts int
				fmt.Println("Введите сколько вам нужно попыток:")
				fmt.Scan(&attempts)

				resetAttempts(attempts)
				fmt.Println("Ваши попытки были обнулены, если они были больше трёх.")
				break
			} else {
				fmt.Println("Вы решили не пробовать войти.")
				break
			}
		}

	} else if strings.ToLower(choice) == "english" || strings.ToLower(choice) == "eng" {
		// First and fifth tasks.
		fmt.Println("First and fifth tasks.")

		var wanttt string
		fmt.Println("Welcome to the Calculator! Choose what you want to do (plus/minus/multiply/divide/square): ")
		fmt.Scan(&wanttt)

		if strings.ToLower(wanttt) == "плюс" || strings.ToLower(wanttt) == "plus" {
			var wants []int
			for {
				var num int
				fmt.Println("Enter a number:")
				_, err := fmt.Scan(&num)
				if err != nil {
					fmt.Println("You have stopped adding numbers to the slice.")
					break
				} else {
					wants = append(wants, num)
					fmt.Println("Number accepted.")
				}
			}

			fmt.Printf("Your addition result: %v\n", plus(wants))
		}

		if strings.ToLower(wanttt) == "минус" || strings.ToLower(wanttt) == "minus" {
			var wants []int
			for {
				var num int
				fmt.Println("Enter a number:")
				_, err := fmt.Scan(&num)
				if err != nil {
					fmt.Println("You have stopped adding numbers to the slice.")
					break
				} else {
					wants = append(wants, num)
					fmt.Println("Number accepted.")
				}
			}

			fmt.Printf("Your subtraction result: %v\n", minus(wants...))
		}

		if strings.ToLower(wanttt) == "умножение" || strings.ToLower(wanttt) == "умножить" || strings.ToLower(wanttt) == "multiply" {
			var wants []int
			for {
				var num int
				fmt.Println("Enter a number:")
				_, err := fmt.Scan(&num)
				if err != nil {
					fmt.Println("You have stopped adding numbers to the slice.")
					break
				} else {
					wants = append(wants, num)
					fmt.Println("Number accepted.")
				}
			}

			fmt.Printf("Your multiplication result: %v\n", multiply(wants))
		}

		if strings.ToLower(wanttt) == "разделить" || strings.ToLower(wanttt) == "деление" || strings.ToLower(wanttt) == "division" {
			var wants []int
			for {
				var num int
				fmt.Println("Enter a number:")
				_, err := fmt.Scan(&num)
				if err != nil {
					fmt.Println("You have stopped adding numbers to the slice.")
					break
				} else {
					wants = append(wants, num)
					fmt.Println("Number accepted.")
				}
			}

			fmt.Printf("Your division result: %v\n", division(wants...))
		}

		if strings.ToLower(wanttt) == "квадрат" || strings.ToLower(wanttt) == "квадрат числа" || strings.ToLower(wanttt) == "square" {
			for {
				var num int
				fmt.Println("Enter a number:")
				_, err := fmt.Scan(&num)
				if err != nil {
					fmt.Println("You did not enter a number. Please try again.")
				} else {
					fmt.Printf("Number accepted. The square of %d is: %d\n", num, square(num))
					break
				}
			}
		}

		var sss string
		fmt.Scanln(&sss)

		// Second task.
		fmt.Println("Second task.")

		var choii string
		fmt.Println("Welcome to the Number Comparison function! Choose what you want to do (find the greater or smaller number):")
		fmt.Scan(&choii)

		if strings.ToLower(choii) == "сравнить какое число больше" || strings.ToLower(choii) == "большее" || strings.ToLower(choii) == "больше" {
			for {
				var num1 int
				var num2 int
				fmt.Println("Enter the first and second numbers (separated by a space):")
				_, err := fmt.Scan(&num1, &num2)
				if err != nil {
					fmt.Println("You did not enter the numbers. Please try again.")
				} else {
					switch {
					case maxNumber(num1, num2) == num1:
						fmt.Printf("Numbers accepted. %v is greater than %d\n", maxNumber(num1, num2), num2)
					case maxNumber(num1, num2) == -1:
						fmt.Printf("Numbers accepted. The numbers are equal.\n")
					default:
						fmt.Printf("Numbers accepted. %v is greater than %d\n", maxNumber(num1, num2), num1)
					}
					break
				}
			}
		}

		if strings.ToLower(choii) == "сравнить какое число меньше" || strings.ToLower(choii) == "меньшее" || strings.ToLower(choii) == "меньше" {
			for {
				var num1 int
				var num2 int
				fmt.Println("Enter the first and second numbers (separated by a space):")
				_, err := fmt.Scan(&num1, &num2)
				if err != nil {
					fmt.Println("You did not enter the numbers. Please try again.")
				} else {
					switch {
					case minNumber(num1, num2) == num1:
						fmt.Printf("Numbers accepted. %v is smaller than %v\n", minNumber(num1, num2), num2)
					case minNumber(num1, num2) == -1:
						fmt.Printf("Numbers accepted. The numbers are equal.\n")
					default:
						fmt.Printf("Numbers accepted. %v is smaller than %v\n", minNumber(num1, num2), num1)
					}
					break
				}
			}
		}

		var hhh string
		fmt.Scanln(&hhh)

		// Third task.
		fmt.Println("Third task.")

		var vibb string
		fmt.Println("Would you like to check whether a number is even or odd?")
		fmt.Scan(&vibb)

		if strings.ToLower(vibb) == "yeah" || strings.ToLower(vibb) == "yes" || strings.ToLower(vibb) == "да" || strings.ToLower(vibb) == "da" {
			for {
				var input string
				fmt.Println("Do you want to stop checking numbers?")
				fmt.Scan(&input)

				if strings.ToLower(input) == "yeah" || strings.ToLower(input) == "yes" || strings.ToLower(input) == "да" || strings.ToLower(input) == "da" {
					fmt.Println("The even/odd checking loop has been stopped.")
					break
				} else {
					var num int
					fmt.Println("Enter a number:")
					_, err := fmt.Scan(&num)
					if err != nil {
						fmt.Println("You did not enter a number. Please try again.")
					} else {
						if isEven(num) == true {
							fmt.Printf("Your number: %d is even!\n", num)
						} else {
							fmt.Printf("Your number: %d is odd!\n", num)
						}
					}
				}
			}
		}

		var ggg string
		fmt.Scanln(&ggg)

		// Fourth and sixth tasks.
		fmt.Println("Fourth and sixth tasks.")

		userListt := make(map[string]string)
		for {
			var inpt string
			fmt.Println("Do you want to continue creating users?")
			fmt.Scan(&inpt)

			if strings.ToLower(inpt) == "yes" || strings.ToLower(inpt) == "yeah" || strings.ToLower(inpt) == "da" || strings.ToLower(inpt) == "да" {
				var name string
				var password string

				fmt.Println("Enter your username:")
				fmt.Scan(&name)
				fmt.Println("Enter your password:")
				_, err := fmt.Scan(&password)

				counter := 0
				if err == nil && strings.ToLower(name) != "stop" && strings.ToLower(name) != "стоп" {
					userListt[name] = password
					fmt.Println("User created successfully!")
				} else if counter == 3 {
					fmt.Println("You have used all your login attempts. Please try again later!")
					break
				} else {
					fmt.Println("You entered invalid data! Please try again.")
					counter++
				}
			} else {
				fmt.Println("You have stopped creating users. Exiting the loop.")
				break
			}
		}

		for name, password := range userListt {
			var inpp string
			fmt.Println("Do you want to continue checking?")
			fmt.Scan(&inpp)

			if strings.ToLower(inpp) == "yes" || strings.ToLower(inpp) == "yeah" || strings.ToLower(inpp) == "da" || strings.ToLower(inpp) == "да" {
				greetUser(name)

				ifTrue := checkLogin(name, password)

				if ifTrue {
					fmt.Println("Username and password match. Admin found!")
				} else {
					fmt.Println("Username and password do not match.")
				}
			} else {
				fmt.Println("You have decided not to continue checking.")
				break
			}
		}

		// Seventh task.
		fmt.Println("Seventh task.")

		for {
			var inpttt int
			fmt.Println("Welcome to the mobile service! Your mobile internet has run out, and your current balance is 0. What would you like to do? 1 - Top up your balance, 2 - Keep it at 0.")
			fmt.Scan(&inpttt)
			balance := 0

			if inpttt == 1 {
				var topUpAmount int
				fmt.Println("Enter the amount you want to top up:")
				fmt.Scan(&topUpAmount)

				increaseBalance(balance, topUpAmount)
				break
			} else {
				fmt.Println("You have decided not to top up your balance.")
				break
			}
		}

		// Eighth task.
		fmt.Println("Eighth task.")

		for {
			var ipt string
			fmt.Println("Would you like to try logging in?")
			fmt.Scan(&ipt)

			if strings.ToLower(ipt) == "yes" || strings.ToLower(ipt) == "yeah" || strings.ToLower(ipt) == "da" || strings.ToLower(ipt) == "да" {
				var attempts int
				fmt.Println("Enter the number of attempts you need:")
				fmt.Scan(&attempts)

				resetAttempts(attempts)
				fmt.Println("Your attempts have been reset if their number was greater than three.")
				break
			} else {
				fmt.Println("You have decided not to try logging in.")
				break
			}
		}
	} else {
		fmt.Println("Вы не ввели ни один из предложенных языков.")
	}

}
