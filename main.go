package main

import (
	"fmt"
	"unsafe"
)

func main() {
	var x int64 = 470020878965

	ptr := unsafe.Pointer(&x)
	byteArray := (*[8]byte)(ptr)
	bytes := byteArray[:]
	fmt.Printf("%s\n", bytes)
}
