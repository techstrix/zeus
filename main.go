package main

import (
	"bufio"
	"cmp"
	"fmt"
	"os"
	"slices"
	"strings"
)

// TODO (what-is-ci): implement per the lesson description.

func main() {
	sc := bufio.NewScanner(os.Stdin)
	sc.Buffer(make([]byte, 1024*1024), 1024*1024)
	for sc.Scan() {
		line := sc.Text()
		if line == "" {
			continue
		}
		// separate by space and convert commas to spaces
		stages := strings.Fields(line)[1]
		stages_list := strings.Split(stages, ",")
		stage_order := make(map[string]int)
		order := [7]string{"setup", "lint", "build", "test", "security", "artifact", "deploy"}
		for i, v := range order {
			stage_order[v] = i
		}

		slices.SortFunc(stages_list, func(a, b string) int {

			return cmp.Compare(stage_order[a], stage_order[b])

		})

		fmt.Print("-> ", strings.Join(stages_list, ","))
		break
	}

}
