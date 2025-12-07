package main

import (
	"fmt"
	"math/rand"
)

func sliceExample(in []int) []int {
	out := make([]int, 0, len(in))
	for _, v := range in {
		if v%2 == 0 {
			out = append(out, v)
		}
		continue
	}
	return out
}

func addElements(in []int, num int) []int {
	in = append(in, num)
	return in
}

func copySlice(i []int) []int {
	out := make([]int, len(i))
	copy(out, i)
	return out
}

func removeElement(i []int, ind int) []int {
	out := make([]int, 0, len(i))
	out = append(out, i[:ind]...)
	out = append(out, i[ind+1:]...)
	return out
}

func main() {
	sl := make([]int, 0, 10)

	for i := 0; i < 10; i++ {
		sl = append(sl, rand.Intn(100))
	}
	fmt.Printf(
		"\033[34m---CORE SLICE---\033[0m\n%v\n",
		sl)

	fmt.Printf(
		"\033[34m---SLICE EXAMPLE---\033[0m\n%v\n",
		sliceExample(sl))

	fmt.Printf(
		"\033[34m---ADD ELEMENTS---\033[0m\n%v\n",
		addElements(sl, 2))

	fmt.Printf(
		"\033[34m---COPY SLICE---\033[0m\n%v\n",
		copySlice(sl))

	fmt.Printf(
		"\033[34m---REMOVE ELEMENT---\033[0m\n%v\n",
		removeElement(sl, 2))

}
