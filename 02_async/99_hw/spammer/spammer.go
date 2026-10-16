package main

import (
	"cmp"
	"fmt"
	"slices"
	"sync"
)

func RunPipeline(cmds ...cmd) {
	var inCh = make(chan interface{})
	close(inCh)

	for _, f := range cmds {
		outCh := make(chan interface{})
		go func(in, out chan interface{}, cmdI cmd) {
			defer close(out)
			cmdI(in, outCh)
		}(inCh, outCh, f)

		inCh = outCh
	}

	for range inCh {
	}
}

// in - string
// out - User
func SelectUsers(in, out chan interface{}) {
	mu := &sync.Mutex{}
	var wg = &sync.WaitGroup{}

	set := make(map[uint64]struct{})

	for email := range in {
		valueStr, ok := email.(string)
		if !ok {
			fmt.Println("Can't parse email: ", email)
			continue
		}

		wg.Add(1)
		go func() {
			defer wg.Done()
			user := GetUser(valueStr)
			mu.Lock()
			if _, isExist := set[user.ID]; isExist {
				mu.Unlock()
				return
			}
			set[user.ID] = struct{}{}
			mu.Unlock()

			out <- user

		}()
	}
	wg.Wait()
	fmt.Println("Finished #1")
}

// in - User
// out - MsgID
func SelectMessages(in, out chan interface{}) {
	batchSize := GetMessagesMaxUsersBatch
	batch := make([]User, 0, batchSize)

	var wg = &sync.WaitGroup{}
	var getMessageFunc = func(users []User) {
		defer wg.Done()

		res, err := GetMessages(users...)
		if err != nil {
			fmt.Printf("Error on GetMessages with these users: %#v\n", batch)
			return
		}
		for _, id := range res {
			out <- id
		}
	}

	for user := range in {
		value, ok := user.(User)

		if !ok {
			fmt.Println("Can't parse user: ", user)
			continue
		} // 7 : 2 2 2 1
		batch = append(batch, value)
		if len(batch) == batchSize {
			wg.Add(1)

			currentBatch := batch
			batch = make([]User, 0, batchSize)

			go getMessageFunc(currentBatch)
		}
	}
	if len(batch) > 0 {
		wg.Add(1)
		go getMessageFunc(batch[0:1])
	}
	wg.Wait()
	fmt.Println("Finished #2")
}

// CheckSpam in - MsgID
// out - MsgData
func CheckSpam(in, out chan interface{}) {
	var wg = &sync.WaitGroup{}
	var rateLimitCh = make(chan struct{}, 5)
	for val := range in {
		value, ok := val.(MsgID)

		if !ok {
			fmt.Println("Can't parse MsgID: ", val)
			continue
		}
		wg.Add(1)

		go func(ch chan struct{}) {
			defer wg.Done()
			defer func() { <-ch }()
			ch <- struct{}{}
			if hasSpam, err := HasSpam(value); err == nil {
				out <- MsgData{
					value,
					hasSpam,
				}
			} else {
				fmt.Printf("error on HasSpam() func %#v\n", err)
			}
		}(rateLimitCh)
	}

	wg.Wait()
	fmt.Println("Finished #3")
}

// CombineResults in - MsgData
// out - string
func CombineResults(in, out chan interface{}) {
	var msgData []MsgData

	for val := range in {
		value, ok := val.(MsgData)
		if !ok {
			fmt.Println("Can't parse MsgData: ", val)
			continue
		}
		msgData = append(msgData, value)
	}

	slices.SortFunc(msgData, func(a, b MsgData) int {
		if a.HasSpam && b.HasSpam || !a.HasSpam && !b.HasSpam {
			return cmp.Compare(a.ID, b.ID)
		} else if a.HasSpam {
			return -1
		}
		return 1
	})
	for _, cur := range msgData {
		out <- fmt.Sprintf("%t %d", cur.HasSpam, cur.ID)
	}
	fmt.Println("Finished #4")
}
