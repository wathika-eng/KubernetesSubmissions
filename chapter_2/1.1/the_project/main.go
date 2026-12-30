package main

import (
	"fmt"
	"time"
	"uuid"
)

func main() {
	for range time.Tick(time.Second * 5) {
		now := time.Now().UTC().Format("2006-01-02T15:04:05.000Z")
		ranStr := uuid.NewV7()
		fmt.Printf("%s: %s\n", now, ranStr)
	}

}
