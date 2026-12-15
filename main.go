package main

import (
	"fmt"

	"github.com/Keshav7x/Go/internal/store"
)

func main() {
	s := store.NewKVStore()
	s.SET("user-123", "password123", 30)
	res, ok := s.GET("user-123")
	if ok != nil {
		fmt.Printf("Key doesn't exist")
	}
	fmt.Println(res)

}
