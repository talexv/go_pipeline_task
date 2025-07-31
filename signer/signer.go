package main

import (
	"fmt"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"
)

func SingleHash(in, out chan interface{}) {
	for val := range in {
		var wg sync.WaitGroup
		var crcH1, crcH2 string

		data := strconv.Itoa(val.(int))
		md5H := DataSignerMd5(data)

		wg.Add(2)

		go func() {
			defer wg.Done()
			crcH1 = DataSignerCrc32(data)
		}()

		go func() {
			defer wg.Done()
			crcH2 = DataSignerCrc32(md5H)
		}()

		wg.Wait()
		out <- crcH1 + "~" + crcH2
	}
}

func MultiHash(in, out chan interface{}) {
	const th = 6

	for val := range in {
		var wg sync.WaitGroup

		data := val.(string)
		result := make([]string, th)

		for i := range th {
			wg.Add(1)
			go func(i int) {
				defer wg.Done()
				result[i] = DataSignerCrc32(strconv.Itoa(i) + data)
			}(i)
		}

		wg.Wait()
		out <- strings.Join(result, "")
	}
}

func CombineResults(in, out chan interface{}) {
	var result []string

	for val := range in {
		result = append(result, val.(string))
	}

	sort.Strings(result)
	out <- strings.Join(result, "_")
}

func ExecutePipeline(jobs ...job) {
	var wg sync.WaitGroup
	in := make(chan interface{})

	for _, jobFunc := range jobs {
		out := make(chan interface{})
		wg.Add(1)

		go func(j job, in, out chan interface{}) {
			defer wg.Done()
			j(in, out)
			close(out)
		}(jobFunc, in, out)

		in = out
	}

	wg.Wait()
}

func main() {
	inputData := []int{0, 1, 1, 2, 3, 5, 8}
	// inputData := []int{0,1}
	result := ""

	hashSignJobs := []job{
		job(func(in, out chan interface{}) {
			for _, fibNum := range inputData {
				out <- fibNum
			}
		}),
		job(SingleHash),
		job(MultiHash),
		job(CombineResults),
		job(func(in, out chan interface{}) {
			dataRaw := <-in
			data, ok := dataRaw.(string)
			if !ok {
				fmt.Println("cant convert result data to string")
			}
			result = data
		}),
	}

	start := time.Now()
	ExecutePipeline(hashSignJobs...)
	end := time.Since(start)
	fmt.Println(result, end)
}
