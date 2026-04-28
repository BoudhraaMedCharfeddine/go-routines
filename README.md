# Exemple de Goroutines en Go

Ce projet démontre l'utilisation des goroutines en Go pour effectuer des tâches concurrentes.

## Description

Le programme `main.go` implémente un modèle producteur-consommateur simple :
- **Workers** : 3 goroutines qui traitent des tâches.
- **Tâches** : 5 tâches envoyées via un canal `jobs`.
- **Résultats** : Les résultats sont collectés via un canal `results`.
- **Synchronisation** : Utilise `sync.WaitGroup` pour attendre la fin des workers.

## Fonctionnement

1. Les workers sont lancés en goroutines.
2. Les tâches sont envoyées dans le canal `jobs`.
3. Chaque worker traite une tâche (simulée par une pause de 1 seconde) et envoie le résultat (double de la tâche) dans `results`.
4. Le programme principal collecte et affiche les résultats.

## Exécution

```bash
go run main.go
```

Sortie attendue : Les workers traitent les tâches en parallèle, et les résultats sont affichés au fur et à mesure.

## Concepts clés

- **Goroutines** : Threads légers pour la concurrence.
- **Canaux** : Pour la communication entre goroutines.
- **sync.WaitGroup** : Pour synchroniser la fin des goroutines.