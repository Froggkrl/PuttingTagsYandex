package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
)

func main() {
	scanner := bufio.NewScanner(os.Stdin)
	scanner.Scan()
	nStr := scanner.Text()

	nInt, _ := strconv.Atoi(nStr)

	if nInt == 1 || nInt == 2 {
		fmt.Println(1)
		return
	}
	t1 := 1
	t2 := 1
	sum := t1 + t2

	for i := 3; i <= nInt; i++ {
		tNext := t1 + t2
		sum += tNext
		t1 = t2
		t2 = tNext
	}
	fmt.Println(sum)
}
