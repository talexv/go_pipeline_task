package main

import (
	"log"
	"sort"
	"strconv"
	"strings"
	"sync"
)

func SingleHash(in, out chan any) {
	var (
		wg sync.WaitGroup
		mu sync.Mutex
	)

	for val := range in {
		wg.Add(1)

		go func(val any) {
			defer wg.Done()

			var (
				innerWg      sync.WaitGroup
				crcH1, crcH2 string
			)

			dataInt, ok := val.(int)
			if !ok {
				log.Printf("unexpected type: expected int, got %T", val)
				return
			}

			data := strconv.Itoa(dataInt)

			mu.Lock()
			md5H := DataSignerMd5(data)
			mu.Unlock()

			innerWg.Add(2)

			go func() {
				defer innerWg.Done()

				crcH1 = DataSignerCrc32(data)
			}()

			go func() {
				defer innerWg.Done()

				crcH2 = DataSignerCrc32(md5H)
			}()

			innerWg.Wait()
			out <- crcH1 + "~" + crcH2
		}(val)
	}

	wg.Wait()
}

func MultiHash(in, out chan any) {
	const th = 6

	var wg sync.WaitGroup

	for val := range in {
		wg.Add(1)

		go func(val any) {
			defer wg.Done()

			var innerWg sync.WaitGroup

			data, ok := val.(string)
			if !ok {
				log.Printf("unexpected type: expected string, got %T", val)
				return
			}

			result := make([]string, th)

			for i := range th {
				innerWg.Add(1)

				go func(i int) {
					defer innerWg.Done()

					result[i] = DataSignerCrc32(strconv.Itoa(i) + data)
				}(i)
			}

			innerWg.Wait()
			out <- strings.Join(result, "")
		}(val)
	}

	wg.Wait()
}

func CombineResults(in, out chan any) {
	var result []string

	for val := range in {
		data, ok := val.(string)
		if !ok {
			log.Printf("unexpected type: expected string, got %T", val)
			return
		}

		result = append(result, data)
	}

	sort.Strings(result)
	out <- strings.Join(result, "_")
}

func ExecutePipeline(jobs ...job) {
	var wg sync.WaitGroup

	in := make(chan any)

	for _, jobFunc := range jobs {
		out := make(chan any)

		wg.Add(1)

		go func(j job, in, out chan any) {
			defer wg.Done()
			j(in, out)
			close(out)
		}(jobFunc, in, out)

		in = out
	}

	wg.Wait()
}
