package main

import (
	"flag"
	"fmt"
	"os"
	"strconv"
	"strings"

	"github.com/egonelbre/adventofcode/must"
)

func main() {
	flag.Parse()
	infile := flag.Arg(0)
	input := string(must.Do(os.ReadFile(infile)))

	type ContainerID int

	count := map[ContainerID]int{}
	for line := range strings.SplitSeq(input, "\n") {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}

		id := must.Do(strconv.Atoi(line))
		count[ContainerID(id)]++
	}

	type Container struct {
		ID    ContainerID
		Count int
	}

	best := [3]Container{}
	worst := [3]Container{}
	for id, c := range count {
		for k := range best {
			if best[k].Count < c {
				copy(best[k+1:], best[k:])
				best[k] = Container{
					ID:    id,
					Count: c,
				}
				break
			}
		}

		for k := range worst {
			if worst[k].Count > c || worst[k].Count == 0 {
				copy(worst[k+1:], worst[k:])
				worst[k] = Container{
					ID:    id,
					Count: c,
				}
				break
			}
		}
	}


	{	
		mul := 1
		for _, e := range best {
			fmt.Println(e.ID, e.Count)
			mul *= int(e.ID)
		}
		fmt.Println("best:", mul)
	}

	{
		mul := 1
		for _, e := range worst {
			fmt.Println(e.ID, e.Count)
			mul *= int(e.ID)
		}
		fmt.Println("worst:", mul)
	}
}
