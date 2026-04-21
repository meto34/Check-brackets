package main

import (
	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/app"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/widget"
)

func containsRune(s string, r rune) bool {
	for _, c := range s {
		if c == r {
			return true
		}
	}
	return false
}

var bracketPairs = map[rune]rune{
	')': '(',
	']': '[',
	'}': '{',
}

func filterBrackets(input string) (string, bool) {
	// Сначала отфильтруем строку, оставив только скобки
	filteredString := ""
	allBrackets := "()[]{}"

	for _, char := range input {
		if containsRune(allBrackets, char) {
			filteredString += string(char)
		}
	}

	// Проверяем правильность расстановки скобок:
	stack := []rune{}

	isValid := true // если нет ни одной строки, то все верно
	for _, char := range filteredString {
		// Если это открывающая скобка, кладем в стек
		if char == '(' || char == '[' || char == '{' {
			stack = append(stack, char)
		} else if openBracket, ok := bracketPairs[char]; ok {
			// Если это закрывающая скобка, проверяем стек
			if len(stack) == 0 || stack[len(stack)-1] != openBracket {
				isValid = false
				break
			}
			// Убираем последний элемент из стека
			stack = stack[:len(stack)-1]
		}
	}

	// Если в стеке остались элементы, значит не все скобки закрыты
	if len(stack) > 0 {
		isValid = false
	}

	return filteredString, isValid
}

func main() {
	myApp := app.New()
	myWindow := myApp.NewWindow("Скобки")

	label := widget.NewLabel("Введите строку с скобками:")
	input := widget.NewEntry()
	input.SetPlaceHolder("Например, (123)[{34}(5abc)]")

	resultLabel := widget.NewLabel("")
	var checkBtn *widget.Button
	var resetBtn *widget.Button

	resetBtn = widget.NewButton("Попробовать ещё один раз", func() {
		label.SetText("Введите строку с скобками:")
		input.SetText("")       // Очищаем поле ввода
		resultLabel.SetText("") // Очищаем результат
		resetBtn.Hide()
	})
	resetBtn.Hide()
	checkBtn = widget.NewButton("Проверка", func() {
		resultLabel, flag := filterBrackets(input.Text)
		if flag {
			label.SetText("Скобки расставлены верно:" + resultLabel)
		} else {
			label.SetText("Скобки расставлены неверно:" + resultLabel)
		}
		resetBtn.Show()
	})

	content := container.NewVBox(
		label,
		input,
		checkBtn,
		resetBtn,
		resultLabel,
		//можно сделать кнопки горизонтально с помощью container.NewHBox(
		//			checkBtn,
		//			resetBtn,
		//		),
	)
	myWindow.SetContent(content)
	myWindow.Resize(fyne.NewSize(800, 400))
	myWindow.ShowAndRun()
}
