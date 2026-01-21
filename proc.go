package main

import (
	"fmt"
	"os"
	"strconv"
	"strings"
)

// Retourne la liste des PIDs
func ListPIDs() ([]int, error) {
	// Lire /proc
	directories, err := os.ReadDir("/proc")
	var pids []int
	if err != nil {
		return nil, err
	}
	// Filtrer uniquement les dossiers avec des numéros
	for _, dir := range directories {
		if dir.IsDir() {
			pid, err := strconv.Atoi(dir.Name())
			if err != nil {
				continue
			} else {
				pids = append(pids, pid)
			}
		}
	}
	// Retourner la liste
	return pids, nil
}

func GetProcessName(pid int) (string, error) {
	filename := fmt.Sprintf("/proc/%d/status", pid)
	var name []string
	processByteName, err := os.ReadFile(filename)
	if err != nil {
		return "", err
	}
	process := strings.Split(string(processByteName), "Umask")
	processName := strings.TrimSpace(process[0])
	name = strings.Split(processName, "Name:\t")
	return name[1], nil
}
