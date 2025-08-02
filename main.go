package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
)

func CToF(c float64) float64 {
	return c*9/5 + 32
}

func FToC(f float64) float64 {
	return (f - 32) * 5 / 9
}
func main() {
	fmt.Println("=== 温度转换器 ===")

	// 摄氏度转华氏度
	scanner := bufio.NewScanner(os.Stdin)
	fmt.Print("请输入摄氏温度: ")
	scanner.Scan()
	celsius, _ := strconv.ParseFloat(scanner.Text(), 64)

	fahrenheit := CToF(celsius)
	fmt.Printf("%.2f℃ = %.2f℉\n", celsius, fahrenheit)

	const freezingC = 0.0

	fmt.Printf("冰点温度: %.2f℃\n", freezingC)

	// 华氏度转摄氏度
	fmt.Print("请输入华氏温度: ")
	scanner.Scan()
	f, _ := strconv.ParseFloat(scanner.Text(), 64)

	c := FToC(f)
	fmt.Printf("%.2f℉ = %.2f℃\n", f, c)
}
