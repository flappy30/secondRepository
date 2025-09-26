package main

import (
	"fmt"
	"os"
	"os/exec"
	"runtime"
)

var (
	length          float64
	width           float64
	height          float64
	quantityWindows float64
	quantityDoors   float64
	// numberOfSpeciesTiles   float64

	mode           string
	separatingLine = "\n---------------------------------------------\n"

	windowLength float64
	windowWidth  float64
	window1      float64
	window2      float64
	window3      float64
	window4      float64

	w1length float64
	w2length float64
	w3length float64
	w4length float64

	w1width float64
	w2width float64
	w3width float64
	w4width float64

	doorLength float64
	doorWidth  float64
	door1      float64
	door2      float64
	door3      float64
	door4      float64

	d1length float64
	d2length float64
	d3length float64
	d4length float64

	d1width float64
	d2width float64
	d3width float64
	d4width float64

	tileLength     float64
	tileWidth      float64
	areaTile       float64
	tileInpakckage float64

	answerWindow string
	answerDoor   string

	P                float64
	S                float64
	workArea         float64
	areaWindows      float64
	areaDoors        float64
	quantityTile     float64
	quantityPackages float64
)

func clearTerminal() {
	cmd := exec.Command("clear") // Для Linux/macOS
	if runtime.GOOS == "windows" {
		cmd = exec.Command("cmd", "/c", "cls") // Для Windows
	}
	cmd.Stdout = os.Stdout
	cmd.Run()
}

func modeSelect() {
	fmt.Scanln(&mode)

	switch mode {
	case "go":
		clearTerminal()
		dataReset()
		dataEntry()
		result()
	case "exit":
		clearTerminal()
		os.Exit(0)
	case "clear":
		clearTerminal()
	}
}

func dataReset() {
	windowLength = 0
	windowWidth = 0
	width = 0
	height = 0
	quantityWindows = 0
	quantityDoors = 0
	windowLength = 0
	windowWidth = 0
	window1 = 0
	window2 = 0
	window3 = 0
	window4 = 0
	w1length = 0
	w2length = 0
	w3length = 0
	w4length = 0
	w1width = 0
	w2width = 0
	w3width = 0
	w4width = 0
	doorLength = 0
	doorWidth = 0
	door1 = 0
	door2 = 0
	door3 = 0
	door4 = 0
	tileLength = 0
	tileWidth = 0
	areaTile = 0
	P = 0
	S = 0
	workArea = 0
	areaWindows = 0
	areaDoors = 0
	quantityTile = 0
	length = 0
}

func dataWindows(quantityWindows float64, numberWindow string, answerWindow string) {

	fmt.Printf("\nВведите размер %s окна в метрах:\n", numberWindow)
	fmt.Println("Длина:")
	fmt.Scanln(&windowLength)
	fmt.Println("Ширина:")
	fmt.Scanln(&windowWidth)

	if answerWindow == "y" {
		areaWindows = (windowLength * windowWidth) * quantityWindows
		window1, window2, window3, window4 = windowLength*windowWidth, windowLength*windowWidth, windowLength*windowWidth, windowLength*windowWidth
	}

	if answerWindow == "n" {
		switch quantityWindows {
		case 1:
			window1 = windowLength * windowWidth
			w1length = windowLength
			w1width = windowWidth
		case 2:
			window2 = windowLength * windowWidth
			w2length = windowLength
			w2width = windowWidth
		case 3:
			window3 = windowLength * windowWidth
			w3length = windowLength
			w3width = windowWidth
		case 4:
			window4 = windowLength * windowWidth
			w4length = windowLength
			w4width = windowWidth
		}

		areaWindows = window1 + window2 + window3 + window4
	}

}

