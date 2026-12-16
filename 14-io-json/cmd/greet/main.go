package main

import (
	"flag"
	"fmt"
	"os"
)

func main() {
	name := flag.String("name", "misafir", "selamlanacak kişinin adı")
	count := flag.Int("count", 1, "kaç kez selamlanacağı")
	flag.Parse()

	if *count < 1 {
		fmt.Fprintln(os.Stderr, "count en az 1 olmalı")
		os.Exit(1)
	}

	for i := 1; i <= *count; i++ {
		fmt.Printf("%d. Merhaba, %s!\n", i, *name)
	}
}
