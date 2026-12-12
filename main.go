package main

import "sync"

func main() {
	jobs := make(chan int, 5)
	results := make(chan int, 5)
	var wg sync.WaitGroup
	for w := 1; w <= 3; w++ {
		wg.Add(1)
		wg.Go(func() {
			for j := range jobs {
				results <- j * j
			}
		})
	}
}