func dataDoors(quantityDoors float64, numberDoor string, answerDoor string) {

	fmt.Printf("\nВведите размер %s двери в метрах:\n", numberDoor)
	fmt.Println("Длина:")
	fmt.Scanln(&doorLength)
	fmt.Println("Ширина:")
	fmt.Scanln(&doorWidth)

	if answerDoor == "y" {
		areaDoors = (doorLength * doorWidth) * quantityDoors
		door1, door2, door3, door4 = doorLength*doorWidth, doorLength*doorWidth, doorLength*doorWidth, doorLength*doorWidth
	}

	if answerDoor == "n" {
		switch quantityDoors {
		case 1:
			door1 = doorLength * doorWidth
			d1length = doorLength
			d1width = doorWidth
			areaDoors = door1
		case 2:
			door2 = doorLength * doorWidth
			d2length = doorLength
			d2width = doorWidth
			areaDoors = door1 + door2
		case 3:
			door3 = doorLength * doorWidth
			d3length = doorLength
			d3width = doorWidth
			areaDoors = door1 + door2 + door3
		case 4:
			door4 = doorLength * doorWidth
			d4length = doorLength
			d4width = doorWidth
			areaDoors = door1 + door2 + door3 + door4
		}
	}

	// areaDoors = door1 + door2 + door3 + door4
}

func dataTile() {
	fmt.Println(separatingLine, "Плитка на стену:", separatingLine)
	fmt.Println("Введите размеры плитки в метрах:")
	fmt.Println("Длина:")
	fmt.Scanln(&tileLength)

	if tileLength != 0 {
		fmt.Println("Ширина:")
		fmt.Scanln(&tileWidth)

		fmt.Println("\nВведите количество плток в одной пачке:")
		fmt.Println("Количетсво:")
		fmt.Scanln(&tileInpakckage)
		areaTile = tileLength * tileWidth
	}

}

func dataEntry() {
	fmt.Println("!! Введите '0', если в условиях задачи нету запрашиваемого значения", separatingLine, "Стены:", separatingLine)
	fmt.Println("Введите длину стены в метрах:")
	fmt.Scanln(&length)

	fmt.Println("\nВведите ширину стены в метрах:")
	fmt.Scanln(&width)

	fmt.Println("\nВведите высоту стены в метрах:")
	fmt.Scanln(&height)

	P = (length + width) * 2
	S = P * height

	fmt.Println(separatingLine, "Окна:", separatingLine)
	fmt.Println("Введите количество окон:")
	fmt.Scanln(&quantityWindows)

	if quantityWindows == 0 {

	} else if quantityWindows > 1 {
		fmt.Println("\nУ всех окон одинаковые размеры?")
		fmt.Println("Введите 'y' - да / 'n' - нет")
		fmt.Scanln(&answerWindow)
		// answer = "y"
	}

	if answerWindow == "y" || quantityWindows == 1 {
		dataWindows(quantityWindows, "", "y")
	}

	if answerWindow == "n" {
		switch quantityWindows {
		case 2:
			dataWindows(float64(1), "первого", "n")
			dataWindows(float64(2), "второго", "n")
		case 3:
			dataWindows(float64(1), "первого", "n")
			dataWindows(float64(2), "второго", "n")
			dataWindows(float64(3), "третьего", "n")
		case 4:
			dataWindows(float64(1), "первого", "n")
			dataWindows(float64(2), "второго", "n")
			dataWindows(float64(3), "третьего", "n")
			dataWindows(float64(4), "четвёртого", "n")
		default:
		}
	}

	fmt.Println(separatingLine, "Двери:", separatingLine)
	fmt.Println("Введите количество дверей:")
	fmt.Scanln(&quantityDoors)

	if quantityDoors == 0 {

	} else if quantityDoors > 1 {
		fmt.Println("\nУ всех дверей одинаковые размеры?")
		fmt.Println("Введите 'y' - да / 'n' - нет")
		fmt.Scanln(&answerDoor)
	}

	if answerDoor == "y" || quantityWindows == 1 {
		dataDoors(quantityDoors, "", "y")
	}

	if answerDoor == "n" {
		switch quantityDoors {
		case 2:
			dataDoors(float64(1), "первой", "n")
			dataDoors(float64(2), "второй", "n")
		case 3:
			dataDoors(float64(1), "первой", "n")
			dataDoors(float64(2), "второй", "n")
			dataDoors(float64(3), "третьей", "n")
		case 4:
			dataDoors(float64(1), "первой", "n")
			dataDoors(float64(2), "второй", "n")
			dataDoors(float64(3), "третьей", "n")
			dataDoors(float64(4), "четвёртой", "n")
		default:
		}
	}

	dataTile()

	// fmt.Println(separatingLine, "Плитка на стену:", separatingLine)
	// fmt.Println("Введите размеры плитки в метрах:")
	// fmt.Println("Длина:")
	// fmt.Scanln(&tileLength)
	// fmt.Println("Ширина:")
	// fmt.Scanln(&tilesWidth)

	// P = (length + width) * 2
	// S = P * height
	workArea = S - areaWindows - areaDoors
	quantityTile = workArea / areaTile
	quantityPackages = quantityTile / tileInpakckage
}

