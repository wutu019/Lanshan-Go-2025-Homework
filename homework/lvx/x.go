package main

import "fmt"

func average(sum int, count int) float64 {
	result := float64(sum) / float64(count)
	return result
}

func main() {
	count := 0
	sum := 0
	for {
		var i int
		fmt.Println("请输入一个整数（输入0结束）：")
		fmt.Scanln(&i)
		if i == 0 {
			break
		}
		sum += i
		count++
	}

	result2 := average(sum, count)
	if result2 >= 60 {
		fmt.Println("平均成绩为", result2, "成绩合格")
	} else {
		fmt.Println("平均成绩为", result2, "成绩不合格")
	}
}
