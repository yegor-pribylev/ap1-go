package main

import (
	"context"
	"flag"
	"fmt"
	"runtime"
	"sync"
	"time"

	"batchapp/batch"
)

func hello(wait bool) {
	if !wait {
		for i := 1; i <= 5; i++ {
			go fmt.Println("hello", i)
		}
		fmt.Println("main ends")
		return
	}

	var wg sync.WaitGroup
	for i := 1; i <= 5; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			fmt.Println("hello", i)
		}()
	}

	wg.Wait()
	fmt.Println("main ends")
}

func ping() {
	ch := make(chan string)
	go func() {
		ch <- "ping"
	}()
	fmt.Println(<-ch)

	buffered := make(chan string, 1)
	buffered <- "ping"
	fmt.Println(<-buffered)
}

func squares(nums []int) []int {
	res := make([]int, len(nums))
	var wg sync.WaitGroup
	for i, n := range nums {
		wg.Add(1)
		go func() {
			defer wg.Done()
			res[i] = n * n
		}()
	}
	wg.Wait()
	return res
}

func firstOrTimeout(ch <-chan string, d time.Duration) (string, error) {
	select {
	case value, ok := <-ch:
		if !ok {
			return "", fmt.Errorf("channel closed")
		}
		return value, nil
	case <-time.After(d):
		return "", fmt.Errorf("timeout")
	}
}

func bookTitles(books []batch.Book, useMutex bool) []string {
	var titles []string
	var mu sync.Mutex
	var wg sync.WaitGroup
	for _, b := range books {
		wg.Add(1)
		go func() {
			defer wg.Done()
			if useMutex {
				mu.Lock()
			}
			titles = append(titles, b.Title)
			if useMutex {
				mu.Unlock()
			}
		}()
	}
	wg.Wait()
	return titles
}

func countByYear(books []batch.Book) map[int]int {
	jobs := make(chan batch.Book)
	years := make(chan int)
	var wg sync.WaitGroup

	for w := 0; w < 4; w++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for b := range jobs {
				if b.Year > 2000 {
					years <- b.Year
				}
			}
		}()
	}

	go func() {
		for _, b := range books {
			jobs <- b
		}
		close(jobs)
	}()

	go func() {
		wg.Wait()
		close(years)
	}()

	counts := make(map[int]int)
	for year := range years {
		counts[year]++
	}
	return counts
}

func countRacy(books []batch.Book, after, workers int) int {
	total := 0
	var wg sync.WaitGroup
	size := (len(books) + workers - 1) / workers
	for start := 0; start < len(books); start += size {
		end := min(start+size, len(books))
		wg.Add(1)
		go func(part []batch.Book) {
			defer wg.Done()
			for _, b := range part {
				if b.Year > after {
					total++
				}
			}
		}(books[start:end])
	}
	wg.Wait()
	return total
}

func main() {
	mode := flag.String("mode", "all", "all | racy | cancel | hello | basic | intermediate | racy-titles")
	wait := flag.Bool("wait", false, "wait for all five goroutines in hello")
	flag.Parse()

	books := batch.Generate(1000)
	const after = 2000

	switch *mode {
	case "hello":
		hello(*wait)
	case "basic":
		fmt.Println("B3:")
		ping()
		fmt.Println("B4:", squares([]int{3, 1, 4, 2}))
	case "intermediate":
		fmt.Println("I1:")
		jobs := make(chan int, 1)
		for i := 1; i <= 3; i++ {
			select {
			case jobs <- i:
				fmt.Println("queued", i)
			default:
				fmt.Println("full", i)
			}
		}

		ch := make(chan string, 1)
		ch <- "hello"
		value, err := firstOrTimeout(ch, time.Second)
		fmt.Println("I2:", value, err)
		value, err = firstOrTimeout(ch, 10*time.Millisecond)
		fmt.Printf("I2: %q %v\n", value, err)

		fmt.Println("I3 titles:", len(bookTitles(books, true)))
		counts := countByYear(books)
		fmt.Println("I4 books from 2022:", counts[2022])
		total := 0
		for _, n := range counts {
			total += n
		}
		fmt.Println("I4 total:", total)
	case "racy-titles":
		fmt.Println("titles:", len(bookTitles(books, false)))
	case "racy":
		fmt.Println("racy:", countRacy(books, after, 4))
	case "cancel":
		before := runtime.NumGoroutine()
		ctx, cancel := context.WithCancel(context.Background())
		cancel()
		n, err := batch.CountChannels(ctx, books, after, 4)
		time.Sleep(10 * time.Millisecond)
		fmt.Println("counted before stop:", n <= 325)
		fmt.Println("error:", err)
		fmt.Println("all workers exited:", runtime.NumGoroutine() == before)
	case "all":
		seq := batch.CountSequential(books, after)
		ch, err := batch.CountChannels(context.Background(), books, after, 4)
		mu := batch.CountMutex(books, after, 4)
		fmt.Println("sequential:", seq)
		fmt.Println("channels:", ch, err)
		fmt.Println("mutex:", mu)
		fmt.Println("all equal:", err == nil && seq == ch && ch == mu)
	default:
		fmt.Println("unknown mode:", *mode)
	}
}