// fmt.Println(separatingLine, "Вычисления:", separatingLine)
// fmt.Printf("Общий периметр: %.2fм\nОбщая площадь: %.2fм^2\nПлощадь рабочей области: %.2f\n\n", P, S, workArea)

// if  quantityWindows != 0{
// 	fmt.Printf("Общая площадь окон: %.2fм^2\n", areaWindows)
// }

// switch quantityWindows {
// case 1:
// 	fmt.Printf("-Площадь окна: %.2fм^2\n", window1)
// case 2:
// 	fmt.Printf("-Площадь первого окна: %.2fм^2\n", window1)
// 	fmt.Printf("-Площадь второго окна: %.2fм^2\n", window2)
// case 3:
// 	fmt.Printf("-Площадь первого окна: %.2fм^2\n", window1)
// 	fmt.Printf("-Площадь второго окна: %.2fм^2\n", window2)
// 	fmt.Printf("-Площадь третьего окна: %.2fм^2\n", window3)
// case 4:
// 	fmt.Printf("-Площадь первого окна: %.2fм^2\n", window1)
// 	fmt.Printf("-Площадь второго окна: %.2fм^2\n", window2)
// 	fmt.Printf("-Площадь третьего окна: %.2fм^2\n", window3)
// 	fmt.Printf("-Площадь четвёртого окна: %.2fм^2\n", window4)
// }

// if quantityDoors != 0 {
// 	fmt.Printf("\nОбщая площадь дверей: %.2fм^2\n", areaDoors)
// }

// switch quantityDoors {
// case 1:
// 	fmt.Printf("-Площадь двери: %.2fм^2\n", door1)
// case 2:
// 	fmt.Printf("-Площадь первой двери: %.2fм^2\n", door1)
// 	fmt.Printf("-Площадь второй двери: %.2fм^2\n", door2)
// case 3:
// 	fmt.Printf("-Площадь первой двери: %.2fм^2\n", door1)
// 	fmt.Printf("-Площадь второй двери: %.2fм^2\n", door2)
// 	fmt.Printf("-Площадь третьей двери: %.2fм^2\n", door3)
// case 4:
// 	fmt.Printf("-Площадь первой двери: %.2fм^2\n", door1)
// 	fmt.Printf("-Площадь второй двери: %.2fм^2\n", door2)
// 	fmt.Printf("-Площадь третьей двери: %.2fм^2\n", door3)
// 	fmt.Printf("-Площадь четвёртой двери: %.2fм^2\n", door4)
// }

// modeSelect()

