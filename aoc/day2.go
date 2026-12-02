package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

func main() {
	sc := bufio.NewScanner(os.Stdin)
	sc.Buffer(make([]byte, 1<<20), 1<<26) // program may be one very long line
	total, pos := 0, 0
	for sc.Scan() {
		for _, c := range strings.TrimSpace(sc.Text()) {
			next := strings.IndexRune("roygbv", c)
			if next < 0 {
				panic("bad color " + string(c))
			}
			d := (next - pos + 6) % 6
			if d == 0 {
				d = 6
			}
			total += d
			pos = next
		}
	}
	if err := sc.Err(); err != nil {
		panic(err)
	}
	fmt.Println(total)
}
