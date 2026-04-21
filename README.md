# myps

Clone minimaliste de la commande `ps` écrit en Go.  
Lit directement le système de fichiers `/proc` pour lister les processus actifs.

## Stack

- **Langage** : Go
- **OS cible** : Linux / WSL

## Fonctionnalités

- Lecture de `/proc` pour lister les PIDs actifs
- Affichage des informations de chaque processus

## Prérequis

- Go >= 1.21
- Linux ou WSL

## Lancer le projet

```bash
go run main.go
```

## Tests

```bash
go test ./...
```