func result() {
	fmt.Println(separatingLine, "Вычисления:", separatingLine)
	fmt.Printf("Общий периметр: P = (%v + %v) * 2 = %.2fм\n", length, width, P)
	fmt.Printf("Общая площадь: S = %.2f * %v = %.2fм^2\n", P, height, S)

	if answerWindow == "y" || quantityWindows == 1 {
		fmt.Printf("\nОбщая площадь окон: S(общ.окна) = %v * %v * %v = %.2fм^2\n", windowLength, windowWidth, quantityWindows, areaWindows)
	}

	if answerWindow == "n" {
		switch quantityWindows {
		case 2:
			fmt.Printf("\n-Площадь 1-го окна: S(1-го окна) = %v * %v = %.2fм^2\n", w1length, w1width, window1)
			fmt.Printf("-Площадь 2-го окна: S(2-го окна) = %v * %v = %.2fм^2\n", w2length, w2width, window2)
			fmt.Printf("Общая площадь окон: S(общ.окна) = %.2f + %.2f = %.2fм^2\n", window1, window2, areaWindows)
		case 3:
			fmt.Printf("\n-Площадь 1-го окна: S(1-го окна) = %v * %v = %.2fм^2\n", w1length, w1width, window1)
			fmt.Printf("-Площадь 2-го окна: S(2-го окна) = %v * %v = %.2fм^2\n", w2length, w2width, window2)
			fmt.Printf("-Площадь 3-го окна: S(3-го окна) = %v * %v = %.2fм^2\n", w3length, w3width, window3)
			fmt.Printf("Общая площадь окон: S(общ.окна) = %.2f + %.2f + %.2f = %.2fм^2\n", window1, window2, window3, areaWindows)
		case 4:
			fmt.Printf("\n-Площадь 1-го окна: S(1-го окна) = %v * %v = %.2fм^2\n", w1length, w1width, window1)
			fmt.Printf("-Площадь 2-го окна: S(2-го окна) = %v * %v = %.2fм^2\n", w2length, w2width, window2)
			fmt.Printf("-Площадь 3-го окна: S(3-го окна) = %v * %v = %.2fм^2\n", w3length, w3width, window3)
			fmt.Printf("-Площадь 4-го окна: S(4-го окна) = %v * %v = %.2fм^2\n", w4length, w4width, window4)
			fmt.Printf("Общая площадь окон: S(общ.окна) = %.2f + %.2f + %.2f + %.2f = %.2fм^2\n", window1, window2, window3, window4, areaWindows)
		}
	}

	if answerDoor == "y" || quantityDoors == 1 {
		fmt.Printf("\nОбщая площадь дверей: S(общ.двери) = %.2f * %.2f * %.2f = %.2fм^2\n", doorLength, doorWidth, quantityDoors, areaDoors)
	}

	if answerDoor == "n" {
		switch quantityDoors {
		case 2:
			fmt.Printf("\n-Площадь 1-ой двери: S(1-ой двери) = %v * %v = %.2fм^2\n", d1length, d1width, door1)
			fmt.Printf("-Площадь 2-ой двери: S(2-ой двери) = %v * %v = %.2fм^2\n", d2length, d2width, door2)
			fmt.Printf("Общая площадь дверей: S(общ.двери) = %.2f + %.2f = %.2fм^2\n", door1, door2, areaDoors)
		case 3:
			fmt.Printf("\n-Площадь 1-ой двери: S(1-ой двери) = %v * %v = %.2fм^2\n", d1length, d1width, door1)
			fmt.Printf("-Площадь 2-ой двери: S(2-ой двери) = %v * %v = %.2fм^2\n", d2length, d2width, door2)
			fmt.Printf("-Площадь 3-ей двери: S(3-ей двери) = %v * %v = %.2fм^2\n", d3length, d3width, door3)
			fmt.Printf("Общая площадь дверей: S(общ.двери) = %.2f + %.2f + %.2f = %.2fм^2\n", door1, door2, door3, areaDoors)
		case 4:
			fmt.Printf("\n-Площадь 1-ой двери: S(1-ой двери) = %v * %v = %.2fм^2\n", d1length, d1width, door1)
			fmt.Printf("-Площадь 2-ой двери: S(2-ой двери) = %v * %v = %.2fм^2\n", d2length, d2width, door2)
			fmt.Printf("-Площадь 3-ей двери: S(3-ей двери) = %v * %v = %.2fм^2\n", d3length, d3width, door3)
			fmt.Printf("-Площадь 4-ой двери: S(4-ой двери) = %v * %v = %.2fм^2\n", d4length, d4width, door4)
			fmt.Printf("Общая площадь дверей: S(общ.двери) = %.2f + %.2f + %.2f + %.2f = %.2fм^2\n", door1, door2, door3, door4, areaDoors)
		}
	}

	fmt.Printf("\nПлощадь рабочей области: S(общ) = %.2f - %.2f - %.2f = %.2fм^2\n", S, areaWindows, areaDoors, workArea)

	if tileLength != 0 {
		fmt.Printf("\nПлощадь одной плитки: S(плитка) = %v * %v = %vм^2", tileLength, tileWidth, areaTile)
		fmt.Printf("\nПонадобится плиток: N(плитка) = %.2f / %v ~ %.2fшт\n\n", workArea, areaTile, quantityTile)

		fmt.Printf("Понадобится упаковок: N(упаковка) = %.2f / %v ~ %.2fшт\n\n", quantityTile, tileInpakckage, quantityPackages)
	}

	fmt.Println("Введите команду или выйдите...")
}

func main() {
	for i := 0; i < 1; i++ {
		clearTerminal()
		fmt.Println("Введите команду или выйдите...")
	}
	for {
		modeSelect()
	}
}
