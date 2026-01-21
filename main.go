package main

import (
	"fmt"
	"sort"
)

func main() {
	pids, err := ListPIDs()

	if err != nil {
		fmt.Println(err)
	}
	sort.Ints(pids)
	fmt.Printf("%-10s\n", "PID\t\tNAME")
	fmt.Println("-----------------------")
	for _, pid := range pids {
		fmt.Printf("%-10d", pid)
		name, err := GetProcessName(pid)
		if err != nil {
			fmt.Println(err)
		}
		fmt.Printf("\t%-10s\n", name)
	}
}
