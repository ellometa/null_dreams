package main

import (
	"bufio"
	"fmt"
	"os"
	"sort"
	"strconv"
	"strings"
)

func main() {
	count := map[int]int{}
	sc := bufio.NewScanner(os.Stdin)
	for sc.Scan() {
		if s := strings.TrimSpace(sc.Text()); s != "" {
			n, err := strconv.Atoi(s)
			if err != nil {
				panic(err)
			}
			count[n]++
		}
	}
	if err := sc.Err(); err != nil {
		panic(err)
	}
	ids := make([]int, 0, len(count))
	for id := range count {
		ids = append(ids, id)
	}
	sort.Slice(ids, func(i, j int) bool { return count[ids[i]] > count[ids[j]] })
	n := len(ids)
	fmt.Println(ids[0]*ids[1]*ids[2], ids[n-1]*ids[n-2]*ids[n-3])
}
