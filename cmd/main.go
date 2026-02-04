package main

import (
	"fmt"

	"github.com/aloxcode/thor_db/thor"
)

func main() {
	db, err := thor.Create("hello.txt")
	if err != nil {
		fmt.Printf("creating file error :%v\n", err)
	}
	var msg string
	msg = "Hello"
	i, err := db.Write(msg)
	if err != nil {
		fmt.Printf("writing file error : %v\n", err)
	}

	fmt.Println(i)

}
