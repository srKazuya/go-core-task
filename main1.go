package main

import (
	"crypto/sha256"
	"fmt"
	"reflect"
	"strings"

)

func NewHash() [32]byte {
	vars := []any{
		12,
		14,
		0xC,
		2.1,
		"hello",
		false,
		complex(float32(3), float32(4)),
	}

	var builder strings.Builder
	for _, v := range vars {
		fmt.Printf("\033[31m val \033[0m: %v \033[32m type \033[0m: %v\n", v, reflect.TypeOf(v))
		builder.WriteString(fmt.Sprintf("%v", v))
	}

	result := builder.String()
	fmt.Printf("\033[34m===NEW STRING===\033[0m\n %v\n", result)

	r := make([]rune, 0, len(result))
	for _, v := range result {
		r = append(r, v)
	}
	fmt.Printf("\033[34m===NEW RUNE SLICE===\033[0m\n %v\n", r)

	data := []byte(string(r))
	salt := []byte("go-2024")
	m := len(data) / 2

	hashData := make([]byte, 0, len(data)+len(salt))
	hashData = append(hashData, data[:m]...)
	hashData = append(hashData, salt...)
	hashData = append(hashData, data[m:]...)

	hash := sha256.Sum256([]byte(hashData))
	return hash
}

func main(){
	fmt.Printf("\033[34m===NEW HASH===\033[0m\n %x\n", NewHash())
}