package main

import (
	"fmt"
	"strconv"
)

func reverse(x int) int {

	var res string
	belowZero := false
	if x < 0 {
		belowZero = true
		x = x * -1
	}
	for x != 0 {
		res += strconv.Itoa(x % 10)
		x = x / 10
	}
	res1, _ := strconv.Atoi(res)
	if belowZero {
		res1 = res1 * -1
	}
	if res1 > 2147483647 || res1 < -2147483648 {
		return 0
	}
	return res1
}

func main() {
	fmt.Println(reverse(1534236469))

}
