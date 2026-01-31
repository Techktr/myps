package main

import (
	"os"
	"testing"
)

func TestListPIDs_ReturnsAtLeastOnePID(t *testing.T) {
	//Assert
	// Act : appeler la fonction
	pids, err := ListPIDs()
	if err != nil {
		t.Fatalf("ListPIDs failed: %v", err)
	}
	// Assert : vérifier le résultat
	if len(pids) == 0 {
		t.Fatalf("ListPIDs returned %d pids, want 1", len(pids))
	}
}

func TestListPIDs_ReturnsPIDName(t *testing.T) {
	//Assert
	myPID := os.Getpid()
	// Act : appeler la fonction
	name, err := GetProcessName(myPID)
	if err != nil {
		t.Fatalf("GetProcessName failed: %v", err)
	}
	// Assert : vérifier le résultat
	if name == "" {
		t.Fatalf("Le nom ne devrait pas être vide")
	}
	if name != "myps.test" {
		t.Fatalf("le nom du processus devrait être: %s", name)
	}
	t.Logf("✅ Test PID %d → nom: %s", myPID, name)
}

func TestGetProcessName_InvalidPID(t *testing.T) {
	_, err := GetProcessName(999999)
	if err == nil {
		t.Error("Devrait retourner une erreur pour PID inexistant")
	}
}
